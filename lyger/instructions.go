package Lyger

import (
	"fmt"
	"sort"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// instruction is an ordered outer-program effect. Calls retain their source
// declaration and synchronous expansion; no instruction executes during compile.
type instruction struct {
	Application        *clauseGram
	Constructor        *constructionNode
	Key                *instructionValue
	Kind               instructionKind
	Source             SourceSpan
	SourceToken        *token
	Statement          *lStatement
	Order              int
	Definition         *lStatement
	CallSite           *lStatement
	Target             *instructionValue
	Value              *instructionValue
	Condition          *instructionCondition
	Then               []*instruction
	Else               []*instruction
	ElseStatement      *lStatement
	Actions            []*instruction
	Block              *scopedInstructions
	Synchronous        bool
	Callable           *record
	Captures           []*instructionValue
	CaptureCalls       []*record
	Function           *sourceFunction
	Arguments, Results []*instructionValue
}

// A symbol reference remains a reference even when its record contains a
// compile-time value. Runtime distinguishes conditional assignments and member
// reads from literal values; Output's bytes are never trimmed or normalized.
type instructionValue struct {
	Atom        *DefinitionArgument
	RuntimeType runtimeTypeRef
	Elements    []*instructionValue
	Key         *instructionValue
	Kind        operandKind
	Type        valueType
	ID          string
	Record      *record
	Literal     *primitive
	Owner       *instructionValue
	Member      nativeMember
	Payload     *instructionValue
	Token       *token
	Runtime     bool
	Argument    *instructionValue
}

type instructionCondition struct {
	Operator string
	Left     *instructionValue
	Right    *instructionValue
	Negated  bool
	Terms    []*instructionCondition
}

type instructionBuilder struct {
	semanticResolver
	ordered     map[*lStatement]scopedStatement
	activeCalls map[*record]bool
	captures    map[*record]*instruction
}

type instructionContext struct {
	function  *sourceFunction
	statement *lStatement
	order     int
	arguments map[*token]*instructionValue
	owner     *instructionValue
	callSite  *lStatement
}

func instructionType(record *record) (valueType, error) {
	if record == nil {
		return valueInvalid, lerrors.Internal.Errorf("instruction requires a resolved record")
	}
	value, err := record.Value.value()
	if err != nil {
		return valueInvalid, fmt.Errorf("read instruction value %s: %w", record.ID, err)
	}
	return value.Type, nil
}

func (b *instructionBuilder) symbolValue(tok *token) (*instructionValue, error) {
	found, err := b.reference(tok)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, lerrors.UnresolvedReference.Errorf("unresolved instruction reference %q", tok.rawBytes)
	}
	var original *record
	if binding, ok := b.scopes.Pronouns[tok]; ok {
		original = b.semantics.Subjects[binding.TargetToken]
	} else if tok.isDeclare() {
		original = b.semantics.Subjects[tok]
	} else if tok.binding != nil {
		original = tok.binding.Record
	}
	if original != nil && original.runtimeFunctionAlias {
		found = original
	}
	runtime := found.Value.Runtime != nil
	if declaration := b.semantics.Declarations[found]; declaration != nil && declaration.sGram != nil && declaration.sGram.predicate != nil {
		runtime = runtime || len(declaration.sGram.predicate.conditionals) > 0
	}
	typ, err := recordRuntimeType(found)
	if err != nil {
		return nil, err
	}
	return &instructionValue{Kind: operandSymbol, Type: typ.Kind, RuntimeType: typ, ID: found.ID, Record: found, Token: tok, Runtime: runtime}, nil
}

func (b *instructionBuilder) argumentValue(tok *token, ctx instructionContext) (*instructionValue, error) {
	if actual := ctx.arguments[tok]; actual != nil {
		return actual, nil
	}
	if binding, ok := b.scopes.Pronouns[tok]; ok && binding.Kind == scopeActionArgument {
		if actual := ctx.arguments[binding.TargetToken]; actual != nil {
			return actual, nil
		}
		return nil, lerrors.UnresolvedReference.Errorf("unbound action argument %s", binding.SubjectID)
	}
	return nil, nil
}

func (b *instructionBuilder) tokenValue(tok *token, ctx instructionContext) (*instructionValue, error) {
	if tok == nil {
		return nil, lerrors.Internal.Errorf("instruction operand has no noun token")
	}
	if actual, err := b.argumentValue(tok, ctx); actual != nil || err != nil {
		return actual, err
	}
	if _, ok := b.scopes.Pronouns[tok]; ok || tok.binding != nil || tok.isDeclare() {
		return b.symbolValue(tok)
	}
	if tok.mem != nil && tok.mem.Type == storagePrimitive && tok.mem.Primitive != nil && tok.mem.Primitive.Type != valueUnknown && tok.mem.Primitive.Type != valueNone {
		literal := *tok.mem.Primitive
		literal.Bytes = append([]byte(nil), literal.Bytes...)
		value, err := tok.mem.value()
		if err != nil {
			return nil, err
		}
		kind := value.Type
		return &instructionValue{Kind: operandLiteral, Type: kind, RuntimeType: runtimeTypeRef{Kind: kind}, Literal: &literal, Token: tok}, nil
	}
	if lex := tok.lexeme(); lex != nil && strings.HasPrefix(lex.Type, "functional.") {
		if ctx.owner == nil {
			return nil, lerrors.InvalidInput.Errorf("member %s has no instruction owner", lex.Root)
		}
		owner := ctx.owner
		if owner.Type != valueApp && owner.Record != nil && owner.Record.Value.Runtime != nil {
			if rec := owner.Record.Value.Runtime.Owner; rec != nil {
				kind, err := instructionType(rec)
				if err != nil {
					return nil, err
				}
				owner = &instructionValue{Kind: operandSymbol, Type: kind, ID: rec.ID, Record: rec}
			}
		}
		return instructionMember(owner, tok)
	}
	return b.symbolValue(tok)
}

