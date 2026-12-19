package Lyger

import (
	"maps"
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

type functionParameter struct {
	Record *record
	Type   runtimeTypeRef
}
type sourceFunction struct {
	Native       bool
	Constructor  *constructionNode
	aliases      map[*record]*record
	Definition   *record
	Return       *record
	Record       *record
	Header       *lStatement
	Scope        *lexicalScope
	Inputs       []functionParameter
	Outputs      []runtimeTypeRef
	Body         []*instruction
	Captures     []*instructionValue
	CaptureCalls []*record
}

func (f *sourceFunction) bindsReturn(tok *token) bool {
	selected, err := canonicalRecord(f.Return, f.aliases)
	bound, boundErr := canonicalRecord(tok.binding.Record, f.aliases)
	return err == nil && boundErr == nil && selected != nil && selected == bound
}

func (f *sourceFunction) signature() runtimeTypeRef {
	result := runtimeTypeRef{Kind: valueFunction, Definition: f.Definition, Outputs: f.Outputs}
	for _, parameter := range f.Inputs {
		result.Inputs = append(result.Inputs, parameter.Type)
	}
	return result
}

func runtimeRecord(tok *token, typ runtimeTypeRef, statement *lStatement) (*record, error) {
	kind, category := checkType([]byte(typ.Kind.String()))
	if typ.Kind == valueError {
		kind, category = "Error", storagePrimitive
	}
	if typ.Kind == valueFunction {
		kind, category = "Function", storageApplicative
	}
	if kind == "Unknown" {
		return nil, lerrors.TypeMismatch.Errorf("%s has no source runtime representation", typ.Kind)
	}
	value := initEntry(typ.Kind.String(), category)
	value.Runtime = &runtimeReference{Source: statement}
	label, err := parseDeclarationLabel(string(tok.rawBytes))
	if err != nil {
		return nil, err
	}
	rec := &record{ID: label.Root, Type: strings.ToLower(category.String()) + "." + strings.ToLower(typ.Kind.String()), Value: value, runtimeType: &typ}
	if err := rec.declareInvocation(string(tok.rawBytes)); err != nil {
		return nil, err
	}
	return rec, nil
}

func (clause *clauseGram) operands() []*objectGram {
	args := clause.orderedObjects()
	args = args[:len(args):len(args)]
	add := func(values []*valueGram) {
		for _, value := range values {
			args = append(args, &objectGram{nominalGram: value.nominalGram})
		}
	}
	add(clause.values)
	for _, phrase := range clause.phrases {
		add(phrase.values)
	}
	return args
}

func (clause *clauseGram) resultLabels() []*subjectGram {
	for _, phrase := range clause.phrases {
		if phrase.gType == "phrase.results" {
			return phrase.subjects
		}
	}
	return nil
}

func (c *Compilation) prepareFunctionSite(statement *lStatement, site registrationSite, prepared *statementRegistration) (bool, error) {
	if site.parameter {
		return true, nil
	}
	if site.resultOf != nil {
		call := site.resultOf
		rec, err := c.resolver().reference(call.verb)
		if err != nil {
			return true, err
		}
		if rec == nil {
			return true, lerrors.TypeMismatch.Errorf("invocation requires a source Function")
		}
		labels := call.resultLabels()
		index := slices.Index(labels, site.subject)
		count := 0
		var result *record
		if fn := rec.function; fn != nil && fn.Native {
			count = len(fn.Constructor.Outputs)
			result, err = nativeReferenceRecord(statement, site.subject.noun, "")
		} else if rec.isFunction() && rec.runtimeType != nil {
			outputs := rec.runtimeType.Outputs
			count = len(outputs)
			if count == len(labels) {
				result, err = runtimeRecord(site.subject.noun, outputs[index], statement)
			}
		}
		if err != nil {
			return true, err
		}
		if count != len(labels) {
			return true, lerrors.TypeMismatch.Errorf("Function %s returns %d values, got %d result names", rec.ID, count, len(labels))
		}
		for _, prior := range labels[:index] {
			if strings.EqualFold(prior.noun.declarationRoot(), result.ID) {
				return true, lerrors.DuplicateDeclaration.Errorf("duplicate declaration %s in Function results", result.ID)
			}
		}
		prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: site.subject.noun, Record: result})
		return true, nil
	}
	object := site.valueObject()
	if object == nil || object.noun == nil || object.noun.binding == nil || site.isDescriptor() {
		return false, nil
	}
	native := object.name != nil
	signaturePhrase := object.signaturePhrase()
	if signaturePhrase != nil {
		var types []*objectGram
		for _, input := range signaturePhrase.subjects {
			if input.phrase != nil && input.phrase.obj != nil {
				types = append(types, input.phrase.obj)
			}
		}
		types = append(types, signaturePhrase.orderedObjects()...)
		for _, typ := range types {
			name, _, err := c.nativeTypeDefinition(typ.noun)
			if err != nil {
				return true, err
			}
			native = native || typ.cType == "text" || name != ""
		}
	}
	if !native && object.cType != "callable" && signaturePhrase == nil {
		return false, nil
	}
	template, err := c.callableTemplate(object.noun.binding.Record, make(map[*record]bool))
	if err != nil {
		return true, err
	}
	if template == nil || !template.IsFunction() {
		if native {
			return false, nil
		}
		return true, lerrors.TypeMismatch.Errorf("signature requires a Function constructor")
	}
	target, err := site.target()
	if err != nil {
		return true, err
	}
	if target == nil || !target.isDeclare() {
		return true, lerrors.Syntax.Errorf("Function requires a named declaration")
	}
	scope := target.scope
	if !scope.isParagraph() || statement.source.Span.Start != scope.source.Start {
		return true, lerrors.Syntax.Errorf("Function declaration must open an encapsulated paragraph")
	}
	if len(prepared.functions) != 0 {
		return true, lerrors.Syntax.Errorf("a paragraph has only one Function body")
	}
	word := newLexeme("verb")
	if err := word.declareFamily(string(target.rawBytes)); err != nil {
		return true, err
	}
	definition, err := canonicalRecord(object.noun.binding.Record, c.Semantics.Aliases)
	if err != nil {
		return true, err
	}
	function := &sourceFunction{Native: native, aliases: c.Semantics.Aliases, Header: statement, Scope: scope, Definition: definition}
	binding, _, err := c.resolver().lookupMember(definition, []byte("Return"))
	if err != nil {
		return true, err
	}
	if binding == nil {
		return true, lerrors.UnresolvedReference.Errorf("Function constructor has no Return definition")
	}
	function.Return = binding.Record
	constructor := *object
	if !native {
		constructor.phrase = nil // Runtime signatures are resolved below; descriptors still belong to the constructor.
	}
	node, err := c.constructObject(&constructor, make(map[*descriptorRule]bool))
	if err != nil {
		return true, err
	}
	function.Constructor = node
	if native {
		if !node.InputsDefined || !node.OutputsDefined {
			return true, lerrors.InvalidInput.Errorf("Function requires an explicit signature")
		}
		function.Record = &record{ID: word.Root, Type: "lexeme.verb.generic", Value: &entry{Type: storageLexeme, Lexeme: word}}
		prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: target, Record: function.Record})
		for i, input := range node.Inputs {
			token := node.InputTokens[i]
			parameter, err := nativeReferenceRecord(statement, token, input.Key)
			if err != nil {
				return true, err
			}
			if input.Type == "&str" {
				parameter.definitionArgument.Kind = definitionArgText.String()
			}
			prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: token, Record: parameter})
		}
		prepared.functions = append(prepared.functions, function)
		return true, nil
	}
	value := initEntry("Function", storageApplicative)
	value.Applicative.Function.Source = function
	value.Runtime = &runtimeReference{Source: statement}
	rec := &record{ID: word.Root, Type: "applicative.function", Value: value, word: word}
	function.Record = rec
	prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: target, Record: rec})
	seen := make(map[string]bool)
	for _, parameter := range signaturePhrase.subjects {
		name := parameter.noun.declarationRoot()
		if name == "" || seen[name] {
			return true, lerrors.DuplicateDeclaration.Errorf("duplicate or unnamed Function parameter %s", name)
		}
		seen[name] = true
		if parameter.phrase == nil || parameter.phrase.obj == nil {
			return true, lerrors.TypeMismatch.Errorf("Function parameter requires a source type")
		}
		typ, err := sourceTypeFromObject(parameter.phrase.obj)
		if err == nil {
			typ, err = canonicalRuntimeType(typ, c.Semantics.Aliases)
		}
		if err != nil {
			return true, err
		}
		record, err := runtimeRecord(parameter.noun, typ, statement)
		if err != nil {
			return true, err
		}
		function.Inputs = append(function.Inputs, functionParameter{record, typ})
		prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: parameter.noun, Record: record})
	}
	for _, output := range signaturePhrase.orderedObjects() {
		typ, err := sourceTypeFromObject(output)
		if err == nil {
			typ, err = canonicalRuntimeType(typ, c.Semantics.Aliases)
		}
		if err != nil {
			return true, err
		}
		function.Outputs = append(function.Outputs, typ)
	}
	signature := function.signature()
	rec.runtimeType = &signature
	node.signature = &signature
	node.InputsDefined, node.OutputsDefined = true, true
	inputs, outputs, lifetime := signature.nativeSignature("'a")
	node.lifetime = lifetime
	for i, input := range function.Inputs {
		node.Inputs = append(node.Inputs, DefinitionProperty{Key: sourceModuleName(strings.ToLower(input.Record.ID)), Type: inputs[i]})
	}
	node.Outputs = outputs
	prepared.functions = append(prepared.functions, function)
	return true, nil
}

