package Lyger

import (
	"maps"
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// semanticProgram supplements lexical memory with source-defined constructor
// rules and ordered effects. Grammar nodes remain attached for attribution.
type semanticProgram struct {
	Descriptors   map[*record]*descriptorDefinition
	Declarations  map[*record]*lStatement
	Aliases       map[*record]*record
	Subjects      map[*token]*record
	Apps          []*App
	appOwners     map[*App]*record
	AppBodies     map[*App][]*lStatement
	Constructions []*applicationConstruction
	Instructions  []*instruction
	Continuations map[*App]*scopedInstructions
	Functions     map[*record]*sourceFunction
}

type descriptorDefinition struct {
	Record  *record
	Targets map[nominalIdentity]bool
	Rules   []*descriptorRule
}

type descriptorRule struct {
	Source   *lStatement
	Target   nominalIdentity
	Object   *objectGram
	Template *token
}

// runtimeReference gives a typed value a deferred source, without pretending
// that a compilation has already obtained application stdout.
type runtimeReference struct {
	Expression *objectGram
	Owner      *record
	OwnerID    string
	Member     nativeMember
	Source     *lStatement
}

func newSemanticProgram() *semanticProgram {
	return &semanticProgram{appOwners: make(map[*App]*record), Functions: make(map[*record]*sourceFunction), Descriptors: make(map[*record]*descriptorDefinition), Declarations: make(map[*record]*lStatement), Aliases: make(map[*record]*record), Subjects: make(map[*token]*record)}
}

func symbolRoot(tok *token) string {
	if tok == nil {
		return ""
	}
	if tok.binding != nil {
		return strings.ToLower(tok.binding.Record.ID)
	}
	return strings.ToLower(strings.Trim(strings.Split(string(tok.rawBytes), "|")[0], `"`))
}

func nominalType(tok *token) (string, error) {
	// Until registration only the unbound source spelling is available.
	if tok == nil || tok.binding == nil && (tok.mem == nil || tok.mem.unresolved()) {
		return symbolRoot(tok), nil
	}
	var value val
	if tok.mem != nil {
		var err error
		if value, err = tok.mem.value(); err != nil {
			return "", err
		}
	}
	if tok.binding != nil {
		return strings.ToLower(tok.binding.Root), nil
	}
	if value.Type == valueLexeme {
		return strings.ToLower(value.Data.(*lexeme).Root), nil //nolint:errcheck // value() validates the tagged payload before this type-specific projection.
	}
	return strings.ToLower(value.Type.String()), nil
}

func definitionLiteral(tokens []*token) (*token, error) {
	for _, tok := range tokens {
		if tok == nil || tok.mem == nil || tok.mem.Type != storagePrimitive || tok.binding == nil && tok.mem.unresolved() {
			continue
		}
		value, err := tok.mem.value()
		if err != nil {
			return nil, err
		}
		if value.isDef() {
			return tok, nil
		}
	}
	return nil, nil
}

// A statement is prepared in full before any semantic relationships are published.
type statementRegistration struct {
	declarations    []extractedDeclaration
	descriptors     []*descriptorDefinition
	functions       []*sourceFunction
	borrowedTokens  map[*token]token
	processBindings map[*token]*scopeDeclaration
}

func (prepared *statementRegistration) borrow(tok *token) {
	if prepared.borrowedTokens == nil {
		prepared.borrowedTokens = make(map[*token]token)
	}
	if _, saved := prepared.borrowedTokens[tok]; !saved {
		prepared.borrowedTokens[tok] = *tok
	}
}

// Replace the speculative grammar identity before preparing later clauses.
// Publication rechecks all colliding forms before committing the statement.
func (prepared *statementRegistration) bindLaterUses(stmt *lStatement, d extractedDeclaration) error {
	for _, use := range stmt.tokens {
		if use.pendingDeclaration != d.Token {
			continue
		}
		binding, ok := d.Record.binding(newBindingQuery(use.rawBytes))
		if !ok {
			return lerrors.UnresolvedReference.Errorf("invalid declaration form %q", use.rawBytes)
		}
		if use.binding != nil {
			if (d.Record.function == nil && !d.Record.isFunction()) || !d.Record.hasInvocationFamily() {
				return lerrors.TypeMismatch.Errorf("callable result %s requires a Function", d.Record.ID)
			}
			binding.Form = use.binding.Form
		}
		prepared.borrow(use)
		use.binding, use.mem = binding, d.Record.Value
	}
	prepared.declarations = append(prepared.declarations, d)
	return nil
}

func (c *Compilation) prepareAlias(stmt *lStatement, site registrationSite, prepared *statementRegistration) error {
	source, alias, err := site.aliasOperands()
	if err != nil {
		return err
	}
	// Keep the source edge rather than flattening it to the canonical value.
	binding := source.binding
	if binding == nil {
		return lerrors.UnresolvedReference.Errorf("alias source %q is unresolved", source.rawBytes)
	}
	target := binding.Record
	canonical, err := canonicalRecord(target, c.Semantics.Aliases)
	if err != nil {
		return err
	}
	if _, err := target.Value.value(); err != nil {
		return err
	}
	value := &entry{}
	value.bindFrom(target.Value)
	label, err := parseDeclarationLabel(string(alias.rawBytes))
	if err != nil {
		return err
	}
	rec := &record{ID: label.Root, Type: target.Type, Value: value, function: canonical.function, runtimeType: target.runtimeType, definitionArgument: target.definitionArgument}
	if original := target.bindingWord(); original != nil {
		word := value.Lexeme
		if word == nil {
			word = original.cloneUse()
			rec.word = word
		}
		if binding.POS == "verb" && binding.Form == "objective" {
			word.POS = "noun"
		}
		// Only an actual possessive reference to the unchanged canonical root
		// removes qualification. Renamed or actor aliases cannot launder a
		// different root or role through an intermediate complete family.
		qualified := func(tok *token) bool {
			i := slices.Index(site.clause.tokens, tok)
			return i > 0 && site.clause.tokens[i-1].isPossessive()
		}
		canonicalWord := canonical.bindingWord()
		inherit := len(label.Slots) == 1 && qualified(source) && !qualified(alias) && binding.Form == "root" &&
			canonicalWord != nil && canonicalWord.POS == original.POS && canonicalWord.validateFamily() == nil &&
			strings.EqualFold(label.Root, canonicalWord.Root) && strings.EqualFold(label.Root, original.Root) && original.validateFamily() == nil
		// Typed inputs and local results carry data, not vocabulary.
		if !inherit {
			err = word.applyLabel(string(alias.rawBytes), rec.definitionArgument == nil)
		}
		if err != nil {
			return err
		}
		if value.Type == storageLexeme {
			rec.Type = word.getValueType()
		}
	} else if err := rec.declareInvocation(string(alias.rawBytes)); err != nil {
		return err
	}
	return prepared.bindLaterUses(stmt, extractedDeclaration{Token: alias, Record: rec, Alias: target})
}

func (c *Compilation) prepareDescriptor(stmt *lStatement, site registrationSite, prepared *statementRegistration) error {
	subject := site.label
	obj := site.valueObject()
	isDescriptorType := obj != nil && obj.noun != nil && obj.noun.tType == "type.lexeme.adjective"
	rec, err := c.resolver().reference(subject)
	if err != nil {
		return err
	}
	id := symbolRoot(subject)
	if rec != nil {
		id = rec.ID
	}
	template, err := site.literal()
	if err != nil {
		return err
	}
	lex := newLexeme("adjective")
	if template != nil {
		if err := lex.define(template.rawBytes); err != nil {
			return err
		}
		if lex.transfer {
			return lerrors.Syntax.Errorf("a descriptor cannot supply Results")
		}
	}
	var descriptor *descriptorDefinition
	if subject.isDeclare() {
		if err := lex.reLabel(string(subject.rawBytes)); err != nil {
			return err
		}
		rec = &record{ID: strings.Trim(string(subject.rawBytes), `"`), Type: "lexeme.adjective.generic", Value: &entry{Type: storageLexeme, Lexeme: lex}}
		descriptor = &descriptorDefinition{Record: rec, Targets: make(map[nominalIdentity]bool)}
		prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: subject, Record: rec})
	} else if i := slices.IndexFunc(prepared.descriptors, func(d *descriptorDefinition) bool { return d.Record == rec }); i >= 0 {
		descriptor = prepared.descriptors[i]
	} else if original := c.Semantics.Descriptors[rec]; original != nil {
		descriptor = &descriptorDefinition{Record: rec, Targets: maps.Clone(original.Targets), Rules: slices.Clone(original.Rules)}
	}
	if descriptor == nil {
		return lerrors.TypeMismatch.Errorf("%s is not a descriptor", id)
	}
	if isDescriptorType {
		if obj.clause == nil {
			return lerrors.Syntax.Errorf("descriptor %s has no target declaration", id)
		}
		for _, target := range obj.clause.orderedObjects() {
			name, err := c.resolver().nominalIdentity(target.noun)
			if err != nil {
				return err
			}
			descriptor.Targets[name] = true
		}
	} else {
		if obj == nil || obj.noun == nil {
			return lerrors.Syntax.Errorf("descriptor %s has no described object", id)
		}
		target, err := c.resolver().nominalIdentity(obj.noun)
		if err != nil {
			return err
		}
		if len(descriptor.Targets) > 0 && !descriptor.Targets[target] {
			return lerrors.TypeMismatch.Errorf("descriptor %s cannot describe %s", id, target)
		}
		descriptor.Targets[target] = true
		descriptor.Rules = append(descriptor.Rules, &descriptorRule{Source: stmt, Target: target, Object: obj, Template: template})
	}
	if !slices.Contains(prepared.descriptors, descriptor) {
		prepared.descriptors = append(prepared.descriptors, descriptor)
	}
	return nil
}