func instructionMember(owner *instructionValue, member *token) (*instructionValue, error) {
	spec, ok := nativeMemberFor(owner.Type, member.lexeme())
	if !ok {
		return nil, lerrors.TypeMismatch.Errorf("invalid runtime member %q on %s", member.rawBytes, owner.Type)
	}
	kind, _ := spec.ValueType()
	return &instructionValue{Kind: operandMember, Type: kind, Owner: owner, Member: spec, Token: member, Runtime: true}, nil
}

func (b *instructionBuilder) nominalValue(noun *token, tokens []*token, ctx instructionContext) (*instructionValue, error) {
	if ctx.function != nil && ctx.function.Native {
		argument, err := argumentFromToken(noun)
		if err != nil {
			return nil, err
		}
		argument.source = ctx.statement.source.Span
		return &instructionValue{Kind: operandLiteral, Atom: &argument, Token: noun}, nil
	}
	if noun != nil && (noun.binding != nil || noun.isDeclare()) {
		return b.tokenValue(noun, ctx)
	}
	for _, current := range tokens {
		if current == noun {
			break
		}
		if _, possessive := possessiveOwner(string(current.rawBytes)); possessive {
			owner, err := b.tokenValue(current, ctx)
			if err != nil {
				return nil, err
			}
			return instructionMember(owner, noun)
		}
	}
	return b.tokenValue(noun, ctx)
}

func (b *instructionBuilder) objectValue(object *objectGram, ctx instructionContext) (*instructionValue, error) {
	if object == nil {
		return nil, lerrors.Internal.Errorf("instruction operand has no object grammar")
	}
	if actual, err := b.argumentValue(object.noun, ctx); actual != nil || err != nil {
		return actual, err
	}
	construct := nominalContext(nil, object.adjectives) || object.phrase != nil || object.clause != nil || object.article.hasRole("article", "none")
	if construct && object.noun.binding != nil && object.noun.binding.Record.isFunction() && !(runtimeInitialization(object) && runtimeReadPhrase(object) != nil) {
		if err := object.requireActor(); err != nil {
			return nil, err
		}
		target, err := b.tokenValue(object.noun, ctx)
		if err != nil {
			return nil, err
		}
		sig := target.RuntimeType
		if len(sig.Outputs) != 1 {
			return nil, lerrors.TypeMismatch.Errorf("actor operand requires a verb with one result")
		}
		result := &instructionValue{Kind: operandConstruct, Type: sig.Outputs[0].Kind, RuntimeType: sig.Outputs[0], Owner: target, Token: object.noun}
		for _, child := range constructorOperands(object) {
			v, err := b.objectValue(child, ctx)
			if err != nil {
				return nil, err
			}
			result.Elements = append(result.Elements, v)
		}
		return result, checkFunctionValues("invocation", sig.Inputs, result.Elements)
	}
	if role, native := object.noun.nativeRole(); native && role == roleError && object.phrase != nil && runtimeReadPhrase(object) == nil {
		payload, err := b.phraseValue(object.phrase, ctx)
		if err != nil {
			return nil, err
		}
		return &instructionValue{Kind: operandError, Type: valueError, RuntimeType: runtimeTypeRef{Kind: valueError}, Payload: payload, Token: object.noun, Runtime: true}, nil
	}
	if _, ok, err := runtimeObjectKind(object); err != nil {
		return nil, err
	} else if ok {
		return b.constructedValue(object, ctx)
	}
	return b.nominalValue(object.noun, object.tokens, ctx)
}

func (b *instructionBuilder) phraseValue(phrase *phraseGram, ctx instructionContext) (*instructionValue, error) {
	if phrase == nil {
		return nil, lerrors.Internal.Errorf("instruction has no value phrase")
	}
	if phrase.obj != nil {
		return b.objectValue(phrase.obj, ctx)
	}
	if phrase.subject != nil {
		return b.nominalValue(phrase.subject.noun, phrase.subject.tokens, ctx)
	}
	return nil, lerrors.Internal.Errorf("instruction phrase %s has no operand", phrase.sType)
}

