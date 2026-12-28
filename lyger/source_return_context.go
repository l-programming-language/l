package Lyger

import (
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

type sourceReturnContext struct {
	inProcess      bool
	function       *sourceFunction
	implementation *record
}

// Source actions retain their lexical Return contract when authored inside a
// Function. Root-authored actions receive the caller's selected Return; its
// implementation preserves authored delegates. Context never changes tokens.
func (c *Compilation) withDefinitionReturn(context sourceReturnContext) func() {
	previous := c.definitionReturn
	c.definitionReturn = context
	return func() { c.definitionReturn = previous }
}

func (tok *token) checkCallRole() error {
	if tok != nil && tok.binding != nil && tok.binding.Form == "passive" {
		return lerrors.Unsupported.Errorf("passive Function invocation is unsupported by the current operand grammar")
	}
	return nil
}

// Exit identity belongs to the declaring type, even when no Function of that
// type has been constructed. Callers resolve aliases before testing the target.
func (r *record) isExit() bool {
	owner := r.declarationOwner.bindingWord()
	return owner != nil && owner.exit != "" && r.function == nil && r.hasInvocationFamily() && strings.EqualFold(owner.exit, r.bindingWord().Root)
}

func (c *Compilation) functionExit(owner *record) (*record, *record, error) {
	exit := owner.bindingWord().exit
	binding, _, err := c.resolver().lookupMember(owner, []byte(exit))
	if err != nil {
		return nil, nil, err
	}
	if binding == nil || binding.Form != "root" || !binding.Record.isExit() {
		return nil, nil, lerrors.UnresolvedReference.Errorf("Function constructor has no %s definition", exit)
	}
	target, err := c.visibleDefinition(binding.Record)
	if err == nil && !target.isExit() {
		err = lerrors.TypeMismatch.Errorf("exit alias must select a callable type's exit")
	}
	return binding.Record, target, err
}

func sourceReturnBinding(semantics *semanticProgram, tok *token, context sourceReturnContext) (*record, bool, error) {
	if tok == nil || tok.binding == nil {
		return nil, false, lerrors.UnresolvedReference.Errorf("source operation has no definition")
	}
	if err := tok.checkCallRole(); err != nil {
		return nil, false, err
	}
	bound, err := canonicalRecord(tok.binding.Record, semantics.Aliases)
	if err != nil {
		return nil, false, err
	}
	if !bound.isExit() {
		return bound, false, nil
	}
	fn := context.function
	if owner := tok.scope.enclosingFunction(nil); owner != nil {
		if owner.returnTarget != bound || fn != nil && (fn.returnTarget != bound || fn.Definition != owner.Definition) {
			return nil, false, lerrors.TypeMismatch.Errorf("Return belongs to a different Function constructor contract")
		}
	} else if fn != nil && context.implementation == nil {
		return fn.returnTarget, true, nil
	}
	return bound, true, nil
}

// Follow the selected source body, never a real Function body or an opaque
// constructor's supplied directive. Only transparent W sequences execute those
// operands unconditionally; source actors share the action's canonical record.
func (b *instructionBuilder) sourceActionReturns(action *clauseGram, context sourceReturnContext, active map[*record]bool) (bool, error) {
	if action.subject != nil && action.subject.noun.isDeclare() {
		site := registrationSite{subject: action.subject, predicate: action.predicate, clause: action}
		return b.sourceObjectReturns(site.valueObject(), context, active)
	}
	return b.sourceDefinitionReturns(action.verb, action.orderedObjects(), nil, context, active)
}

func (b *instructionBuilder) sourceDefinitionReturns(tok *token, objects []*objectGram, body []*clauseGram, context sourceReturnContext, active map[*record]bool) (bool, error) {
	selected, exit, err := sourceReturnBinding(b.semantics, tok, context)
	if err != nil || exit || selected.function != nil || active[selected] {
		return exit, err
	}
	shape, err := b.semantics.selectedDefinition(selected)
	if err != nil || shape.site == nil {
		return false, err
	}
	if shape.template != nil {
		if !isProcessDefinitionTemplate(shape.template) {
			return false, nil
		}
		for _, object := range objects {
			returns, err := b.sourceObjectReturns(object, context, active)
			if err != nil || returns {
				return returns, err
			}
		}
	} else {
		active[selected] = true
		defer delete(active, selected)
		body = shape.site.actionClauses()
		if len(body) == 0 {
			return b.sourceObjectReturns(shape.object, context, active)
		}
	}
	for _, child := range body {
		returns, err := b.sourceActionReturns(child, context, active)
		if err != nil || returns {
			return returns, err
		}
	}
	return false, nil
}

func (b *instructionBuilder) sourceObjectReturns(object *objectGram, context sourceReturnContext, active map[*record]bool) (bool, error) {
	if object == nil || object.noun == nil || object.noun.binding == nil {
		return false, nil
	}
	for _, modifier := range valueModifiers(object.adjectives) {
		if !modifier.hasRole("adjective", "initialization") && !modifier.isPossessive() {
			return false, nil
		}
	}
	var body []*clauseGram
	if phrase := object.directivePhrase(); phrase != nil {
		body = phrase.clauses
	}
	return b.sourceDefinitionReturns(object.noun, constructorOperands(object), body, context, active)
}
