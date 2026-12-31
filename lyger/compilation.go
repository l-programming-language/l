package Lyger

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/l-programming-language/l/lerrors"
)

// Compilation organizes the pre-assembled structure of an L program as it is recursively pre-processed
type Compilation struct {
	pendingDescriptorRules map[*lStatement]descriptorGrammarDependency
	contractRecorder       *contractRecorder
	definitionTemporary    int
	definitionReserved     map[string]bool
	definitionUnicode      bool
	definitionUsed         map[string]bool
	definitionFunctions    []*sourceFunction
	definitionDescriptors  map[*descriptorRule]bool
	definitionReturn       sourceReturnContext
	locals                 map[*record]DefinitionArgument
	Gram                   *grammar
	MainBytes              []byte
	MainPath               string
	RootDir                string
	CompiledBytes          []byte
	ASMBytes               []byte
	Memory                 map[string]*record
	TextCache              map[string][]byte
	Statements             []*lStatement
	ProcStatements         []*lStatement
	Program                *Program
	Error                  error
	Prepared               *PreparedSource
	SourceStatements       []SourceStatement
	SourcePaths            []string
	SourceOccurrences      []sourceOccurrence
	SourceUnits            []*SourceUnit
	SourceOrigins          []SourceOrigin
	Semantics              *semanticProgram
	Scope                  *scopePlan
	ExpandedBytes          []byte
	nativeDeclarations     map[*record]bool
}

// newCompilation returns a newly created Compilation struct
func newCompilation(mainBytes []byte, mainPath string) *Compilation {
	return &Compilation{MainBytes: mainBytes, MainPath: mainPath}
}

// checkError determines if the Compilation structure has an error or not
func (c *Compilation) checkError(err error) {
	if err != nil && c.Error == nil {
		c.Error = err
	}
}

func (c *Compilation) checkLError(err error, headBytes []byte) bool {
	if err != nil && len(headBytes) > 0 {
		err = fmt.Errorf("%s || %w", headBytes, err)
	}
	c.checkError(err)
	return err != nil
}

// init initializes the Compilation structure by ensuring MainBytes is not nil and the RootDir is defined
func (c *Compilation) init(options Options) {
	if len(c.MainBytes) == 0 {
		c.Error = lerrors.InvalidInput.Errorf("error Compilation.init(): MainBytes cannot be empty or nil")
		return
	}
	c.RootDir = filepath.Dir(c.MainPath)
	c.Memory = make(map[string]*record) // initialize working memory
	c.Semantics = newSemanticProgram()
	gram, err := loadGrammar(options)
	if err != nil {
		c.checkError(err)
		return
	}
	c.Gram = gram
	c.Gram.constructorSignature = c.constructorGrammarSignature
}

// preProcess caches text data in MainBytes and strips out comments and cleans MainBytes.
func (c *Compilation) preProcess() {
	prepared, err := PrepareSource(c.MainPath, c.MainBytes)
	c.checkError(err)
	if err != nil {
		return
	}
	c.Prepared = prepared
	c.CompiledBytes = prepared.PreparedBytes
	c.TextCache = prepared.TextCache
}

// build recursively checks for import statements in the L code and builds up CompiledBytes if found using builder
func (c *Compilation) build() {
	defer c.Gram.lex.indexLookups()()
	b := newPreparedBuilder(c.Prepared, c.Gram)
	if err := b.process(); err != nil {
		c.checkError(fmt.Errorf("expand %s: %w", c.MainPath, err))
		return
	}
	c.CompiledBytes = b.BuiltBytes
	c.TextCache = b.TextCache
	c.SourceStatements = b.SourceStatements
	c.SourcePaths = b.SourcePaths
	c.SourceOccurrences = b.occurrences
	c.SourceUnits = b.units
	c.SourceOrigins = b.origins
}

// scan tokenize & scan the grammar/lexicon of Compilation statements
func (c *Compilation) scan() {
	defer c.Gram.lex.indexLookups()()
	p := newParser(c.CompiledBytes)
	for index, stmtBytes := range p.parseStatements() {
		lStmt, err := newLStatement(stmtBytes, c.Gram)
		if c.checkLError(err, stmtBytes) {
			return
		}
		if index < len(c.SourceStatements) {
			lStmt.source = &c.SourceStatements[index]
		}
		if c.checkStatementError(lStmt, "tokenize", lStmt.tokenize()) {
			return
		}
		c.Statements = append(c.Statements, lStmt)
		if c.contractRecorder != nil {
			c.contractRecorder.captureStatement(lStmt)
		}
	}
}