func orderedInstructionClauses(clauses []*clauseGram, tokens []*token) []*clauseGram {
	var ordered []*clauseGram
	seen := make(map[*clauseGram]bool)
	for _, clause := range clauses {
		if clause != nil && !seen[clause] {
			seen[clause] = true
			ordered = append(ordered, clause)
		}
	}
	positions := make(map[*token]int, len(tokens))
	// Count backwards so unpositioned clauses sort last and the first
	// appearance of a shared token controls its order.
	for i := len(tokens) - 1; i >= 0; i-- {
		positions[tokens[i]] = len(tokens) - i
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return positions[ordered[i].verb] > positions[ordered[j].verb]
	})
	return ordered
}

func (ctx instructionContext) newInstruction(kind instructionKind) *instruction {
	return &instruction{Kind: kind, Source: ctx.statement.source.Span, Statement: ctx.statement, Order: ctx.order, CallSite: ctx.callSite}
}

// newAssignment resolves the declaration target for either grammatical form.
func (b *instructionBuilder) assignment(site registrationSite, ctx instructionContext) (*instruction, error) {
	current := ctx.newInstruction(instructionAssign)
	current.SourceToken = site.subject.noun
	var err error
	current.Target, err = b.tokenValue(current.SourceToken, ctx)
	if err != nil {
		return nil, err
	}
	current.Target.Runtime = true
	if site.predicate != nil {
		current.Value, err = b.objectValue(site.predicate.obj, ctx)
	} else {
		current.Value, err = b.phraseValue(site.subject.phrase, ctx)
	}
	if err == nil && current.Value.RuntimeType.Kind == current.Target.Type {
		current.Target.Record.runtimeType = &current.Value.RuntimeType
		current.Target.RuntimeType = current.Value.RuntimeType
	}
	return current, err
}

func (b *instructionBuilder) clauses(clauses []*clauseGram, ctx instructionContext) ([]*instruction, error) {
	if len(clauses) == 0 {
		return nil, nil
	}
	var instructions []*instruction
	for _, clause := range orderedInstructionClauses(clauses, ctx.statement.tokens) {
		current, err := b.clause(clause, ctx)
		if err != nil {
			return nil, err
		}
		instructions = append(instructions, current...)
	}
	return instructions, nil
}

// Only a unary source action repeats its whole body for coordinated operands.
// Functions and Return consume the full sequence. An action without explicit
// parameters may inherit a constructor's operands (for example, Print).
func (b *instructionBuilder) unaryAction(clause *clauseGram, ctx instructionContext) bool {
	if len(clause.objects) < 2 || clause.verb == nil || clause.verb.binding == nil {
		return false
	}
	rec, err := b.reference(clause.verb)
	if err != nil || b.semantics.Returns[rec] {
		return false
	}
	if word := rec.bindingWord(); word == nil || len(word.Actions) == 0 {
		return false
	}
	if ctx.function != nil && clause.gram.constructorSignature != nil {
		arity, err := clause.gram.constructorSignature(clause.verb, nil, false)
		return err == nil && arity.Fixed && arity.Count == 1
	}
	return len(b.ordered[b.semantics.Declarations[rec]].Arguments) == 1
}

func (b *instructionBuilder) clause(clause *clauseGram, ctx instructionContext) ([]*instruction, error) {
	var current []*instruction
	if b.unaryAction(clause, ctx) {
		for _, obj := range clause.objects {
			single := *clause
			single.obj, single.objects = obj, nil
			call, err := b.operation(&single, ctx)
			if err != nil {
				return nil, err
			}
			current = append(current, call...)
		}
	} else {
		var err error
		current, err = b.operation(clause, ctx)
		if err != nil {
			return nil, err
		}
	}
	following, err := b.clauses(clause.clauses, ctx)
	return append(current, following...), err
}

