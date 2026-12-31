package Lyger

import (
	"slices"
	"strconv"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

type pronounScopeKind uint8

const (
	scopeInvalid pronounScopeKind = iota
	scopeParagraph
	scopeActionArgument
	pronounScopeKindCount
)

var pronounScopeNames = [pronounScopeKindCount]string{
	scopeParagraph: "paragraph", scopeActionArgument: "action-argument",
}

func (k pronounScopeKind) String() string {
	if k >= pronounScopeKindCount {
		return "pronounScopeKind(" + strconv.Itoa(int(k)) + ")"
	}
	return pronounScopeNames[k]
}

func (k pronounScopeKind) MarshalText() ([]byte, error) {
	if k >= pronounScopeKindCount {
		return nil, lerrors.Internal.Errorf("invalid pronoun scope %d", uint8(k))
	}
	return []byte(pronounScopeNames[k]), nil
}

// pronounBinding identifies a semantic subject without changing the token's
// lexical pronoun role. Records and action arguments can be resolved later.
type pronounBinding struct {
	SubjectID        string
	Kind             pronounScopeKind
	Declaration      *lStatement
	TargetToken      *token
	TargetTokenIndex int
	TokenIndex       int
	Possessive       bool
}

type scopeDeclaration struct {
	SubjectID  string
	Token      *token
	TokenIndex int
	Scope      *lexicalScope
	Owner      *token
	receiver   *token // an active alias cannot reserve its own subject
	Record     *record
	callable   bool // possible Function result or alias, subject to registration
}

type scopedStatement struct {
	Statement            *lStatement
	Scope                *lexicalScope
	Order                int // expanded source order, independent of retry order
	Source               SourceSpan
	IncomingSubjectID    string
	IncomingSubjectToken *token
	DeclaredSubjectID    string
	Declarations         []scopeDeclaration
	Arguments            []scopeDeclaration
}

// Effects can follow declarations within one sentence. Their implicit context
// sees only the preceding declaration prefix; RHS pronouns keep their original
// incoming bindings in scopePlan.Pronouns.
func (s scopedStatement) declarationsBefore(at *token) []scopeDeclaration {
	position := slices.Index(s.Statement.tokens, at)
	for i, declaration := range s.Declarations {
		if declaration.TokenIndex >= position {
			return s.Declarations[:i]
		}
	}
	return s.Declarations
}

func (s scopedStatement) subjectBefore(at *token) *token {
	declarations := s.declarationsBefore(at)
	if len(declarations) > 0 {
		return declarations[len(declarations)-1].Token
	}
	return s.IncomingSubjectToken
}

type scopePlan struct {
	Root           *lexicalScope
	environments   map[sourceParagraphKey]*lexicalScope
	declarations   map[*token]*scopeDeclaration
	memberBindings map[*record]*recordBindingIndex
	Ordered        []scopedStatement
	byStatement    map[*lStatement]*scopedStatement
	Pronouns       map[*token]pronounBinding
}

func (t *token) lexeme() *lexeme {
	if t != nil && t.mem != nil && t.mem.Lexeme != nil {
		return t.mem.Lexeme
	}
	if t != nil && t.binding != nil {
		return t.binding.Record.bindingWord()
	}
	return nil
}

func (s *lexicalScope) enclosingFunction(except *lStatement) *sourceFunction {
	for ; s != nil; s = s.parent {
		if f := s.function; f != nil && (except == nil || f.Header != except) {
			return f
		}
	}
	return nil
}

func (t *token) hasRole(pos, role string) bool {
	lex := t.lexeme()
	return lex != nil && lex.POS == pos && lex.Type == role
}

func (t *token) operandEntry() *entry {
	if t.binding != nil && t.isPronoun() {
		return t.binding.Record.Value
	}
	return t.mem
}

func (t *token) isPronoun() bool {
	lex := t.lexeme()
	return lex != nil && lex.POS == "noun" && strings.HasPrefix(lex.Type, "pronoun.")
}

func (t *token) declarationRoot() string {
	if t == nil || !t.isDeclare() {
		return ""
	}
	label, err := strconv.Unquote(string(t.rawBytes))
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.SplitN(label, "|", 2)[0])
}