func (c *Compilation) prepareRegistration(stmt *lStatement, sites []registrationSite, prepared *statementRegistration) error {
	for _, site := range sites {
		object := site.valueObject()
		if err := c.constructionValueRoles(object); err != nil {
			return err
		}
		handled, err := c.prepareDefinitionBindingSite(stmt, site, prepared)
		if !handled && err == nil {
			handled, err = c.prepareFunctionSite(stmt, site, prepared)
		}
		if !handled && err == nil && site.isAlias() {
			handled, err = true, c.prepareAlias(stmt, site, prepared)
		}
		if !handled && err == nil && site.isDescriptor() {
			handled, err = true, c.prepareDescriptor(stmt, site, prepared)
		}
		if err != nil {
			return err
		}
		if handled {
			continue
		}
		declaration, err := site.declaration()
		if err != nil {
			return err
		}
		value := declaration.Record.Value
		if value.Lexeme != nil && value.Lexeme.Value == "" && len(value.Lexeme.Actions) > 0 {
			formals, err := sourceParametersIn(stmt, site.parameterTokens(), sites)
			if err != nil {
				return err
			}
			value.Lexeme.Inputs = make([]string, len(formals))
			for index, formal := range formals {
				value.Lexeme.Inputs[index] = formal.Name
			}
		}
		if object != nil {
			switch {
			case declaration.Record.isFunction() || value.Runtime != nil && value.Runtime.Expression == object && runtimeReadPhrase(object) != nil:
				var typ runtimeTypeRef
				typ, err = c.Semantics.sourceType(object)
				declaration.Record.runtimeType = &typ
			case object.noun.binding != nil && object.noun.binding.Record.function != nil && declaration.Record.hasInvocationFamily() &&
				object.phrase == nil && !object.article.hasRole("article", "none"):
				// Share the declaration and signature, never the source binding's permissions.
				var target *record
				target, err = c.transparentReference(object)
				if target != nil && target.function.Native {
					declaration.Record.function = target.function
				}
			case value.Primitive != nil && value.Primitive.Type == valueText:
				err = c.bindText(value, object)
			case value.Type != storageLexeme && (object.noun.binding != nil || object.article.hasRole("article", "none")):
				err = object.checkScalar()
			}
			if err != nil {
				return err
			}
		}
		prepared.declarations = append(prepared.declarations, declaration)
	}
	for i := range prepared.declarations {
		prepared.declarations[i].Visibility = stmt.sGram.visibility[prepared.declarations[i].Token]
	}
	return nil
}

