package Lyger

import (
	"strconv"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// Native inputs and local results carry source-owned reference labels.
func nativeReferenceRecord(statement *lStatement, tok *token, name string) (*record, error) {
	word := newLexeme("noun")
	if err := word.reLabel(string(tok.rawBytes)); err != nil {
		return nil, err
	}
	argument := definitionReferenceArgument(name)
	argument.source = statement.source.Span
	return &record{ID: word.Root, Type: "lexeme.noun.generic", Value: &entry{Type: storageLexeme, Lexeme: word}, definitionArgument: &argument}, nil
}

// A local constructor declaration names its result through the selected
// definition's existing name slot. The binding is lexical and source-owned.
func (c *Compilation) prepareDefinitionBindingSite(statement *lStatement, site registrationSite, prepared *statementRegistration) (bool, error) {
	if site.parameter || site.isDescriptor() {
		return false, nil
	}
	target, err := site.target()
	if err != nil {
		return false, err
	}
	if target == nil || target.scope == nil || target.scope.kind != lexicalProcess && (target.scope.function == nil || !target.scope.function.Native || target.scope.function.Header == statement) {
		return false, nil
	}
	object := site.valueObject()
	if object == nil || object.noun == nil || object.noun.binding == nil {
		return false, nil
	}
	node, err := c.constructObject(object, make(map[*descriptorRule]bool))
	if err != nil {
		return true, err
	}
	rec, err := nativeReferenceRecord(statement, target, node.Name)
	if err != nil {
		return true, err
	}
	if node.Name == "" {
		node.Name = sourceModuleName(strings.ToLower(rec.ID))
	}
	rec.definitionArgument.reference, rec.staticConstructor, node.local = node.Name, node, rec
	prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: target, Record: rec})
	return true, nil
}

type callableReference struct {
	binding *record
	target  *constructionNode
	entry   *object // only the owning source Object may supply the structural Main
}

func (argument DefinitionArgument) validateCallable(arity int) error {
	proof := argument.callable
	if proof == nil || proof.target == nil || argument.reference == "" {
		return lerrors.TypeMismatch.Errorf("Callable requires a resolved Function reference")
	}
	if proof.entry == nil && !proof.binding.hasInvocationFamily() {
		return lerrors.Syntax.Errorf("Function invocation requires this binding's complete verb family")
	}
	if arity != len(proof.target.Inputs) {
		return lerrors.InvalidInput.Errorf("Function %s requires %d arguments, got %d", proof.target.Name, len(proof.target.Inputs), arity)
	}
	return nil
}

func callableArgument(binding *record, function *sourceFunction) DefinitionArgument {
	argument := definitionReferenceArgument(function.Constructor.Name)
	argument.callable = &callableReference{binding: binding, target: function.Constructor}
	if function.Header != nil {
		argument.source = function.Header.source.Span
	}
	return argument
}

// Invoke belongs to a private core paragraph. Use its selected header even
// when the callable and operand slots are inherited from an inner constructor.
func (c *Compilation) applyCallable(target DefinitionArgument, args []DefinitionArgument, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	if err := target.validateCallable(len(args)); err != nil {
		return DefinitionInstance{}, err
	}
	if sig := target.callable.target.signature; sig != nil {
		for i, typ := range sig.Inputs {
			arg, _ := args[i].boundResult()
			if typ.Kind == valueFunction {
				if arg.callable != nil && arg.callable.target.signature != nil && typ.accepts(*arg.callable.target.signature) {
					continue
				}
			} else if typ.Kind.String() == arg.Kind {
				continue
			}
			return DefinitionInstance{}, lerrors.TypeMismatch.Errorf("Function input %d requires %s, got %s", i+1, typ.Kind, arg.Kind)
		}
	}
	var invoke *record
	for rec, statement := range c.Semantics.Declarations {
		if statement.source.Unit.Kind == SourceBuiltin && rec.storageScope.isParagraph() && strings.EqualFold(rec.ID, "Invoke") {
			if invoke != nil {
				return DefinitionInstance{}, lerrors.InvalidConfiguration.Errorf("ambiguous builtin definition Invoke")
			}
			invoke = rec
		}
	}
	if invoke == nil {
		return DefinitionInstance{}, lerrors.InvalidConfiguration.Errorf("builtin definition Invoke is absent")
	}
	header, err := c.sourceHeader(invoke, false, make(map[*record]bool))
	if err != nil {
		return DefinitionInstance{}, err
	}
	slots := header.parameters
	if !invoke.hasInvocationFamily() || len(slots) != 2 || slots[0].Type != "Callable" || slots[1].Type != "Atoms" {
		return DefinitionInstance{}, lerrors.InvalidConfiguration.Errorf("Invoke requires ordered Callable and Atoms slots")
	}
	bindings := map[string]DefinitionArgument{slots[0].Name: target, slots[1].Name: definitionAtomListArgument(args...)}
	invocation, err := c.bindDefinition(invoke, bindings, active, dynamic)
	if err == nil {
		invocation.call = target.callable.target
	}
	return invocation, err
}