func (b *instructionBuilder) operation(clause *clauseGram, ctx instructionContext) ([]*instruction, error) {
	site := registrationSite{subject: clause.subject, predicate: clause.predicate, clause: clause}
	if ctx.function != nil && (ctx.function.Native || b.staticOperation(clause)) {
		var current *instruction
		if clause.subject != nil && clause.subject.noun != nil && clause.subject.noun.isDeclare() {
			rec := b.semantics.Subjects[clause.subject.noun]
			if rec == nil {
				return nil, lerrors.UnresolvedReference.Errorf("source declaration has no canonical binding")
			}
			if rec.staticConstructor != nil {
				current = ctx.newInstruction(instructionAssign)
				current.Constructor = rec.staticConstructor
			}
		} else if !site.isAlias() && !site.isDescriptor() {
			current = ctx.newInstruction(instructionCall)
			current.Application, current.Synchronous = clause, true
			current.Function = ctx.function
			if clause.verb == nil || clause.verb.binding == nil {
				return nil, lerrors.UnresolvedReference.Errorf("source operation has no definition")
			}
			returns, err := b.sourceActionReturns(clause, sourceReturnContext{function: ctx.function}, make(map[*record]bool))
			if err != nil {
				return nil, err
			}
			if returns {
				current.Kind = instructionReturn
			}
		}
		if current == nil {
			return nil, nil
		}
		return []*instruction{current}, nil
	}
	if event, err := b.declarationInstruction(site, ctx); err != nil || event != nil {
		return []*instruction{event}, err
	}
	if site.isAlias() {
		return b.functionAlias(site, ctx)
	}
	if site.isDescriptor() {
		return nil, nil
	}
	if clause.subject != nil && clause.subject.noun != nil && clause.subject.noun.isDeclare() {
		rec := b.semantics.Subjects[clause.subject.noun]
		if rec == nil || b.semantics.Aliases[rec] != nil || (rec.Value.Runtime == nil && len(ctx.statement.sGram.predicate.conditionals) == 0) {
			return nil, nil
		}
		current, err := b.assignment(site, ctx)
		return []*instruction{current}, err
	}
	if clause.verb == nil {
		return nil, lerrors.Internal.Errorf("instruction clause %s has no verb", clause.sType)
	}
	if clause.verb.binding != nil {
		_, isReturn, err := sourceReturnBinding(b.semantics, clause.verb, sourceReturnContext{function: ctx.function})
		if err != nil {
			return nil, err
		}
		if isReturn {
			return b.functionOperation(clause, ctx, instructionReturn)
		}
	}
	if clause.verb.binding != nil && clause.verb.binding.Record.isFunction() {
		if strings.HasSuffix(clause.gType, ".passive") {
			return nil, lerrors.Unsupported.Errorf("passive Function invocation is unsupported by the current operand grammar")
		}
		return b.functionOperation(clause, ctx, instructionInvoke)
	}
	lex := clause.verb.lexeme()
	if lex == nil {
		return nil, lerrors.Internal.Errorf("instruction verb %q has no lexical value", clause.verb.rawBytes)
	}
	for _, declaration := range b.ordered[ctx.statement].declarationsBefore(clause.verb) {
		rec, err := b.reference(declaration.Token)
		if err != nil {
			return nil, err
		}
		if rec != nil && rec.Value.Applicative != nil && rec.Value.Applicative.App != nil {
			ctx.owner = &instructionValue{Kind: operandSymbol, Type: valueApp, ID: rec.ID, Record: rec, Token: declaration.Token}
		}
	}
	role, _ := clause.verb.nativeRole()
	kind, native := role.InstructionKind()
	if !native {
		if clause.verb.binding != nil {
			return b.customCall(clause, ctx)
		}
		return nil, lerrors.Unsupported.Errorf("unsupported outer instruction action %s", lex.Type)
	}
	current := ctx.newInstruction(kind)
	current.SourceToken = clause.verb
	var err error
	switch kind {
	case instructionUpdate:
		if clause.passiveKind() == instructionUpdate {
			return nil, lerrors.Unsupported.Errorf("passive Put requires a grammatical subject")
		}
		current, err = b.update(clause, nil, ctx)
	case instructionAssign:
		return nil, lerrors.InvalidInput.Errorf("runtime assignment requires a named subject")
	case instructionBuild, instructionRun, instructionAwait, instructionStop, instructionShow:
		// Native coordinated unary clauses perform one operation per operand
		// in source order. Source actions instead expand their entire body for
		// each operand in customCall.
		var operations []*instruction
		for _, object := range clause.orderedObjects() {
			operation := ctx.newInstruction(kind)
			operation.SourceToken = clause.verb
			value, err := b.objectValue(object, ctx)
			if err != nil {
				return nil, err
			}
			if kind == instructionShow {
				operation.Value = value
			} else {
				operation.Target = value
				if value.Type != valueApp {
					return nil, lerrors.TypeMismatch.Errorf("%s requires an App operand, got %s", lex.Root, value.Type)
				}
			}
			// Source execution waits for each operation's acknowledgment. Run's
			// child lifetime continues independently after that acknowledgment.
			operation.Synchronous = true
			operations = append(operations, operation)
		}
		if len(operations) == 0 {
			return nil, lerrors.InvalidInput.Errorf("%s requires an operand", lex.Root)
		}
		return operations, nil
	case instructionExit:
		if clause.obj != nil {
			current.Value, err = b.objectValue(clause.obj, ctx)
		} else if clause.phrase != nil {
			current.Value, err = b.phraseValue(clause.phrase, ctx)
		}
	}
	return []*instruction{current}, err
}

// update normalizes both imperative operands and a passive grammatical subject
// into the existing typed update instruction. Grammar and runtime interfaces
// remain identical; passive Put admits only the configured collection cases.
func (b *instructionBuilder) update(clause *clauseGram, subject *subjectGram, ctx instructionContext) (*instruction, error) {
	if clause.phrase == nil || clause.phrase.subject == nil {
		return nil, lerrors.InvalidInput.Errorf("update requires a destination")
	}
	current := ctx.newInstruction(instructionUpdate)
	current.SourceToken = clause.verb
	var err error
	current.Target, err = b.nominalValue(clause.phrase.subject.noun, clause.phrase.subject.tokens, ctx)
	if err != nil {
		return nil, err
	}
	if subject != nil {
		if current.Target.Type != valueList && current.Target.Type != valueMap {
			return nil, lerrors.Unsupported.Errorf("passive Put requires a List or Map destination, got %s", current.Target.Type)
		}
		current.Value, err = b.nominalValue(subject.noun, subject.tokens, ctx)
	} else {
		current.Value, err = b.objectValue(clause.obj, ctx)
	}
	if err == nil && clause.phrase.phrase != nil {
		current.Key, err = b.phraseValue(clause.phrase.phrase, ctx)
	}
	return current, err
}

