package Lyger

import "github.com/l-programming-language/l/lerrors"

func (c *Compilation) directiveComposition(object *objectGram, inherited []DefinitionArgument, active, dynamic map[*record]bool) (DefinitionInstance, bool, error) {
	context := c.definitionReturn
	context.inProcess = true
	defer c.withDefinitionReturn(context)()
	if object.noun.inNativeFunction() {
		owner := c.operandStatement(object.noun)
		if owner == nil {
			return DefinitionInstance{}, false, lerrors.Internal.Errorf("directive has no source statement")
		}
		ctx := instructionContext{statement: owner.Statement, order: owner.Order, function: object.noun.scope.enclosingFunction(nil)}
		builder := instructionBuilder{semanticResolver: c.resolver()}
		instructions, err := builder.clauses(object.directivePhrase().clauses, ctx)
		if err != nil {
			return DefinitionInstance{}, false, err
		}
		body, err := c.composeInstructions(instructions, active, dynamic)
		return body, false, err
	}
	return c.composeActions(object.directivePhrase().clauses, true, func(clause *clauseGram) (DefinitionInstance, bool, error) {
		if clause.subject != nil && clause.subject.noun.isDeclare() {
			rec := c.Semantics.Subjects[clause.subject.noun]
			if rec == nil || rec.staticConstructor == nil {
				return DefinitionInstance{}, false, lerrors.UnresolvedReference.Errorf("Process declaration has no constructed binding")
			}
			return c.instantiateStaticConstruction(rec.staticConstructor, inherited, active, dynamic)
		}
		return c.instantiateStaticAction(clause, inherited, active, dynamic)
	})
}

// A single source action can forward an expression. Process bodies and
// sequences require each action to consume its results as a statement.
func (c *Compilation) composeActions(clauses []*clauseGram, process bool, instantiate func(*clauseGram) (DefinitionInstance, bool, error)) (DefinitionInstance, bool, error) {
	body := c.resolver().actionSteps(clauses, nil)
	if !process && len(body) == 1 {
		return instantiate(body[0])
	}
	var steps []DefinitionInstance
	forwarded := false
	for _, clause := range body {
		instance, used, err := instantiate(clause)
		if err != nil {
			return DefinitionInstance{}, false, err
		}
		forwarded = forwarded || used
		steps, err = appendStatement(steps, instance)
		if err != nil {
			return DefinitionInstance{}, false, err
		}
	}
	return composeDefinitionSequence(steps), forwarded, nil
}
