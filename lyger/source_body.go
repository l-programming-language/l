package Lyger

import (
	"github.com/l-programming-language/l/lerrors"
)

func (c *Compilation) directiveComposition(object *objectGram, inherited []DefinitionArgument, active, dynamic map[*record]bool) (DefinitionInstance, bool, error) {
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
	var steps []DefinitionInstance
	forwarded := false
	var compose func([]*clauseGram) error
	compose = func(clauses []*clauseGram) error {
		for _, clause := range clauses {
			var instance DefinitionInstance
			var err error
			var used bool
			if clause.subject != nil && clause.subject.noun.isDeclare() {
				rec := c.Semantics.Subjects[clause.subject.noun]
				if rec == nil || rec.staticConstructor == nil {
					return lerrors.UnresolvedReference.Errorf("Process declaration has no constructed binding")
				}
				instance, used, err = c.instantiateStaticConstruction(rec.staticConstructor, inherited, active, dynamic)
			} else {
				instance, used, err = c.instantiateStaticAction(clause, inherited, active, dynamic)
			}
			if err != nil {
				return err
			}
			forwarded = forwarded || used
			steps, err = appendStatement(steps, instance)
			if err != nil {
				return err
			}
			if err := compose(clause.clauses); err != nil {
				return err
			}
		}
		return nil
	}
	err := compose(object.directivePhrase().clauses)
	return composeDefinitionSequence(steps), forwarded, err
}