// Exports have no active branch. Outer runtime assignments retain their flow
// checks, but an alias has to be checked before its own identity is erased.
func (c *Compilation) checkAssigned(rec *record, use *lStatement) error {
	decl := c.Semantics.Declarations[rec]
	if decl == nil {
		return nil
	}
	alias := c.Semantics.Aliases[rec] != nil
	word := rec.bindingWord()
	operation := word != nil && (word.callable || word.transfer || len(word.Actions) != 0)
	inactive := len(decl.sGram.predicate.conditionals) != 0 && (use == nil || alias || operation || c.Scope.environment(decl.source).enclosingFunction(decl) != nil)
	// An App result needs a producer before a read, including an alias RHS.
	early := use != nil && !alias && rec.storageScope != nil && rec.storageScope.kind == lexicalApp && c.Scope.byStatement[decl].Order > c.Scope.byStatement[use].Order
	if !inactive && !early {
		return nil
	}
	err := lerrors.InvalidInput.Errorf("symbol %s is not definitely assigned", rec.ID)
	if use == nil {
		return decl.source.Span.wrapError(err)
	}
	return err
}

func (c *Compilation) registerStatement(stmt *lStatement) (err error) {
	// Check the selected binding before following an alias or folding a literal.
	for _, tok := range stmt.tokens {
		if tok.pendingDeclaration != nil {
			for _, arm := range stmt.sGram.predicate.conditionals {
				if slices.Contains(arm.tokens, tok.pendingDeclaration) && !slices.Contains(arm.tokens, tok) {
					return lerrors.InvalidInput.Errorf("symbol %s is not definitely assigned", tok.rawBytes)
				}
			}
		} else if tok.binding != nil {
			if err := c.checkAssigned(tok.binding.Record, stmt); err != nil {
				return err
			}
		}
	}
	sites, err := stmt.sGram.registrationSites()
	if err != nil {
		return err
	}
	var prepared statementRegistration
	defer func() {
		if err != nil {
			for tok, original := range prepared.borrowedTokens {
				*tok = original
			}
		}
	}()
	if err = c.prepareRegistration(stmt, sites, &prepared); err != nil {
		return err
	}
	if err = c.prepareProcessInputs(stmt, &prepared); err != nil {
		return err
	}
	if err = c.publishRegistration(stmt, prepared); err == nil {
		stmt.sGram.sites = sites
	}
	return err
}
