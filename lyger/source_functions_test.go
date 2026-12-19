package Lyger

import (
	"fmt"
	"strings"
	"testing"
)

func compileFunctionPlan(t *testing.T, source string) (*orchestrationPlan, error) {
	t.Helper()
	c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
	if c.Error != nil {
		return nil, c.Error
	}
	return planOrchestration(c.Semantics)
}

var identityFunction = functionSource("Echo|-es|-ed|-ing|-er", "\"Value\" as Text", "Text", "Return Value.")
var pairFunction = functionSource("Pair|-s|-ed|-ing|-er", "\"First\" as Text and \"Second\" as Number", "Text and Number", "Return First and Second.")

func TestOrdinaryFunctionSourceCases(t *testing.T) {
	tests := []struct{ name, source, want string }{
		{"multiple results", pairFunction + "Pair `hello` and 7 as \"TextResult\" and \"NumberResult\".\nShow TextResult.\nShow NumberResult.\n", ""},
		{"partial results", pairFunction + "Pair `hello` and 7 as \"First\".\n", "result names"},
		{"duplicate results", pairFunction + "Pair `hello` and 7 as \"Left\" and \"left\".\n", "duplicate declaration"},
		{"reversed results", strings.Replace(pairFunction, "Return First and Second.", "Return Second and First.", 1), "requires Text"},
		{"nested call", identityFunction + functionSource("Wrap|-s|-ped|-ping|-per", "\"Message\" as Text", "Text", "Echo Message as \"Nested\".\nReturn Nested.") + "Wrap `hello` as \"Result\".\nShow Result.\n", ""},
		{"function argument", identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") + "Apply Echo and `hello` as \"Result\".\nShow Result.\n", ""},
		{"Function signature alias", identityFunction + "Use Echo as \"Reflect|-s|-ed|-ing|-or\".\n\n" + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Reflect and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") + "Apply Echo and `hello` as \"Result\".\nShow Result.\n", ""},
		{"function result", identityFunction + functionSource("Select|-s|-ed|-ing|-or", "", "Echo", "Return Echo.") + "Select as \"Choose|-s|--en|--ing|-r\".\nChoose `hello` as \"Result\".\nShow Result.\n", ""},
		{"recursive activation", functionSource("Repeat|-s|-ed|-ing|-er", "\"Ready\" as Truth and \"Message\" as Text", "Text", "If Ready, Return Message.\nRepeat true and Message as \"Nested\".\nReturn Nested.") + "Repeat false and `hello` as \"Result\".\nShow Result.\n", ""},
		{"conditional missing return", strings.Replace(identityFunction, "Return Value.", "If true, Return Value.", 1), "does not return"},
		{"conditional returns", strings.Replace(identityFunction, "Return Value.", "If true, Return Value, else Return `other`.", 1) + "Echo `hello` as \"Result\".\n", ""},
		{"captured value", "Define \"Prefix\" as `before`.\n\n" + functionSource("Read|-s|-|-ing|-er", "", "Text", "Return Prefix.") + "Read as \"Result\".\nShow Result.\n", ""},
		{"typed List argument", functionSource("Keep|-s|--pt|-ing|-er", "\"Items\" as List of Text", "List of Text", "Return Items."), ""},
		{"Function alias", identityFunction + "Use Echo as \"Replay|-s|-ed|-ing|-er\".\nReplay `hello` as \"Result\".\nShow Result.\n", ""},
		{"missing return", strings.Replace(identityFunction, "Return Value.", "Show Value.", 1), "does not return"},
		{"wrong return", strings.Replace(identityFunction, "Return Value.", "Return 7.", 1), "requires Text"},
		{"wrong argument", identityFunction + "Echo 7 as \"Result\".\n", "requires Text"},
		{"missing result", identityFunction + "Echo `hello`.\n", "result names"},
		{"return outside", "Return 7.\n", "unresolved"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := compileFunctionPlan(t, test.source)
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("wanted %q got %v", test.want, err)
			}
		})
	}
}

