package Lyger

import (
	"maps"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/l-programming-language/l/lerrors"
)

func (fn *sourceFunction) returnsNativeText() bool {
	return fn != nil && fn.Native && len(fn.Constructor.Outputs) == 1 && fn.Constructor.Outputs[0] == "&str"
}

// Native inputs and local results carry source-owned reference labels.
func nativeReferenceRecord(statement *lStatement, tok *token, name string, text bool) (*record, error) {
	word := newLexeme("noun")
	if err := word.reLabel(string(tok.rawBytes)); err != nil {
		return nil, err
	}
	argument := definitionReferenceArgument(name)
	argument.source = statement.source.Span
	if text {
		argument.Kind = definitionArgText.String()
	}
	return &record{ID: word.Root, Type: "lexeme.noun.generic", Value: &entry{Type: storageLexeme, Lexeme: word}, definitionArgument: &argument}, nil
}

// Actor results keep their declared type in both ordinary and native bodies.
func (c *Compilation) prepareDefinitionBindingSite(statement *lStatement, site registrationSite, prepared *statementRegistration) (bool, error) {
	target, object := site.label, site.valueObject()
	if target == nil || target.scope == nil || object == nil || object.noun == nil || site.parameter || site.isDescriptor() || site.isAlias() {
		return false, nil
	}
	fn := target.scope.function
	native := target.scope.kind == lexicalProcess || fn != nil && fn.Native && fn.Header != statement
	if !native && runtimeReadPhrase(object) != nil {
		return false, nil
	}
	input, err := object.textOperand()
	if err != nil || input.noun.binding == nil {
		return false, err
	}
	selected := input.noun.binding.Record
	if selected.Value.Primitive != nil && selected.Value.Runtime == nil {
		return false, nil
	}
	typ := selected.runtimeType
	if input.callsFunction() {
		if err := input.requireActor(); err != nil {
			return true, err
		}
		if typ == nil || len(typ.Outputs) != 1 {
			return true, lerrors.TypeMismatch.Errorf("actor operand requires a verb with one result")
		}
		typ = &typ.Outputs[0]
	} else if !native {
		return false, nil
	}
	var rec *record
	if typ != nil {
		rec, err = runtimeRecord(target, *typ, statement)
	} else {
		arg := selected.definitionArgument
		text := input.noun.binding.Form == "objective" && selected.function.returnsNativeText() || arg != nil && arg.Kind == "Text"
		rec, err = nativeReferenceRecord(statement, target, "", text)
	}
	if err != nil {
		return true, err
	}
	if input != object && localArgument(rec, "").Kind != "Text" {
		return true, lerrors.TypeMismatch.Errorf("Text construction requires Text")
	}
	if native {
		node, err := c.constructObject(input, make(map[*descriptorRule]bool))
		if err != nil {
			return true, err
		}
		if node.Name == "" {
			node.Name = sourceModuleName(strings.ToLower(rec.ID))
		}
		rec.staticConstructor, node.local = node, rec
	} else {
		rec.Value.Runtime.Expression = object
	}
	prepared.declarations = append(prepared.declarations, extractedDeclaration{Token: target, Record: rec})
	return true, nil
}

// Keep the logical signature of a typed binding even when there is no
// declaration here (a parameter or a Function returned by a call).
type callableReference struct {
	owner           *record
	binding         *record
	signature       *runtimeTypeRef
	inputs, outputs int
	nativeText      bool
	entry           *object // structural Main, already checked for zero inputs and outputs
}

func (arg DefinitionArgument) selected(binding *record) DefinitionArgument {
	if arg.callable != nil {
		proof := *arg.callable
		proof.binding = binding
		arg.callable = &proof
	}
	return arg
}

func (argument DefinitionArgument) validateCallable(args []DefinitionArgument) error {
	proof := argument.callable
	if proof == nil || argument.reference == "" {
		return lerrors.TypeMismatch.Errorf("Callable requires a resolved Function reference")
	}
	if proof.entry == nil && !proof.binding.hasInvocationFamily() {
		return lerrors.Syntax.Errorf("Function invocation requires this binding's complete verb family")
	}
	if len(args) != proof.inputs {
		return lerrors.InvalidInput.Errorf("Function %s requires %d arguments, got %d", argument.reference, proof.inputs, len(args))
	}
	if proof.signature != nil {
		return checkArguments("Function input", proof.signature.Inputs, args)
	}
	return nil
}

func checkArguments(operation string, types []runtimeTypeRef, args []DefinitionArgument) error {
	for i, typ := range types {
		arg, _ := args[i].boundResult()
		if typ.Kind == valueFunction {
			if arg.callable != nil && arg.callable.signature != nil && typ.accepts(*arg.callable.signature) {
				continue
			}
		} else if typ.Kind.String() == arg.Kind {
			continue
		}
		return lerrors.TypeMismatch.Errorf("%s %d requires %s, got %s", operation, i+1, typ.Kind, arg.Kind)
	}
	return nil
}

