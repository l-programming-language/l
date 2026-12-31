package Lyger

import (
	"errors"
	"strings"
	"testing"

	"github.com/l-programming-language/l/lerrors"
)

func (c *Compilation) instantiateDefinition(rec *record, arguments map[string]DefinitionArgument) (DefinitionInstance, error) {
	if c.locals == nil {
		defer c.definitionScope()()
	}
	return c.instantiateSourceCall(rec, nil, nil, arguments, make(map[string]bool), make(map[*record]bool), nil)
}

func TestNamedOperandComposition(t *testing.T) {
	for _, tc := range []struct{ word, target string }{{"Finisher", "Finish"}, {"Completion", "Completion"}, {"Alias", "Alias"}} {
		t.Run(tc.word, func(t *testing.T) {
			source := "Define \"Finish|-es|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~/* <@Label|Text@> */ return <@Statement@>;~|}<DEF>`.\n" +
				"Define \"Completion|-s|----e|----ing\" as a New Finisher.\nUse Completion as \"Alias|-es|-like|-ing\".\n" +
				"Create \"Respond|-s|-ed|-ing|-er\" for Processing a New " + tc.word + " of `marker`.\n"
			c := compileDefinitionSource(t, source, "named-operands.l")
			rec := testExportedRecord(t, c, "Respond")
			defer c.definitionScope()()
			args := map[string]DefinitionArgument{"Statement": definitionReferenceArgument("result"), "Extra": definitionReferenceArgument("ignored")}
			used := make(map[string]bool)
			bound, err := c.instantiateSourceCall(rec, nil, nil, args, used, make(map[*record]bool), nil)
			if err != nil || !used["Statement"] || used["Extra"] {
				t.Fatalf("named operands consumed: %v, %v", used, err)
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
			target := testExportedRecord(t, c, tc.target)
			values := []DefinitionArgument{{Kind: "Text", Text: "marker"}, args["Statement"]}
			if direct, err := c.instantiateCall(target, values, make(map[*record]bool)); err != nil || !strings.Contains(direct.Expression, `/* "marker" */ return result;`) {
				t.Fatalf("positional operands: %s, %v", direct.Expression, err)
			}
			if _, err := c.instantiateCall(target, append(values, args["Extra"]), make(map[*record]bool)); !errors.Is(err, lerrors.InvalidInput) {
				t.Fatalf("unused argument: %v", err)
			}
			if _, err := c.instantiateSourceCall(rec, nil, nil, nil, make(map[string]bool), map[*record]bool{rec: true}, nil); !errors.Is(err, lerrors.Cycle) {
				t.Fatalf("recursive definition: %v", err)
			}
		})
	}
}

func TestNamedOperandsEvaluateOnce(t *testing.T) {
	const answer = "Use Function's Return as \"Return\".\nCreate \"Answer|-s|-ed|-ing|-er\" for Returning 7.\n"
	c := compileDefinitionSource(t, answer+exerciseHeader+"Answer.\n", "named-values.l")
	if _, err := c.ComposeDefinition("Answer"); err == nil {
		t.Fatal("transfer expanded outside its callable")
	}
	if got := composeTestDefinition(t, c, "Exercise"); strings.Count(got.Expression, "return 7_f64;") != 1 {
		t.Fatalf("expected one return in %s", got.Expression)
	}
	source := "Define \"Next|-s|-like|-ing\" as `<DEF>KY{|Key: ~next~|}<DEF>`.\n" +
		"Define \"Pair|-s|-wise|-ing\" as `<DEF>KY{|Key: ~pair~, Inputs: ~&[<@Value@>, <@Value@>]&~|}<DEF>`.\n" +
		"Define \"Copy|--ies|--ied|-ing\" as a New Pair.\nCreate \"Apply|--ies|--ied|-ing|--ier\" for Processing a New Copy of a New Next.\n"
	c = compileDefinitionSource(t, source, "named-once.l")
	if got := composeTestDefinition(t, c, "Apply"); strings.Count(got.Expression, "Key: ~next~") != 1 {
		t.Fatalf("expected one evaluation in %s", got.Expression)
	}
}