func (b *instructionBuilder) functionOperation(clause *clauseGram, ctx instructionContext, kind instructionKind) ([]*instruction, error) {
	current := ctx.newInstruction(kind)
	current.SourceToken, current.Application = clause.verb, clause
	for _, object := range clause.operands() {
		operand, err := b.objectValue(object, ctx)
		if err != nil {
			return nil, err
		}
		current.Arguments = append(current.Arguments, operand)
	}
	if kind == instructionReturn {
		if ctx.function == nil {
			return nil, lerrors.InvalidInput.Errorf("Return requires a Function activation")
		}
		_, isReturn, err := sourceReturnBinding(b.semantics, clause.verb, functionReturnContext(ctx.function))
		if err != nil {
			return nil, err
		}
		if !isReturn {
			return nil, lerrors.TypeMismatch.Errorf("Return belongs to a different Function constructor contract")
		}
		current.Function = ctx.function
		if err := checkFunctionValues("Return", ctx.function.Outputs, current.Arguments); err != nil {
			return nil, err
		}
	} else {
		if clause.verb.binding == nil || !clause.verb.binding.Record.hasInvocationFamily() {
			return nil, lerrors.Syntax.Errorf("Function invocation requires this binding's complete verb family")
		}
		target, err := b.tokenValue(clause.verb, ctx)
		if err != nil {
			return nil, err
		}
		current.Target = target
		signature := target.RuntimeType
		if signature.Kind == valueInvalid && target.Record != nil {
			signature, err = recordRuntimeType(target.Record)
			if err != nil {
				return nil, err
			}
		}
		if signature.Kind != valueFunction {
			return nil, lerrors.TypeMismatch.Errorf("invocation requires Function, got %s", signature.Kind)
		}
		for _, label := range clause.resultLabels() {
			result, err := b.tokenValue(label.noun, ctx)
			if err != nil {
				return nil, err
			}
			current.Results = append(current.Results, result)
		}
		if err := checkFunctionValues("invocation", signature.Inputs, current.Arguments); err != nil {
			return nil, err
		}
		if len(current.Results) != len(signature.Outputs) {
			return nil, lerrors.TypeMismatch.Errorf("invocation requires %d result names, got %d", len(signature.Outputs), len(current.Results))
		}
	}
	return []*instruction{current}, nil
}

