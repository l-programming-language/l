package Lyger

import (
	"errors"
	"strings"
	"testing"

	"github.com/l-programming-language/l/lerrors"
)

func TestNamedOperandComposition(t *testing.T) {
	for _, word := range []string{"Finisher", "Completion", "Alias"} {
		t.Run(word, func(t *testing.T) {
			source := "Define \"Finish|-es|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~/* <@Label|Text@> */ return <@Statement@>;~|}<DEF>`.\n" +
				"Define \"Completion|-s|----e|----ing\" as a New Finisher.\nUse Completion as \"Alias|-es|-like|-ing\".\n" +
				"Create \"Respond|-s|-ed|-ing|-er\" for Processing a New " + word + " of `marker`.\n"
			c := compileDefinitionSource(t, source, "named-operands.l")
			rec := testExportedRecord(t, c, "Respond")
			bound, err := c.instantiateDefinition(rec, map[string]DefinitionArgument{"Statement": definitionReferenceArgument("result")})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(bound.Expression, `/* "marker" */ return result;`) {
				t.Fatal(bound.Expression)
			}
			located := false
			for _, binding := range bound.Bindings {
				for _, span := range binding.Sources {
					located = located || span.Path == "named-operands.l" && span.Start.Line == 4
				}
			}
			if !located {
				t.Fatal("explicit argument lost its authored source location")
			}
			if _, err := c.instantiateDefinition(rec, map[string]DefinitionArgument{"Statement": definitionReferenceArgument("result"), "Extra": definitionReferenceArgument("ignored")}); !errors.Is(err, lerrors.InvalidInput) {
				t.Fatalf("unused argument: %v", err)
			}
			if _, err := c.bindDefinition(rec, nil, map[*record]bool{rec: true}, nil); !errors.Is(err, lerrors.Cycle) {
				t.Fatalf("recursive definition: %v", err)
			}
		})
	}
}

func TestNamedOperandsEvaluateOnce(t *testing.T) {
	for _, tc := range []struct{ word, file, expression, source string }{
		{"Answer", "named-values.l", "return 7_f64;",
			"Use Function's Return as \"Return\".\nCreate \"Answer|-s|-ed|-ing|-er\" for Returning 7.\n"},
		{"Apply", "named-once.l", "Key: ~next~",
			"Define \"Next|-s|-like|-ing\" as `<DEF>KY{|Key: ~next~|}<DEF>`.\n" +
				"Define \"Pair|-s|-wise|-ing\" as `<DEF>KY{|Key: ~pair~, Inputs: ~&[<@Value@>, <@Value@>]&~|}<DEF>`.\n" +
				"Define \"Copy|--ies|--ied|-ing\" as a New Pair.\nCreate \"Apply|-s|-ed|-ing|-er\" for Processing a New Copy of a New Next.\n"},
	} {
		t.Run(tc.word, func(t *testing.T) {
			c := compileDefinitionSource(t, tc.source, tc.file)
			bound, err := c.instantiateDefinition(testExportedRecord(t, c, tc.word), nil)
			if err != nil || strings.Count(bound.Expression, tc.expression) != 1 {
				t.Fatalf("expected one %q in %s: %v", tc.expression, bound.Expression, err)
			}
		})
	}
}