func (c *Compilation) invokeFunctionDefinition(binding *record, function *sourceFunction, args []DefinitionArgument, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	target := callableArgument(binding, function)
	invocation, err := c.applyCallable(target, args, active, dynamic)
	if err != nil {
		return DefinitionInstance{}, err
	}
	invocation.definition = function.Record
	err = c.functionDependency(function, &invocation.Dependencies, active, dynamic)
	return invocation, err
}

// A bare Function word supplies its canonical callable reference. Construction
// remains explicit through the initialization modifier or supplied operands.
func (c *Compilation) functionReferenceArgument(object *objectGram, active, dynamic map[*record]bool) (DefinitionArgument, bool, error) {
	binding, err := c.transparentReference(object)
	if err != nil {
		return DefinitionArgument{}, false, err
	}
	function, err := c.nativeFunctionReference(binding)
	if err != nil || function == nil {
		return DefinitionArgument{}, false, err
	}
	if object.article.hasRole("article", "none") {
		return DefinitionArgument{}, false, lerrors.Unsupported.Errorf("No cannot qualify a Function reference")
	}
	argument := callableArgument(binding, function)
	argument.source = c.operandSource(object.noun)
	err = c.functionDependency(function, &argument.dependencies, active, dynamic)
	return argument, true, err
}

func (c *Compilation) functionDependency(function *sourceFunction, dependencies *[]DefinitionInstance, active, dynamic map[*record]bool) error {
	if !active[function.Record] {
		declaration, err := c.functionDefinition(function, active, dynamic)
		if err != nil {
			return err
		}
		*dependencies = append(*dependencies, declaration)
	}
	return nil
}

// These are reference-only views. Construction and descriptor transformations
// retain their own semantics instead of acquiring another word's call authority.
func (c *Compilation) transparentReference(object *objectGram) (*record, error) {
	if object == nil || object.noun == nil || object.noun.binding == nil || object.name != nil || object.directivePhrase() != nil || nominalContext(nil, object.adjectives) {
		return nil, nil
	}
	for _, modifier := range valueModifiers(object.adjectives) {
		descriptor, err := c.descriptorFor(modifier)
		if err != nil || descriptor != nil {
			return nil, err
		}
	}
	node, err := c.constructObject(object, make(map[*descriptorRule]bool))
	if err != nil || len(node.Arguments) != 0 {
		return nil, err
	}
	return object.noun.binding.Record, nil
}