// Passive operations consume the grammatical subject. Subsequent imperative
// clauses keep their own operands and retain their order.
func (clause *clauseGram) passiveKind() instructionKind {
	if clause != nil && clause.verb != nil && strings.HasSuffix(clause.gType, ".passive") {
		role, _ := clause.verb.nativeRole()
		switch kind, _ := role.InstructionKind(); kind {
		case instructionUpdate, instructionBuild, instructionRun, instructionAwait, instructionStop:
			return kind
		}
	}
	return instructionInvalid
}

func (b *instructionBuilder) passive(subject *subjectGram, clauses []*clauseGram, ctx instructionContext) ([]*instruction, error) {
	var instructions []*instruction
	for _, clause := range clauses {
		kind := clause.passiveKind()
		var current *instruction
		switch kind {
		case instructionInvalid:
			following, err := b.clause(clause, ctx)
			if err != nil {
				return nil, err
			}
			instructions = append(instructions, following...)
			continue
		case instructionUpdate:
			var err error
			current, err = b.update(clause, subject, ctx)
			if err != nil {
				return nil, err
			}
		default:
			target, err := b.nominalValue(subject.noun, subject.tokens, ctx)
			if err != nil {
				return nil, err
			}
			if target.Type != valueApp {
				return nil, lerrors.TypeMismatch.Errorf("%s requires an App operand, got %s", clause.verb.lexeme().Root, target.Type)
			}
			current = ctx.newInstruction(kind)
			current.SourceToken, current.Target, current.Synchronous = clause.verb, target, true
		}
		instructions = append(instructions, current)
		following, err := b.clauses(clause.clauses, ctx)
		if err != nil {
			return nil, err
		}
		instructions = append(instructions, following...)
	}
	return instructions, nil
}

// Process-backed operations have no outer orchestration effects. Keep their
// original operands intact for typed composition inside the Function.
func (b *instructionBuilder) staticOperation(clause *clauseGram) bool {
	if clause.verb == nil || clause.verb.binding == nil || clause.subject != nil {
		return false
	}
	rec, err := canonicalRecord(clause.verb.binding.Record, b.semantics.Aliases)
	if err != nil || rec == nil || rec.isFunction() || b.semantics.Returns[rec] {
		return false
	}
	shape, err := b.semantics.selectedDefinition(rec)
	if err != nil || shape.site == nil {
		return false
	}
	if shape.template != nil {
		return true
	}
	if b.activeCalls[rec] {
		return false
	}
	b.activeCalls[rec] = true
	defer delete(b.activeCalls, rec)
	for _, action := range shape.site.actionClauses() {
		if action.verb != nil && action.verb.binding != nil && (action.verb.binding.Record.isFunction() || b.staticOperation(action)) {
			return true
		}
	}
	return false
}

func (b *instructionBuilder) customCall(clause *clauseGram, ctx instructionContext) ([]*instruction, error) {
	callee, err := canonicalRecord(clause.verb.binding.Record, b.semantics.Aliases)
	if err != nil {
		return nil, err
	}
	definition := b.semantics.Declarations[callee]
	if definition == nil || definition.sGram == nil {
		return nil, lerrors.Internal.Errorf("action %s has no resolved source declaration", callee.ID)
	}
	if b.activeCalls[callee] {
		return nil, lerrors.Cycle.Errorf("recursive source action %s", callee.ID)
	}
	body, err := b.semantics.definitionActions(callee)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, lerrors.InvalidInput.Errorf("action %s has no directive clauses", callee.ID)
	}
	objects := clause.orderedObjects()
	parameters := b.ordered[definition].Arguments
	b.activeCalls[callee] = true
	defer delete(b.activeCalls, callee)
	if len(objects) != len(parameters) {
		return nil, lerrors.InvalidInput.Errorf("action %s expects %d arguments, got %d", callee.ID, len(parameters), len(objects))
	}
	arguments := make(map[*token]*instructionValue)
	var argumentValues []*instructionValue
	for index, object := range objects {
		actual, err := b.objectValue(object, ctx)
		if err != nil {
			return nil, err
		}
		wanted, err := nominalType(parameters[index].Token)
		if err != nil {
			return nil, err
		}
		if actual.Type != valueInvalid && !strings.EqualFold(actual.Type.String(), wanted) {
			return nil, lerrors.TypeMismatch.Errorf("action %s argument %d requires %s, got %s", callee.ID, index+1, wanted, actual.Type)
		}
		bound := *actual
		bound.Argument = actual
		arguments[parameters[index].Token] = &bound
		argumentValues = append(argumentValues, &bound)
	}
	call := ctx.newInstruction(instructionCall)
	call.SourceToken = clause.verb
	call.Definition, call.Synchronous = definition, true
	call.Callable = clause.verb.binding.Record
	call.Arguments = argumentValues
	call.Target = &instructionValue{Kind: operandSymbol, Type: valueLexeme, ID: callee.ID, Record: callee, Token: clause.verb}
	expanded := ctx
	expanded.statement, expanded.arguments, expanded.callSite = definition, arguments, ctx.invocationSite()
	call.Actions, err = b.clauses(body, expanded)
	if err != nil {
		return nil, err
	}
	return []*instruction{call}, nil
}