func checkFunctionValues(operation string, types []runtimeTypeRef, values []*instructionValue) error {
	if len(types) != len(values) {
		return lerrors.TypeMismatch.Errorf("%s requires %d values, got %d", operation, len(types), len(values))
	}
	for i, wanted := range types {
		actual := values[i].RuntimeType
		if actual.Kind == valueInvalid {
			actual = runtimeTypeRef{Kind: values[i].Type}
		}
		if !wanted.accepts(actual) {
			if wanted.Kind == valueFunction && actual.Kind == valueFunction && wanted.Definition != actual.Definition {
				return lerrors.TypeMismatch.Errorf("%s value %d has a different Function constructor contract", operation, i+1)
			}
			return lerrors.TypeMismatch.Errorf("%s value %d requires %s, got %s", operation, i+1, wanted.Kind, actual.Kind)
		}
	}
	return nil
}

func (b *instructionBuilder) functionCaptures(function *sourceFunction) ([]*instructionValue, []*record) {
	var captures []*instructionValue
	var calls []*record
	seen, seenCalls := make(map[*record]bool), make(map[*record]bool)
	free := func(rec *record) bool {
		if rec == nil || rec == function.Record {
			return false
		}
		for _, input := range function.Inputs {
			if rec == input.Record {
				return false
			}
		}
		// Header siblings execute outside the body; Public only changes storage.
		scope := rec.storageScope
		if declaration := b.semantics.Declarations[rec]; declaration != nil {
			if declaration == function.Header {
				return true
			}
			scope = b.scopes.environment(declaration.source)
		}
		for ; scope != nil; scope = scope.parent {
			if scope == function.Scope {
				return false
			}
		}
		return true
	}
	call := func(rec *record) {
		if free(rec) && !seenCalls[rec] {
			seenCalls[rec] = true
			calls = append(calls, rec)
		}
	}
	var value func(*instructionValue)
	value = func(current *instructionValue) {
		if current == nil {
			return
		}
		value(current.Owner)
		value(current.Payload)
		value(current.Key)
		for _, element := range current.Elements {
			value(element)
		}
		rec := current.Record
		if free(rec) && current.Type != valueLexeme && !seen[rec] {
			seen[rec] = true
			captures = append(captures, current)
		}
	}
	var body func([]*instruction)
	body = func(instructions []*instruction) {
		for _, current := range instructions {
			value(current.Target)
			value(current.Value)
			value(current.Key)
			for _, argument := range current.Arguments {
				value(argument)
			}
			for _, captured := range current.Captures {
				value(captured)
			}
			for _, captured := range current.CaptureCalls {
				call(captured)
			}
			if current.Condition != nil {
				value(current.Condition.Left)
				value(current.Condition.Right)
			}
			if current.Kind == instructionCall && current.Callable != nil {
				call(current.Callable)
			} else {
				body(current.Actions)
			}
			if current.Kind == instructionAliasAction {
				call(current.Target.Record)
			}
			body(current.Then)
			body(current.Else)
			if current.Block != nil {
				body(current.Block.Body)
			}
			if current.Kind == instructionFunction && current.Function != nil {
				values, handles := b.functionCaptures(current.Function)
				for _, captured := range values {
					value(captured)
				}
				for _, captured := range handles {
					call(captured)
				}
			}
		}
	}
	body(function.Body)
	return captures, calls
}