func (c *Compilation) nativeFunctionReference(rec *record) (*sourceFunction, error) {
	seen := make(map[*record]bool)
	for rec != nil {
		var err error
		rec, err = canonicalRecord(rec, c.Semantics.Aliases)
		if err != nil {
			return nil, err
		}
		if rec.function != nil {
			return rec.function, nil
		}
		if rec.isFunction() {
			return nil, nil
		}
		if seen[rec] {
			return nil, lerrors.Cycle.Errorf("recursive definition invocation: %s", rec.ID)
		}
		seen[rec] = true
		if c.Semantics.Declarations[rec] == nil {
			return nil, nil
		}
		selected, err := c.Semantics.selectedDefinition(rec)
		if err != nil {
			return nil, err
		}
		rec, err = c.transparentReference(selected.object)
		if err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func (c *Compilation) functionDefinition(function *sourceFunction, active, dynamic map[*record]bool) (result DefinitionInstance, resultErr error) {
	defer c.withDefinitionReturn(functionReturnContext(function))()
	defer func() {
		if resultErr == nil && c.contractRecorder != nil {
			c.contractRecorder.recordLowering(function.Record, result, nil)
		}
	}()
	defer c.definitionScope()()
	active[function.Record] = true
	defer delete(active, function.Record)
	if len(function.Body) == 0 {
		return DefinitionInstance{}, lerrors.InvalidInput.Errorf("Function %s has an empty body", function.Record.ID)
	}
	defer c.localScope()()
	body, err := c.functionBody(function, active, dynamic)
	if err != nil {
		return DefinitionInstance{}, err
	}
	process, err := c.process(body)
	if err != nil {
		return DefinitionInstance{}, err
	}
	declaration, err := c.instantiateFunctionConstructor(function.Constructor, DefinitionArgument{Kind: definitionArgDefinition.String(), Definition: &process}, false, active)
	if err != nil {
		return DefinitionInstance{}, err
	}
	owned, err := c.declarationDependencies(function.Record)
	if err != nil {
		return DefinitionInstance{}, err
	}
	declaration.Dependencies = append(declaration.Dependencies, owned...)
	declaration.Bindings = append(declaration.Bindings, body.Bindings...)
	declaration.definition, declaration.Symbol, declaration.Span = function.Record, function.Record.ID, function.Header.source.Span
	return declaration, nil
}

func (c *Compilation) composeInstructions(instructions []*instruction, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	planner := &orchestrationPlanner{semantics: c.Semantics}
	body, _, err := planner.instructions(instructions, newOrchestrationFlow())
	if err != nil {
		return DefinitionInstance{}, err
	}
	composer := &nativeInstructionComposer{compilation: c, active: active, dynamic: dynamic}
	return composer.instructions(body)
}

func (c *Compilation) definitionScope() func() {
	if c.definitionReserved == nil || c.definitionStatements != len(c.Statements) {
		c.definitionReserved = make(map[string]bool)
		c.definitionStatements = len(c.Statements)
		// Labels may be supplied by signature keys, local declarations, or
		// explicit constructor names. Conservatively retain each source token's
		// exact and ordinary-local spelling; no authored name is forbidden.
		for _, statement := range c.Statements {
			for _, token := range statement.tokens {
				name := unquoteImportWord(token.rawBytes)
				if strings.HasPrefix(strings.ToLower(name), "__l_nested_") {
					c.definitionReserved[name] = true
					c.definitionReserved[strings.ToLower(name)] = true
				}
			}
		}
	}
	c.definitionTemporaries = append(c.definitionTemporaries, 0)
	return func() { c.definitionTemporaries = c.definitionTemporaries[:len(c.definitionTemporaries)-1] }
}
func (c *Compilation) definitionLabel() string {
	index := len(c.definitionTemporaries) - 1
	if index < 0 {
		panic("definition label has no expansion scope")
	}
	for {
		name := "__l_nested_" + strconv.Itoa(c.definitionTemporaries[index])
		c.definitionTemporaries[index]++
		if !c.definitionReserved[name] {
			return name
		}
	}
}

func (c *Compilation) localScope() func() {
	previous := c.locals
	c.locals = make(map[*record]DefinitionArgument)
	return func() { c.locals = previous }
}

func (c *Compilation) process(body DefinitionInstance) (DefinitionInstance, error) {
	return c.instantiateBuiltin("Process", map[string]DefinitionArgument{"Definitions": {Kind: "Syllables", Syllables: []string{body.Expression}, sequence: []DefinitionInstance{body}}})
}

func (c *Compilation) functionBody(function *sourceFunction, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	if function.Native {
		return c.composeInstructions(function.Body, active, dynamic)
	}
	p := newOrchestrationPlanner(c.Semantics, dynamic)
	fn := &orchestrationFunction{Source: function, Body: p.newBlock(function.Scope)}
	if len(function.CaptureCalls) > 0 {
		return DefinitionInstance{}, lerrors.Unsupported.Errorf("Function %s requires a runtime action capture", function.Record.ID)
	}
	for _, capture := range function.Captures {
		owner, err := canonicalRecord(capture.Record, c.Semantics.Aliases)
		if err != nil {
			return DefinitionInstance{}, err
		}
		if owner.function == nil {
			return DefinitionInstance{}, lerrors.Unsupported.Errorf("Function %s requires runtime capture %s", function.Record.ID, capture.Record.ID)
		}
		fn.Captures = append(fn.Captures, &orchestrationValue{Record: capture.Record, Type: valueFunction, RuntimeType: capture.RuntimeType})
	}
	if err := p.planFunctionBody(fn, newOrchestrationFlow()); err != nil {
		return DefinitionInstance{}, err
	}
	for i, param := range function.Inputs {
		c.locals[param.Record] = localArgument(param.Record, function.Constructor.Inputs[i].Key)
	}
	composer := nativeInstructionComposer{compilation: c, active: active, dynamic: dynamic}
	return composer.instructions(fn.Body.Body)
}

func localArgument(record *record, name string) DefinitionArgument {
	return typedReference(record, record.runtimeType, name)
}
func typedReference(record *record, t *runtimeTypeRef, name string) DefinitionArgument {
	arg := definitionReferenceArgument(name)
	if t != nil {
		if t.Kind == valueFunction {
			arg.callable = &callableReference{binding: record, target: &constructionNode{signature: t, Name: name, Inputs: make([]DefinitionProperty, len(t.Inputs)), Outputs: make([]string, len(t.Outputs))}}
		} else {
			arg.Kind = t.Kind.String()
		}
	}
	return arg
}

func (c *Compilation) bindCallResults(instance DefinitionInstance, labels []*subjectGram) (DefinitionInstance, error) {
	if instance.call == nil || len(labels) != len(instance.call.Outputs) {
		return DefinitionInstance{}, lerrors.TypeMismatch.Errorf("invalid Function result binding with %d names", len(labels))
	}
	name := c.definitionLabel()
	bound, err := bindDefinitionResult(definitionReferenceArgument(name), DefinitionArgument{Kind: "Definition", Definition: &instance})
	if err != nil {
		return DefinitionInstance{}, err
	}
	bound.definition = instance.definition
	for i, label := range labels {
		rec := c.Semantics.Subjects[label.noun]
		if rec == nil {
			return DefinitionInstance{}, lerrors.UnresolvedReference.Errorf("unbound Function result")
		}
		ref := name
		if len(labels) > 1 {
			ref += "." + strconv.Itoa(i)
		}
		c.locals[rec] = localArgument(rec, ref)
	}
	return bound, nil
}