// unresolvedNumberError retains a lexical range failure only when exhausted
// semantic resolution has not identified the token as a declared or member name.
func (s *lStatement) unresolvedNumberError() error {
candidates:
	for i, tok := range s.tokens {
		if tok.rangeError == nil || tok.binding != nil || tok.defined || tok.getPOS(false) != "unknown" {
			continue
		}
		if i > 0 {
			if _, possessed := possessiveOwner(string(s.tokens[i-1].rawBytes)); possessed {
				continue
			}
		}
		// Include root reservations here without changing root lookup/replacement.
		for scope := tok.scope; scope != nil; scope = scope.parent {
			if len(scope.reserved(tok.rawBytes)) != 0 {
				continue candidates
			}
		}
		return tok.rangeError
	}
	return nil
}

// buildMemory recursively gets statement types, build statement grammars, builds working memory, and resolves unknowns
func (c *Compilation) buildMemory() {
	for len(c.ProcStatements) > 0 {
		var pending []*lStatement
		progress := false
		var unresolved *lStatement
		var unresolvedError error
		for _, statement := range c.ProcStatements {
			var scope *lexicalScope
			if len(statement.tokens) > 0 {
				scope = statement.tokens[0].scope
			}
			if scope.waitsForHeader(statement) {
				pending = append(pending, statement)
				continue
			}
			ready, err := c.dictionaryImportReady(statement)
			if err == nil && ready {
				ready, err = c.resolver().bindStatementMembers(statement)
			}
			if c.checkStatementError(statement, "bind members", err) {
				return
			}
			if !ready {
				pending = append(pending, statement)
				continue
			}
			for _, token := range statement.tokens {
				if token.bindingError != nil {
					c.checkStatementError(statement, "bind reference", token.bindingError)
					return
				}
			}
			statement.sType = ""
			statement.determineType()
			if statement.sType == "unknown" {
				pending = append(pending, statement)
				continue
			}
			phase := "grammar"
			err = statement.loadGram()
			if err == nil {
				phase, err = "resolve literals", statement.uncacheLiterals(c.TextCache)
			}
			if err == nil {
				phase, err = "register statement", c.registerStatement(statement)
			}
			if errors.Is(err, lerrors.UnresolvedReference) {
				pending = append(pending, statement)
				if unresolved == nil {
					unresolved, unresolvedError = statement, err
				}
				continue
			}
			if c.checkStatementError(statement, phase, err) {
				return
			}
			if scope != nil && scope.callableHeader == statement {
				scope.callableHeader = nil
			}
			delete(c.pendingDescriptorRules, statement)
			progress = true
		}
		c.ProcStatements = pending
		if !progress {
			if unresolved != nil {
				c.checkStatementError(unresolved, "register statement", unresolvedError)
				return
			}
			if err := c.validateDictionaryExports(); err != nil {
				c.checkStatementError(pending[0], "dictionary export", err)
				return
			}
			if imported := pending[0].source.imported; imported != nil {
				c.checkStatementError(pending[0], "dictionary import", lerrors.UnresolvedReference.Errorf("dictionary %s does not export %s.%s", imported.unit.Origin.Name, imported.module, imported.member))
				return
			}

			for _, statement := range pending {
				if err := statement.unresolvedNumberError(); err != nil {
					c.checkStatementError(statement, "tokenize", err)
					return
				}
			}
			c.checkStatementError(pending[0], "bind reference", lerrors.UnresolvedReference.Errorf("unresolved references after dependency resolution: %s", pending[0].stmtBytes))
			return
		}
	}
}

// analyze the grammar/lexicon of Compilation tokenized statements to classify
func (c *Compilation) analyze() {
	var err error
	c.Scope, err = planSourceScopes(c.Statements, c.Memory, c.SourceOccurrences)
	if err != nil {
		c.checkError(err)
		return
	}
	defer c.Scope.indexBindings()()
	c.ProcStatements = append([]*lStatement{}, c.Statements...)
	c.prepareDescriptorGrammar()
	c.buildMemory()
	if c.Error == nil {
		c.checkError(c.validateDictionaryExports())
		c.allocateDefinitionNames()
	}
}

// Make resolves source statements, constructs applications, and publishes AML.
func (c *Compilation) Make() {
	if c.Error != nil || c.Program != nil {
		return
	}
	for _, step := range []func(){c.scan, c.analyze} {
		step()
		if c.Error != nil {
			return
		}
	}
	var err error
	c.Semantics.Instructions, err = buildInstructions(c.Statements, c.Scope, c.Semantics)
	c.checkError(err)
	if c.Error != nil {
		return
	}
	c.ExpandedBytes = renderExpandedSource(c.SourceStatements, c.TextCache)
	c.checkError(c.constructApplications())
	if c.Error != nil {
		return
	}
	c.checkError(c.lowerProgram())
}
