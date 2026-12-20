package Lyger

import (
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

type sourceReturnContext struct {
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

func sourceReturnBinding(semantics *semanticProgram, tok *token, context sourceReturnContext) (*record, bool, error) {
	if tok == nil || tok.binding == nil {
		return nil, false, lerrors.UnresolvedReference.Errorf("source operation has no definition")
	}
	bound, err := canonicalRecord(tok.binding.Record, semantics.Aliases)
	if err != nil {
		return nil, false, err
	}
	if !semantics.Returns[bound] {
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
	selected, _, err := sourceReturnBinding(b.semantics, action.verb, context)
	if err != nil {
		return false, err
	}
	return b.sourceDefinitionReturns(selected, action.orderedObjects(), nil, context, active)
}

func (b *instructionBuilder) sourceDefinitionReturns(selected *record, objects []*objectGram, body []*clauseGram, context sourceReturnContext, active map[*record]bool) (bool, error) {
	if selected.function != nil || active[selected] {
		return false, nil
	}
	if b.semantics.Returns[selected] {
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
	selected, err := canonicalRecord(object.noun.binding.Record, b.semantics.Aliases)
	if err != nil {
		return false, err
	}
	var body []*clauseGram
	if phrase := object.directivePhrase(); phrase != nil {
		body = phrase.clauses
	}
	return b.sourceDefinitionReturns(selected, constructorOperands(object), body, context, active)
}

// Follow transparent sequences and the complete set of bodies in a keyed
// native selection. Merely supplying a returning Process never proves exit.
func (t *DefinitionTemplate) returns(bindings map[string]DefinitionArgument, sequence []DefinitionInstance) bool {
	if sequence != nil {
		return slices.ContainsFunc(sequence, func(step DefinitionInstance) bool { return step.returns })
	}
	parts := t.parts
	if len(parts) < 3 {
		return false
	}
	childReturns := func(slot *DefinitionSlot) bool {
		if slot == nil {
			return false
		}
		d := bindings[slot.Name].Definition
		return d != nil && d.returns
	}
	if slot := t.identitySlot(); slot != nil {
		return childReturns(slot)
	}
	head := strings.TrimSpace(parts[0].text)
	if strings.HasPrefix(head, "E{|") && strings.HasSuffix(parts[len(parts)-3].text, "|}*(") && parts[len(parts)-1].text == ")" {
		return childReturns(parts[len(parts)-2].slot)
	}
	if !strings.HasPrefix(head, "BOG^GI{|") || !strings.Contains(head, "Key:") {
		return false
	}
	for i, part := range parts {
		if strings.HasSuffix(part.text, "|}^(") {
			for i++; i+1 < len(parts); i += 2 {
				if !childReturns(parts[i].slot) || parts[i+1].text != "*" && parts[i+1].text != ")" {
					return false
				}
			}
			return i == len(parts) && parts[i-1].text == ")"
		}
	}
	return false
}