func TestOrdinaryFunctionAliasKeepsSelectedActivation(t *testing.T) {
	c := executableTestResult(t, memberResolutionSource{main: identityFunction + "Use Echo as \"Replay|-s|-ed|-ing|-er\".\nReplay `hello` as \"Result\".\n"}).Compilation
	var declaration, alias, call *instruction
	if err := c.Semantics.walkInstructions(func(current *instruction) error {
		switch current.Kind {
		case instructionFunction:
			declaration = current
		case instructionAssign:
			if current.Target.Record.runtimeFunctionAlias {
				alias = current
			}
		case instructionInvoke:
			call = current
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if declaration == nil || alias == nil || call == nil {
		t.Fatal("source did not produce Function binding, alias and call")
	}
	c.Semantics.Instructions = []*instruction{declaration, alias, declaration, call}
	plan := requireOrchestrationPlan(t, c.Semantics)
	body := plan.Root.Body
	if body[0].Target.Storage != body[2].Target.Storage || body[1].Target.Storage == body[0].Target.Storage || body[3].Target.Storage != body[1].Target.Storage {
		t.Fatal("saved alias followed the declaration's replacement activation")
	}
	if body[0].Function.Body == body[2].Function.Body || body[0].Function.Inputs[0] == body[2].Function.Inputs[0] {
		t.Fatal("Function activations shared parameter storage")
	}
}

// Shared declaration framing preserves the authored signature and body bytes.
func functionSource(name, inputs, outputs, body string) string {
	if inputs == "" {
		inputs = "No Inputs"
	} else {
		inputs = "Inputs of " + inputs
	}
	if outputs == "" {
		outputs = "No Outputs"
	} else {
		outputs = "Outputs of " + outputs
	}
	return fmt.Sprintf("    Publicly create %q as a New Function with %s and %s.\n%s\n\n", name, inputs, outputs, body)
}

func requireFunctionPlan(t *testing.T, source string) *orchestrationPlan {
	t.Helper()
	plan, err := compileFunctionPlan(t, source)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestNaturalFunctionResults(t *testing.T) {
	source := identityFunction +
		functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") +
		pairFunction +
		functionSource("Exercise|-s|-d|--ing|--er", "\"Message\" as Text and \"Alternate\" as Text and \"Ready\" as Truth", "Text and Number", "If Ready is false, Return Alternate and 0.\nApply Echo and Message as \"Reply\".\nPair Reply and 7 as \"Left\" and \"Right\".\nReturn Left and Right.")
	c := compileDefinitionSource(t, source, "natural.l")
	testNativeDefinitionLibrary(t, c, "Exercise", "natural", `#[path="src/natural.rs"] mod generated;
fn main() {
    let message = String::from("hello 雪");
    let (text, number) = generated::exercise(&message, "other", true);
    assert_eq!((text,number), ("hello 雪",7.0));
    assert_eq!(text.as_ptr(), message.as_ptr());
    assert_eq!(generated::exercise(&message, "other", false),("other",0.0));
}`)
}

func TestNaturalStatementSequence(t *testing.T) {
	for _, action := range []string{"Opening and then Closing", "Marking 1 and then Marking 2"} {
		t.Run(action, func(t *testing.T) {
			source := "Define \"Mark|-s|-ed|-ing|-er\" to `<DEF>KY{|Key: ~crate::mark~, Inputs: ~&[<@Value@>]&~|}<DEF>`.\n\n" +
				"    Publicly create \"Open|-s|-ed|-ing|-er\" as a Generic `open` Function with No Inputs and No Outputs.\nMark 1.\n\n" +
				"    Publicly create \"Close|-s|-d|--ing|--er\" as a Generic `close` Function with No Inputs and No Outputs.\nMark 2.\n\n" +
				"Create \"Perform|-s|-ed|-ing|-er\" for " + action + ".\n\n" +
				"    Publicly create \"Exercise|-s|-d|--ing|--er\" as a Generic `exercise` Function with No Inputs and No Outputs.\nPerform.\n"
			testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "sequence.l"), "Exercise", "ordered", `
static EVENTS: std::sync::Mutex<Vec<u8>> = std::sync::Mutex::new(Vec::new());
pub fn mark(value:f64){EVENTS.lock().unwrap().push(value as u8);}
#[path="src/ordered.rs"] mod generated;
fn main(){generated::exercise(); assert_eq!(&*EVENTS.lock().unwrap(), &[1,2]);}`)
		})
	}
}

func TestNaturalNativeResult(t *testing.T) {
	for _, body := range []string{"Read.", "Read as \"Value\" and \"Extra\".", "Read as \"Value\".\nReturn Value."} {
		t.Run(body, func(t *testing.T) {
			source := nativeFamilyFunction + "    Publicly create \"Exercise|-s|-d|--ing|--er\" as a Generic `exercise` Function with No Inputs and Outputs of `f64`.\n" + body + "\n"
			c := NewLygerService(canonicalTestOptions()).NewCompilation([]byte(source), "result.l")
			c.Make()
			if strings.Contains(body, "Return") {
				if c.Error != nil {
					t.Fatal(c.Error)
				}
				testNativeDefinitionLibrary(t, c, "Exercise", "results", `#[path="src/results.rs"] mod generated;fn main(){assert_eq!(generated::exercise(),7.0);}`)
			} else if c.Error == nil {
				if _, err := c.ComposeDefinition("Exercise"); err == nil {
					t.Fatal("accepted wrong result count")
				}
			}
		})
	}
}

func TestNaturalAppRejectsWrongSignature(t *testing.T) {
	source := identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") + "Create \"Demo\" as a New Basic App.\n"
	for _, call := range []string{"Echoes a New Text from Demo's Output as \"Reply\"", "Prints No Echoer of `hidden`", "Prints a New Echoer of `x` from Demo's Output", "Echoes 7 as \"Result\"", "Echoes true as \"Result\"", "Applies No Echo and `x` as \"Hidden\"", "Applies Apply and `hello` as \"Result\"", "Echoes `discarded`"} {
		if _, err := NewLygerService(canonicalTestOptions()).Compile([]byte(source+"Demo "+call+".\n"), "wrong.l"); err == nil {
			t.Errorf("accepted %s", call)
		}
	}
}

func TestNaturalOneResultOperand(t *testing.T) {
	for _, outputs := range []string{"No Outputs", "Outputs of `f64` and `f64`", "Outputs of `(f64,f64)`", "Outputs of `()`"} {
		source := "    Publicly create \"Read|-s|-|-ing|-er\" as a Generic `read` Function with No Inputs and " + outputs + ".\nPrint `read`.\n\n" +
			"    Publicly create \"Take|-s|--ook|--ing|-r\" as a Generic `take` Function with Inputs of \"Value\" as `T` and No Outputs.\nPrint `take`.\n\n" +
			"    Publicly create \"Exercise|-s|-d|--ing|--er\" as a Generic `exercise` Function with No Inputs and No Outputs.\nTake a New Reader.\n"
		_, err := compileDefinitionSource(t, source, "arity.l").ComposeDefinition("Exercise")
		if (err == nil) != strings.Contains(outputs, "(") {
			t.Errorf("single argument from %s: %v", outputs, err)
		}
	}
}

func TestNaturalStatementOwnership(t *testing.T) {
	for _, body := range []string{"Print Value.\nDemo Prints `escaped`.", "If false, Echo Value as \"Reply\".\nPrint Reply.", "If false, Echo Value as \"Reply\", else Print Reply."} {
		source := identityFunction + functionSource("Greet|-s|-ed|-ing|-er", "\"Value\" as Text", "", body) + "Create \"Demo\" as a New Basic App.\nDemo Greets `ok`.\n"
		if _, err := NewLygerService(canonicalTestOptions()).Compile([]byte(source), "nested.l"); err == nil {
			t.Errorf("escaped owner: %s", body)
		}
	}
}

func TestNaturalForwardedReturn(t *testing.T) {
	c := compileDefinitionSource(t, identityFunction+functionSource("Reflect|-s|-ed|-ing|-or", "\"Message\" as Text", "Text", "Return a New Echoer of Message."), "forward.l")
	testNativeDefinitionLibrary(t, c, "Reflect", "forward", `#[path="src/forward.rs"] mod generated;fn main(){assert_eq!(generated::reflect("ok"),"ok");}`)
}
