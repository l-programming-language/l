package Lyger

import "github.com/l-programming-language/l/lerrors"

type sourceReturnContext struct {
	inProcess bool
	function  *sourceFunction
}

// Keep the enclosing signature across action expansion and Process bodies.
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

func (r *record) transfersResults() bool {
	word := r.bindingWord()
	return word != nil && word.transfer
}

func (s *semanticProgram) sourceOperation(tok *token) (*record, error) {
	if tok == nil || tok.binding == nil {
		return nil, lerrors.UnresolvedReference.Errorf("source operation has no definition")
	}
	if err := tok.checkCallRole(); err != nil {
		return nil, err
	}
	return canonicalRecord(tok.binding.Record, s.Aliases)
}

func (context sourceReturnContext) checkTransfer(tok *token, transfers bool) error {
	if !transfers || tok == nil || tok.binding == nil || tok.binding.qualified || context.function == nil {
		return nil
	}
	if owner := tok.scope.enclosingFunction(nil); owner != nil && context.function.Definition != owner.Definition {
		return lerrors.TypeMismatch.Errorf("Return belongs to a different Function constructor contract")
	}
	return nil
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

func (b *instructionBuilder) sourceDefinitionReturns(tok *token, objects []*objectGram, body []*clauseGram, context sourceReturnContext, active map[*record]bool) (returns bool, err error) {
	selected, err := b.semantics.sourceOperation(tok)
	if err != nil || selected.function != nil || active[selected] {
		return false, err
	}
	defer func() {
		if err == nil {
			err = context.checkTransfer(tok, returns)
		}
	}()
	if selected.transfersResults() {
		return true, nil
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