// scopeDeclarations recognizes labels in the existing declarative/definitive
// syntax, including an associative alias and an inline conditional declaration.
// Quoted names nested inside a directive body do not replace its outer subject.
func scopeDeclarations(statement *lStatement, incoming pronounBinding) ([]scopeDeclaration, int) {
	var declarations []scopeDeclaration
	var pending, receiver *token
	directive := -1
	invocation := false
	for index, current := range statement.tokens {
		if current.hasRole("preposition", "consignment.associative") {
			next := index + 1
			if next < len(statement.tokens) && statement.tokens[next].hasRole("article", "none") {
				next++
			}
			if next < len(statement.tokens) && statement.tokens[next].hasRole("noun", "functional.inflective") {
				break // Signature labels await their grammatical owner, not this paragraph.
			}
		}
		if current.hasRole("preposition", "definement.declarative") {
			invocation = pending == nil && index > 0 && !statement.tokens[index-1].isDeclare()
		}
		if current.hasRole("preposition", "conjoinment.directive") {
			if len(declarations) > 0 {
				directive = index
			}
			break
		}
		if current.hasRole("verb", "action.declarative") || current.hasRole("verb", "action.definitive") || current.hasRole("verb", "action.associative") {
			pending, invocation = current, false
			if receiver == nil && index > 0 && current.hasRole("verb", "action.associative") && strings.HasSuffix(current.tType, ".active") {
				receiver = statement.tokens[index-1]
			}
			continue
		}
		if root := current.declarationRoot(); root != "" && (index == 0 || pending != nil || invocation || (index+1 < len(statement.tokens) && statement.tokens[index+1].getPOS(false) == "verbs" && strings.Contains(statement.tokens[index+1].tType, ".passive."))) {
			if index > 0 {
				previous := statement.tokens[index-1]
				if owner, possessed := possessiveOwner(string(previous.rawBytes)); possessed {
					if previous.isPronoun() {
						owner = incoming.SubjectID
					}
					root = strings.ToLower(owner) + "." + root
				}
			}
			declarations = append(declarations, scopeDeclaration{SubjectID: root, Token: current, TokenIndex: index, receiver: receiver, callable: invocation || pending.hasRole("verb", "action.associative")})
			pending = nil
		}
	}
	return declarations, directive
}

// actionArgument recognizes the nominal after the variable article in a
// directive body. Its identity is an argument slot, not the name of a type or
// a source-paragraph declaration. This covers source-defined action composition
// such as Building any App and then Running it without knowing the action name.
func actionArgument(tokens []*token, article int) (int, bool) {
	for index := article + 1; index < len(tokens); index++ {
		current := tokens[index]
		pos := current.getPOS(false)
		if current.isPronoun() {
			return 0, false
		}
		if pos == "nouns" || pos == "type" || pos == "unknown" {
			return index, true
		}
		if pos != "adjectives" && pos != "articles" {
			return 0, false
		}
	}
	return 0, false
}