func (c *Compilation) applyCallable(target DefinitionArgument, args []DefinitionArgument) (DefinitionInstance, error) {
	if err := target.validateCallable(args); err != nil {
		return DefinitionInstance{}, err
	}
	key, err := target.referenceAtom()
	if err != nil {
		return DefinitionInstance{}, err
	}
	if declaration := c.Semantics.Declarations[target.callable.binding]; declaration != nil && target.source.Path == "" {
		target.source = declaration.source.Span
	}
	template, err := ParseDefinitionTemplate([]byte("KY{|Key: ~("+key+")~, Inputs: ~&[<@Inputs|Atoms@>]&~|}"), target.source)
	if err != nil {
		return DefinitionInstance{}, err
	}
	// This single key has a lexical binding. Instantiation still records
	// fixed host calls from its operands for enclosing pattern checks.
	template.fixedCalls, template.dependencies = nil, target.dependencies
	call, err := c.instantiateTemplate(template, map[string]DefinitionArgument{"Inputs": definitionAtomListArgument(args...)})
	if err != nil {
		return DefinitionInstance{}, err
	}
	call.call = target.callable
	binding := DefinitionBinding{Slot: DefinitionSlot{Name: "Key"}, Kind: target.Kind, Emitted: key}
	if target.source.Path != "" {
		binding.Sources = []SourceSpan{target.source}
	}
	call.Bindings = append([]DefinitionBinding{binding}, call.Bindings...)
	return call, nil
}