func (b *instructionBuilder) condition(condition *conditionGram, ctx instructionContext) (*instructionCondition, error) {
	if condition == nil || len(condition.values) == 0 {
		return nil, lerrors.Internal.Errorf("conditional has no value grammar")
	}
	result := &instructionCondition{Operator: condition.cType}
	left := condition.values[0]
	var err error
	result.Left, err = b.nominalValue(left.noun, left.tokens, ctx)
	if err != nil {
		return nil, err
	}
	if len(condition.values) > 1 {
		right := condition.values[1]
		rightContext := ctx
		if condition.cType == "has" {
			rightContext.owner = result.Left
		}
		result.Right, err = b.nominalValue(right.noun, right.tokens, rightContext)
		if err != nil {
			return nil, err
		}
	}
	if len(condition.values) > 2 {
		return nil, lerrors.Unsupported.Errorf("condition %s has unsupported operand count", condition.cType)
	}
	result.Negated = condition.article.hasRole("article", "none") || (condition.adverb != nil && strings.Contains(condition.adverb.tType, ".nullification"))
	return result, nil
}

func (b *instructionBuilder) conditional(conditional *conditionalGram, ctx instructionContext) (*instruction, error) {
	current := ctx.newInstruction(instructionIf)
	if len(conditional.tokens) > 0 {
		current.SourceToken = conditional.tokens[0]
	}
	if len(conditional.conditions) == 0 {
		return nil, lerrors.Internal.Errorf("conditional has no parsed condition")
	}
	if len(conditional.conditions) > 1 {
		return nil, lerrors.Unsupported.Errorf("multiple condition joins need an explicit instruction operator")
	}
	var err error
	current.Condition, err = b.condition(conditional.conditions[0], ctx)
	if err != nil {
		return nil, err
	}
	branchContext := ctx
	if current.Condition.Operator == "has" {
		branchContext.owner = current.Condition.Left
	}
	current.Then, err = b.clauses(conditional.clauses, branchContext)
	return current, err
}

func (b *instructionBuilder) statement(statement *lStatement, ctx instructionContext) ([]*instruction, bool, error) {
	predicate := statement.sGram.predicate
	if len(predicate.conditionals) > 0 {
		var branch *instruction
		for _, conditional := range predicate.conditionals {
			term, err := decodeGrammarTerm(conditional.gType)
			if err != nil {
				return nil, false, err
			}
			switch term.Name {
			case "conditional.other":
				instructions, err := b.clauses(conditional.clauses, ctx)
				return instructions, true, err
			case "conditional.if":
				if branch != nil {
					return nil, false, lerrors.Syntax.Errorf("unexpected second primary conditional")
				}
				var err error
				branch, err = b.conditional(conditional, ctx)
				if err != nil {
					return nil, false, err
				}
			case "conditional.else":
				if branch == nil || branch.ElseStatement != nil {
					return nil, false, lerrors.Syntax.Errorf("else has no unmatched conditional")
				}
				var err error
				branch.Else, err = b.clauses(conditional.clauses, ctx)
				if err != nil {
					return nil, false, err
				}
				branch.ElseStatement = statement
			default:
				return nil, false, lerrors.Unsupported.Errorf("unsupported instruction conditional %s", conditional.gType)
			}
		}
		return []*instruction{branch}, false, nil
	}
	if subject := statement.sGram.subject; subject != nil && subject.noun != nil && subject.noun.isDeclare() {
		declaration := &clauseGram{subject: subject, predicate: predicate, clauses: predicate.clauses}
		instructions, err := b.clause(declaration, ctx)
		if err != nil {
			return nil, false, err
		}
		following, err := b.clauses(statement.sGram.clauses, ctx)
		return append(instructions, following...), false, err
	}
	if strings.HasPrefix(statement.sType, "verbs.declarative.") || strings.HasPrefix(statement.sType, "verbs.definitive.") || strings.HasPrefix(statement.sType, "verbs.descriptive.") || strings.HasPrefix(statement.sType, "verbs.associative.") {
		instructions, err := b.clauses(predicate.clauses, ctx)
		return instructions, false, err
	}
	// The integrating pass owns declarations and application-body effects.
	// Other subjective effects must not silently disappear from outer IR.
	if subject := statement.sGram.subject; subject != nil && subject.noun != nil {
		if subject.article.hasRole("article", "none") {
			return nil, false, lerrors.Unsupported.Errorf("No cannot select an action subject")
		}
		if len(predicate.clauses) > 0 && predicate.clauses[0].passiveKind() != instructionInvalid {
			instructions, err := b.passive(subject, predicate.clauses, ctx)
			if err != nil {
				return nil, false, err
			}
			following, err := b.clauses(statement.sGram.clauses, ctx)
			return append(instructions, following...), false, err
		}
		owner, kind, err := b.statementOwner(subject.noun, ctx.owner)
		if err != nil {
			return nil, false, err
		}
		switch kind {
		case valueApp:
			if declared := b.semantics.Declarations[owner]; ctx.function != nil && (declared == nil || b.scopes.environment(declared.source).enclosingFunction(nil) != ctx.function) {
				return nil, false, lerrors.Unsupported.Errorf("a Function cannot add statements to an outer App")
			}
			app := owner.Value.Applicative.App
			b.semantics.AppBodies[app] = append(b.semantics.AppBodies[app], statement)
			return nil, false, nil
		case valueService:
			return nil, false, lerrors.Unsupported.Errorf("standalone Service %s body is unsupported; compose its behavior within an App", owner.ID)
		}
		if len(predicate.clauses) == 0 || predicate.clauses[0].verb == nil || predicate.clauses[0].verb.binding == nil || !predicate.clauses[0].verb.binding.Record.isFunction() {
			return nil, false, lerrors.Unsupported.Errorf("unsupported subjective instruction for %s", kind)
		}
	}
	instructions, err := b.clauses(predicate.clauses, ctx)
	return instructions, false, err
}