// A signature owns its ordered items; type phrases cannot consume the next
// parameter/result or the enclosing constructor's directive body.
func signatureTypePrefix(tokens []*token) []*token {
	for index, tok := range tokens {
		if index > 0 && (tok.hasRole("conjunction", "mutual") || tok.hasRole("preposition", "conjoinment.directive")) {
			return tokens[:index]
		}
	}
	return tokens
}

func (b *instructionBuilder) functionAlias(site registrationSite, ctx instructionContext) ([]*instruction, error) {
	sourceToken, targetToken, err := site.aliasOperands()
	if err != nil {
		return nil, err
	}
	source, err := b.tokenValue(sourceToken, ctx)
	if err != nil {
		return nil, err
	}
	if source.Type != valueFunction {
		return nil, nil
	}
	target := b.semantics.Subjects[targetToken]
	if target == nil {
		return nil, lerrors.Internal.Errorf("Function alias has no binding")
	}
	typ := source.RuntimeType
	target.runtimeType = &typ
	target.runtimeFunctionAlias = true
	current := ctx.newInstruction(instructionAssign)
	current.Target = &instructionValue{Kind: operandSymbol, Type: valueFunction, RuntimeType: typ, Record: target, ID: target.ID, Runtime: true}
	current.Value = source
	return []*instruction{current}, nil
}

// Signature item grammar is selected by its enclosing signature, never by a
// general declaration; otherwise a quoted native definition becomes a type.
func inferredSignatureCases(cases map[string]string) map[string]string {
	return withoutGrammarCase(cases, "signature")
}
func withoutGrammarCase(cases map[string]string, excluded ...string) map[string]string {
	result := maps.Clone(cases)
	for _, name := range excluded {
		delete(result, name)
	}
	return result
}