// A reference and a call use the same selected binding. Only the call
// consumes invocation permission. A local needs no declaration dependency.
func (c *Compilation) callable(binding *record, active, dynamic map[*record]bool) (DefinitionArgument, *sourceFunction, error) {
	rec := binding
	seen := make(map[*record]bool)
	var qualified *objectGram
	for rec != nil {
		var err error
		rec, err = canonicalRecord(rec, c.Semantics.Aliases)
		if err != nil {
			return DefinitionArgument{}, nil, err
		}
		local := c.locals[rec]
		if qualified != nil && (local.callable != nil || rec.function != nil) {
			if !binding.hasInvocationFamily() {
				return DefinitionArgument{}, nil, lerrors.Syntax.Errorf("Function invocation requires this binding's complete verb family")
			}
			return DefinitionArgument{}, nil, qualified.checkScalar()
		}
		if local.callable != nil {
			return local.selected(binding), nil, nil
		}
		if fn := rec.function; fn != nil {
			name := fn.Constructor.Name
			// A Process can be passed to a pattern before that pattern
			// introduces its locals. Pin selected module items to their owner.
			if c.definitionReturn.inProcess || c.definitionUnicode || !c.fixedCall(name, nil) {
				name = "self::" + name
			}
			arg := definitionReferenceArgument(name)
			arg.callable = &callableReference{owner: fn.Definition, binding: binding, signature: fn.Constructor.signature, inputs: len(fn.Constructor.Inputs), outputs: len(fn.Constructor.Outputs), nativeText: fn.returnsNativeText()}
			if !active[fn.Record] {
				decl, err := c.functionDefinition(fn, active, dynamic)
				if err != nil {
					return DefinitionArgument{}, nil, err
				}
				arg.dependencies = []DefinitionInstance{decl}
			}
			return arg, fn, nil
		}
		if rec.isFunction() || c.Semantics.Declarations[rec] == nil {
			break
		}
		if seen[rec] {
			return DefinitionArgument{}, nil, lerrors.Cycle.Errorf("recursive definition invocation: %s", rec.ID)
		}
		seen[rec] = true
		shape, err := c.Semantics.selectedDefinition(rec)
		if err != nil {
			return DefinitionArgument{}, nil, err
		}
		rec, err = c.transparentReference(shape.object)
		if err != nil {
			return DefinitionArgument{}, nil, err
		}
		if rec != nil && (shape.object.phrase != nil || shape.object.article.hasRole("article", "none")) {
			qualified = shape.object
		}
	}
	return DefinitionArgument{}, nil, nil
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

func (c *Compilation) functionDefinition(function *sourceFunction, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	defer c.withDefinitionReturn(sourceReturnContext{function: function})()
	defer c.definitionScope()()
	for _, input := range function.Constructor.Inputs {
		c.definitionUsed[strings.TrimPrefix(input.Key, "r#")] = true
	}
	active[function.Record] = true
	defer delete(active, function.Record)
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
	if c.contractRecorder != nil {
		c.contractRecorder.recordLowering(function.Record, declaration, nil)
	}
	return declaration, nil
}

func (c *Compilation) composeInstructions(instructions []*instruction, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	planner := &orchestrationPlanner{semantics: c.Semantics}
	body, flow, err := planner.instructions(instructions, newOrchestrationFlow())
	if err != nil {
		return DefinitionInstance{}, err
	}
	composer := &nativeInstructionComposer{compilation: c, active: active, dynamic: dynamic}
	result, err := composer.instructions(body)
	result.returns = result.returns || !flow.live
	return result, err
}

// Reserve explicit native exports first, then allocate source Functions in
// declaration order. A local may shadow a module item but never redirect it.
func (c *Compilation) allocateDefinitionNames() {
	used := map[string]bool{"main": true}
	c.definitionReserved = make(map[string]bool)
	for _, scoped := range c.Scope.Ordered {
		fn := scoped.Scope.function
		if fn != nil && fn.Header == scoped.Statement {
			c.definitionFunctions = append(c.definitionFunctions, fn)
			name := strings.TrimPrefix(fn.Constructor.Name, "r#")
			used[name] = true
			c.definitionUnicode = c.definitionUnicode || utf8.RuneCountInString(name) != len(name)
			for _, input := range fn.Constructor.Inputs {
				c.definitionReserved[strings.TrimPrefix(input.Key, "r#")] = true
				c.definitionUnicode = c.definitionUnicode || utf8.RuneCountInString(input.Key) != len(input.Key)
			}
		}
	}
	for _, fn := range c.definitionFunctions {
		if fn.Constructor.Name == "" {
			fn.Constructor.Name = allocateName(used, sourceModuleName(strings.ToLower(fn.Record.ID)))
		}
	}
	maps.Copy(c.definitionReserved, used)
}

func (c *Compilation) definitionScope() func() {
	outer, used, next := c.locals, c.definitionUsed, c.definitionTemporary
	c.locals, c.definitionUsed, c.definitionTemporary = make(map[*record]DefinitionArgument), make(map[string]bool), 0
	return func() { c.locals, c.definitionUsed, c.definitionTemporary = outer, used, next }
}

func (c *Compilation) branchScope() func() {
	outer, used := c.locals, c.definitionUsed
	c.locals, c.definitionUsed = maps.Clone(outer), maps.Clone(used)
	return func() { c.locals, c.definitionUsed = outer, used }
}

// Authored intermediate labels and compiler temporaries share the caller's
// lexical namespace. Rust raw identifiers select the same name.
func (c *Compilation) definitionLabel(preferred string) string {
	if preferred != "" && (!validDefinitionNativeName(preferred) || preferred == "_") {
		return preferred // Leave invalid labels for the checked Label slot.
	}
	// Rust normalizes Unicode identifiers. Keep local labels in a disjoint
	// ASCII namespace when byte equality cannot establish distinct names.
	if c.definitionUnicode || utf8.RuneCountInString(preferred) != len(preferred) {
		preferred = ""
	}
	for {
		name := strings.TrimPrefix(preferred, "r#")
		if _, taken := c.definitionUsed[name]; name != "" && !c.definitionReserved[name] && !taken {
			c.definitionUsed[name] = true
			return preferred
		}
		preferred = "__l_nested_" + strconv.Itoa(c.definitionTemporary)
		c.definitionTemporary++
	}
}

func (c *Compilation) process(body DefinitionInstance) (DefinitionInstance, error) {
	process, err := c.builtinRecord("Process")
	if err != nil {
		return DefinitionInstance{}, err
	}
	return c.instantiateSourceCall(process, nil, []DefinitionArgument{{Kind: "Definition", Definition: &body}}, nil, nil, make(map[*record]bool), nil)
}

func (c *Compilation) functionBody(function *sourceFunction, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	if len(function.Body) == 0 {
		return DefinitionInstance{}, lerrors.InvalidInput.Errorf("Function %s has an empty body", function.Record.ID)
	}
	if function.Native {
		for _, input := range function.Constructor.InputTokens {
			rec := c.Semantics.Subjects[input]
			c.locals[rec] = *rec.definitionArgument
		}
		body, err := c.composeInstructions(function.Body, active, dynamic)
		if err == nil && !body.returns && len(function.Constructor.Outputs) > 0 {
			return DefinitionInstance{}, lerrors.InvalidInput.Errorf("Function %s does not return on every continuing path", function.Record.ID)
		}
		return body, err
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
		c.locals[param] = localArgument(param, function.Constructor.Inputs[i].Key)
	}
	composer := nativeInstructionComposer{compilation: c, active: active, dynamic: dynamic}
	return composer.instructions(fn.Body.Body)
}

func localArgument(record *record, name string) DefinitionArgument {
	arg := definitionReferenceArgument(name)
	if record.definitionArgument != nil {
		arg.Kind = record.definitionArgument.Kind
	}
	arg.setReferenceType(record, record.runtimeType)
	return arg
}

func (arg *DefinitionArgument) setReferenceType(record *record, t *runtimeTypeRef) {
	if t != nil {
		if t.Kind == valueFunction {
			arg.callable = &callableReference{owner: t.Definition, binding: record, signature: t, inputs: len(t.Inputs), outputs: len(t.Outputs)}
		} else {
			arg.Kind = t.Kind.String()
		}
	}
}

func (c *Compilation) bindCallResults(instance DefinitionInstance, labels []*subjectGram) (DefinitionInstance, error) {
	if instance.call == nil || len(labels) != instance.call.outputs {
		return DefinitionInstance{}, lerrors.TypeMismatch.Errorf("invalid Function result binding with %d names", len(labels))
	}
	name := c.definitionLabel("")
	instance.call = nil // All outputs have distinct consumers.
	bound, err := instance.bindResult(definitionReferenceArgument(name))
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