// Resolve the body owner once. Bound names and pronouns use their canonical
// records. Only unbound type references use the incoming paragraph subject.
func (r semanticResolver) statementOwner(noun *token, incoming *instructionValue) (*record, valueType, error) {
	if noun.binding != nil || noun.isPronoun() {
		owner, err := r.reference(noun)
		if err != nil {
			return nil, valueInvalid, err
		}
		kind, err := instructionType(owner)
		return owner, kind, err
	}
	name, err := nominalType(noun)
	if err != nil {
		return nil, valueInvalid, err
	}
	if incoming != nil && (name == "app" && incoming.Type == valueApp || name == "service" && incoming.Type == valueService) {
		return incoming.Record, incoming.Type, nil
	}
	if name == "service" {
		return nil, valueInvalid, lerrors.UnresolvedReference.Errorf("definite Service reference has no Service subject in its paragraph")
	}
	if name == "app" {
		return nil, valueInvalid, lerrors.UnresolvedReference.Errorf("definite App reference has no application subject in its paragraph")
	}
	return nil, valueInvalid, nil
}

// buildInstructions consumes successful grammar and source scope, preserving the
// scope plan's original ordering even when the caller's retry queue is reordered.
func buildInstructions(statements []*lStatement, scopes *scopePlan, semantics *semanticProgram) ([]*instruction, error) {
	if scopes == nil {
		return nil, lerrors.Internal.Errorf("instruction lowering requires source scope")
	}
	b := &instructionBuilder{semanticResolver: semanticResolver{scopes: scopes, semantics: semantics}, ordered: make(map[*lStatement]scopedStatement), activeCalls: make(map[*record]bool)}
	selected := make(map[*lStatement]bool)
	for _, statement := range statements {
		if statement == nil || selected[statement] {
			return nil, lerrors.Internal.Errorf("instruction source contains a nil or repeated statement")
		}
		selected[statement] = true
	}
	for _, ordered := range scopes.Ordered {
		if !selected[ordered.Statement] {
			return nil, lerrors.Internal.Errorf("instruction source does not contain every scoped statement")
		}
		b.ordered[ordered.Statement] = ordered
	}
	if len(b.ordered) != len(selected) {
		return nil, lerrors.Internal.Errorf("instruction source contains a statement without scope")
	}
	semantics.AppBodies = make(map[*App][]*lStatement)
	if err := b.prepareCaptures(); err != nil {
		return nil, err
	}
	for _, ordered := range scopes.Ordered {
		if function := ordered.Scope.function; function != nil {
			function.Body = nil
		}
	}
	var result []*instruction
	var previous *instruction
	var previousStatement *lStatement
	for _, ordered := range scopes.Ordered {
		statement := ordered.Statement
		if statement.source == nil || statement.sGram == nil || statement.sGram.predicate == nil {
			return nil, ordered.Source.wrapError(lerrors.Internal.Errorf("instruction lowering requires successful statement grammar"))
		}
		// Headers execute in the enclosing activation; child scopes inherit their Function.
		function := ordered.Scope.enclosingFunction(statement)
		ctx := instructionContext{statement: statement, order: ordered.Order, function: function}
		header := ordered.Scope.function != nil && statement == ordered.Scope.function.Header
		if ordered.IncomingSubjectToken != nil {
			var err error
			ctx.owner, err = b.symbolValue(ordered.IncomingSubjectToken)
			if err != nil {
				return nil, ordered.Source.wrapError(err)
			}
		}
		instructions, otherwise, err := b.statement(statement, ctx)
		if err != nil {
			return nil, ordered.Source.wrapError(err)
		}
		if unit := statement.source.Unit; ctx.function == nil && unit != nil && unit.Kind != SourceProgram {
			forbidden := (len(instructions) > 0 && !(header && len(instructions) == 1 && instructions[0].Kind == instructionFunction)) || otherwise
			for _, rec := range statement.records {
				kind, err := instructionType(rec)
				if err != nil {
					return nil, err
				}
				forbidden = forbidden || kind == valueApp
			}
			if forbidden {
				return nil, ordered.Source.wrapError(lerrors.Unsupported.Errorf("%s %s cannot execute initialization effects or create App instances", unit.Kind, unit.Origin.Name))
			}
			continue
		}
		if otherwise {
			if previous == nil || previous.Kind != instructionIf || previousStatement == nil || previousStatement.source.Span.Path != statement.source.Span.Path || previousStatement.source.Span.Paragraph != statement.source.Span.Paragraph || previous.ElseStatement != nil {
				return nil, ordered.Source.wrapError(lerrors.Syntax.Errorf("otherwise has no preceding unmatched conditional in this source paragraph"))
			}
			previous.Else, previous.ElseStatement = instructions, statement
			previous, previousStatement = nil, nil
			continue
		}
		if function != nil {
			function.Body = append(function.Body, instructions...)
		} else {
			result = append(result, instructions...)
		}
		previous, previousStatement = nil, statement
		if header {
			previousStatement = nil
		} else if len(instructions) > 0 {
			previous = instructions[len(instructions)-1]
		}
	}
	result, err := b.activateCaptures(result)
	if err != nil {
		return nil, err
	}
	for _, function := range semantics.Functions {
		function.Captures, function.CaptureCalls = b.functionCaptures(function)
	}
	return b.scopeInstructions(result)
}