// planSourceScopes runs once on the immutable scan order, before a dependency
// worklist retries statements. A file/paragraph pair has its own antecedent;
// imported source and descriptor refinements cannot leak a different subject
// into the caller. All references in a statement see its incoming paragraph
// subject, then its declarations become available to subsequent statements.
func planSourceScopes(statements []*lStatement, memory map[string]*record, occurrences []sourceOccurrence) (*scopePlan, error) {
	if memory == nil {
		memory = make(map[string]*record)
	}
	plan := &scopePlan{Root: &lexicalScope{records: memory}, Pronouns: make(map[*token]pronounBinding), declarations: make(map[*token]*scopeDeclaration)}
	if err := plan.prepareEnvironments(occurrences); err != nil {
		return plan, err
	}
	plan.Ordered = make([]scopedStatement, 0, len(statements))
	plan.byStatement = make(map[*lStatement]*scopedStatement, len(statements))
	paragraphs := make(map[sourceParagraphKey]pronounBinding)
	for order, statement := range statements {
		if statement == nil || statement.source == nil {
			return plan, lerrors.Internal.Errorf("statement %d has no original source provenance", order)
		}
		source := statement.source.Span
		if source.Path == "" || source.Paragraph < 1 {
			return plan, source.wrapError(lerrors.Internal.Errorf("statement has no source paragraph identity"))
		}
		key := sourceParagraphKey{statement.source.occurrence, source.Path, source.Paragraph}
		environment := plan.environment(statement.source)
		incoming := paragraphs[key]
		declarations, directive := scopeDeclarations(statement, incoming)
		ordered := scopedStatement{Statement: statement, Scope: environment, Order: order, Source: source, IncomingSubjectID: incoming.SubjectID, IncomingSubjectToken: incoming.TargetToken, Declarations: declarations}
		for i := range declarations {
			d := &declarations[i]
			plan.declarations[d.Token] = d
			environment.declarations = append(environment.declarations, d)
		}
		for index, current := range statement.tokens {
			current.scope = environment
			if environment.isParagraph() && source.Start == environment.source.Start && (current.hasRole("noun", "functional.inflective") || current.hasRole("noun", "functional.deflective")) {
				environment.callableHeader = statement
			}
			// The selected export resolves at its origin, the alias at the importer.
			if imported := statement.source.imported; imported != nil && index > 0 && index < len(statement.tokens)-2 {
				current.scope = imported.unit.root
			}
			if current.isDeclare() {
				// Signature and body labels await their owner without reserving
				// a name in the surrounding paragraph.
				d := plan.declarations[current]
				if d == nil {
					d = &scopeDeclaration{SubjectID: current.declarationRoot(), Token: current, TokenIndex: index}
					plan.declarations[current] = d
				}
				d.Scope = environment
				if index > 0 {
					if _, possessed := possessiveOwner(string(statement.tokens[index-1].rawBytes)); possessed {
						d.Owner = statement.tokens[index-1]
					}
				}
			}
			if directive >= 0 && index > directive && current.hasRole("article", "variable") {
				if target, ok := actionArgument(statement.tokens, index); ok {
					id := declarations[0].SubjectID + "::argument:" + strconv.Itoa(target)
					ordered.Arguments = append(ordered.Arguments, scopeDeclaration{SubjectID: id, Token: statement.tokens[target], TokenIndex: target})
				}
			}
			if !current.isPronoun() {
				continue
			}
			subject := incoming
			if len(ordered.Arguments) > 0 {
				if len(ordered.Arguments) > 1 {
					return plan, source.wrapError(lerrors.AmbiguousReference.Errorf("pronoun %q has more than one preceding generic action argument", current.rawBytes))
				}
				arg := ordered.Arguments[0]
				subject = pronounBinding{SubjectID: arg.SubjectID, Kind: scopeActionArgument, Declaration: statement, TargetToken: arg.Token, TargetTokenIndex: arg.TokenIndex}
			}
			if subject.SubjectID == "" {
				return plan, source.wrapError(lerrors.UnresolvedReference.Errorf("pronoun %q has no preceding subject in source paragraph %d", current.rawBytes, source.Paragraph))
			}
			_, possessive := possessiveOwner(string(current.rawBytes))
			subject.TokenIndex, subject.Possessive = index, possessive || current.isPossessive()
			plan.Pronouns[current] = subject
		}
		if len(declarations) > 0 {
			last := declarations[len(declarations)-1]
			ordered.DeclaredSubjectID = last.SubjectID
			paragraphs[key] = pronounBinding{SubjectID: last.SubjectID, Kind: scopeParagraph, Declaration: statement, TargetToken: last.Token, TargetTokenIndex: last.TokenIndex}
		}
		plan.Ordered = append(plan.Ordered, ordered)
		plan.byStatement[statement] = &plan.Ordered[order]
	}
	return plan, nil
}

func (t *token) nativeRole() (nativeRole, bool) {
	lex := t.lexeme()
	if lex == nil {
		return roleInvalid, false
	}
	return parseNativeRole(lex.Type)
}

// Native signatures bind source objects, including composed constructors. The
// runtime Function value grammar separately owns ordered values/result labels.
func (t *token) inNativeFunction() bool {
	f := t.scope.enclosingFunction(nil)
	return f != nil && f.Native
}
