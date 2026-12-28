package Lyger

import (
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// composeNativeAML fills compiler-owned grammatical structure with checked
// operands. These templates contain only frozen AML forms, never native bodies.
func composeNativeAML(expression string, span SourceSpan, arguments map[string]DefinitionArgument) (DefinitionInstance, error) {
	template, err := ParseDefinitionTemplate([]byte(expression), span)
	if err != nil {
		return DefinitionInstance{}, err
	}
	return template.Instantiate(arguments)
}

// Preserve the type of an existing reference or a single Function output.
func (instance *DefinitionInstance) operand() DefinitionArgument {
	arg := DefinitionArgument{Kind: definitionArgDefinition.String(), Definition: instance}
	if instance.result != nil {
		arg.Kind, arg.callable = instance.result.Kind, instance.result.callable
	} else if call := instance.call; call != nil && call.outputs == 1 {
		if call.signature != nil {
			arg.setReferenceType(nil, &call.signature.Outputs[0])
		} else if call.nativeText {
			arg.Kind = definitionArgText.String()
		}
	}
	return arg
}

// A native expression without a source signature stays an untyped reference.
func (name *DefinitionArgument) inheritType(value DefinitionArgument) {
	if value.atoms != nil && len(*value.atoms) == 1 && !value.tuple {
		value = (*value.atoms)[0]
	}
	if value.Kind != definitionArgDefinition.String() {
		name.Kind = value.Kind
	}
	name.callable = value.callable
}

// bindResult stages an expression exactly once. Explicit source
// results retain their ordered prerequisites and are rebound by reference.
func (instance DefinitionInstance) bindResult(name DefinitionArgument) (DefinitionInstance, error) {
	if err := instance.checkOperand(); err != nil {
		return DefinitionInstance{}, err
	}
	value, before := instance.operand().boundResult()
	name.inheritType(value)
	expression := "OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}"
	if value.Definition != nil {
		form, err := definitionValueBindingForm(*value.Definition)
		if err != nil {
			return DefinitionInstance{}, err
		}
		expression = form + "{|Key: ~<@Name|Label@>~|}^(<@Value@>)"
	}
	result, err := composeNativeAML(expression, instance.Span, map[string]DefinitionArgument{"Name": name, "Value": value})
	if err != nil {
		return DefinitionInstance{}, err
	}
	result.before = append(before, result.before...)
	result.result = &name
	result.call = instance.call
	result.Bindings = append(append([]DefinitionBinding(nil), instance.Bindings...), result.Bindings...)
	return result, nil
}

// Inspect the AML root, not rendered source. Sibling statements and declarations
// do not acquire an implicit last value. The backend validates child roles.
func definitionValueBindingForm(instance DefinitionInstance) (string, error) {
	expression, siblings, err := normalizeDefinitionGroups(instance.Expression)
	if err != nil {
		return "", err
	}
	if siblings {
		return "", lerrors.TypeMismatch.Errorf("composition requires an explicit result binding")
	}
	expression = strings.TrimSpace(expression)
	end := 0
	for end < len(expression) && expression[end] >= 'A' && expression[end] <= 'Z' {
		end++
	}
	switch expression[:end] {
	case "E", "DE", "GE", "CE", "ME":
		return "DOB", nil
	case "I", "GI", "CI", "MI":
		return "GOB", nil
	case "KY", "KYC", "MY", "HY", "FY", "DY":
		return "MOB", nil
	case "BW":
		return "KOB", nil
	}
	return "", lerrors.TypeMismatch.Errorf("composition requires an explicit result binding")
}