func (ctx instructionContext) invocationSite() *lStatement {
	if ctx.callSite != nil {
		return ctx.callSite
	}
	return ctx.statement
}

func (s *semanticProgram) instructionRecord(value *instructionValue) (*record, valueType, error) {
	if value == nil || value.Kind != operandSymbol || value.Record == nil {
		return nil, valueInvalid, lerrors.Internal.Errorf("expected a resolved symbol")
	}
	rec, err := canonicalRecord(value.Record, s.Aliases)
	if value.Record.runtimeFunctionAlias {
		rec = value.Record
	}
	if err != nil {
		return nil, valueInvalid, err
	}
	if rec == nil || rec.Value == nil {
		return nil, valueInvalid, lerrors.Internal.Errorf("symbol has no semantic value")
	}
	kind, err := instructionType(rec)
	if err != nil {
		return nil, valueInvalid, err
	}
	if value.Type != valueInvalid && value.Type != kind {
		return nil, valueInvalid, lerrors.Internal.Errorf("symbol %s has inconsistent value type %s", rec.ID, value.Type)
	}
	return rec, kind, nil
}

func (current *instruction) children() []*[]*instruction {
	var nested []*[]*instruction
	if current.Kind == instructionFunction && current.Function != nil {
		nested = append(nested, &current.Function.Body)
	}
	if current.Block != nil {
		nested = append(nested, &current.Block.Body)
	}
	return append(nested, &current.Actions, &current.Then, &current.Else)
}

func (s *semanticProgram) walkInstructions(visit func(*instruction) error) error {
	var walk func([]*instruction) error
	walk = func(body []*instruction) error {
		for _, current := range body {
			if current == nil {
				return lerrors.Internal.Errorf("orchestrator contains a nil instruction")
			}
			if err := visit(current); err != nil {
				return current.wrapError(err)
			}
			for _, nested := range current.children() {
				if err := walk(*nested); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(s.Instructions); err != nil {
		return err
	}
	for _, continuation := range s.Continuations {
		if continuation == nil {
			return lerrors.Internal.Errorf("application continuation has no block")
		}
		if err := walk(continuation.Body); err != nil {
			return err
		}
	}
	return nil
}

// Runtime assignments include values produced by calls and their parameters.
func (s *semanticProgram) runtimeRecords() (map[*record]bool, error) {
	dynamic := make(map[*record]bool)
	err := s.walkInstructions(func(current *instruction) error {
		for _, value := range current.Results {
			rec, _, err := s.instructionRecord(value)
			if err != nil {
				return err
			}
			dynamic[rec] = true
		}
		if current.Kind == instructionFunction {
			for _, parameter := range current.Function.Inputs {
				rec, err := canonicalRecord(parameter.Record, s.Aliases)
				if err != nil {
					return err
				}
				dynamic[rec] = true
			}
		}
		if current.Kind == instructionAssign || current.Kind == instructionFunction {
			rec, _, err := s.instructionRecord(current.Target)
			if err != nil {
				return err
			}
			dynamic[rec] = true
		}
		return nil
	})
	return dynamic, err
}
