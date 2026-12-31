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
var selectFunction = identityFunction + functionSource("Select|-s|-ed|-ing|-or", "", "Echo", "Return Echo.")

const selectAlias = `Select as "Fetch|-es|-ed|-ing|-er" and then Use Fetch as "Relay|-s|-ed|-ing|-er" and then `

var pairFunction = functionSource("Pair|-s|-ed|-ing|-er", "\"First\" as Text and \"Second\" as Number", "Text and Number", "Return First and Second.")

func TestOrdinaryFunctionSourceCases(t *testing.T) {
	const app = "Create \"Demo\" as a New Basic App.\n\n"
	tests := []struct{ name, source, want string }{
		{"input read", app + strings.Replace(identityFunction, "as Text", "as Text from Demo's Output", 1), "unsupported qualifier"},
		{"output read", app + strings.Replace(identityFunction, "of Text", "of Text from Demo's Error", 1), "unsupported qualifier"},
		{"result read", app + identityFunction + "Demo Echoes `ok` as \"Value\" from Demo's Output.", "unsupported qualifier"},
		{"negated result", pairFunction + "Pair `ok` and 7 as \"First\" and No \"Second\".", "unsupported qualifier"},
		{"native input", functionSource("Greet|-s|-ed|-ing|-er", "\"Value\" as No `&str`", "", "Print Value."), "unsupported qualifier"},
		{"native output", strings.Replace(nativeFamilyFunction, "of `f64`", "of No `f64`", 1), "unsupported qualifier"},
		{"callback modifier", identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay\" as a New Echoer", "", "Return."), "unsupported reference modifier"},
		{"nested read", app + functionSource("Keep|-s|---pt|-ing|-er", "\"Items\" as List of Text from Demo's Output", "List of Text", "Return Items."), "unsupported qualifier"},
		{"negated header", strings.Replace(identityFunction, "a New Function", "No Function", 1), "unsupported Function header"},
		{"header read", app + strings.Replace(identityFunction, "Function with", "Function of a New Text from Demo's Output with", 1), "unsupported Function header"},
		{"extra directive", strings.Replace(identityFunction, "of Text.", "of Text for Printing `hidden`.", 1), "unsupported Function header"},
		{"missing outputs", strings.Replace(identityFunction, " and Outputs of Text.\nReturn", ".\nPrint", 1), "explicit signature"},
		{"multiple results", pairFunction + "Pair `hello` and 7 as \"TextResult\" and \"NumberResult\".\nShow TextResult.\nShow NumberResult.\n", ""},
		{"partial results", pairFunction + "Pair `hello` and 7 as \"First\".\n", "result names"},
		{"duplicate results", pairFunction + "Pair `hello` and 7 as \"Left\" and \"left\".\n", "duplicate declaration"},
		{"reversed results", strings.Replace(pairFunction, "Return First and Second.", "Return Second and First.", 1), "requires Text"},
		{"nested call", identityFunction + functionSource("Wrap|-s|-ped|-ping|-per", "\"Message\" as Text", "Text", "Echo Message as \"Nested\".\nReturn Nested.") + "Wrap `hello` as \"Result\".\nShow Result.\n", ""},
		{"function argument", identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") + "Apply Echo and `hello` as \"Result\".\nShow Result.\n", ""},
		{"Function signature alias", identityFunction + "Use Echo as \"Reflect|-s|-ed|-ing|-or\".\n\n" + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Reflect and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") + "Apply Echo and `hello` as \"Result\".\nShow Result.\n", ""},
		{"function result", selectFunction + "Select as \"Choose|-s|--en|--ing|-r\".\nChoose `hello` as \"Result\".\nShow Result.\n", ""},
		{"coordinated output required", selectFunction + "Select as \"Fetch|-es|-ed|-ing|-er\" and then Fetch `hello`.\n", "result names"},
		{"same-statement alias", identityFunction + "Use Echo as \"Repeat|-s|-ed|-ing|-er\" and then Repeat `hello` as \"Result\".", ""},
		{"alias of actor", selectFunction + "Select as \"Fetch|-es|-ed|-ing|-er\" and then Use Fetcher as \"Relay|-s|-ed|-ing|-er\" and then Relay `hello` as \"Reply\".", "family"},
		{"alias of active noun", selectFunction + "Select as \"Fetch|-es|-ed|-ing|-er\" and then Use Fetcher as \"Task|-s|-like|-ing\" and then Tasking `hello` as \"Reply\".", "unresolved"},
		{"alias type", selectFunction + selectAlias + `Relay 7 as "Reply".`, "requires Text"},
		{"alias output required", selectFunction + selectAlias + "Relay `value`.", "result names"},
		{"premature alias", selectFunction + "Relay `early` as \"Reply\" and then " + selectAlias + "Show Reply.", "unresolved"},
		{"premature result", selectFunction + "Fetch `hello` as \"Result\" and then Select as \"Fetch|-es|-ed|-ing|-er\".\n", "unresolved"},
		{"coordinated no outputs", functionSource("Greet|-s|-ed|-ing|-er", "\"Value\" as Text", "", "Print Value.") + functionSource("Select|-s|-ed|-ing|-or", "", "Greet", "Return Greet.") + "Select as \"Fetch|-es|-ed|-ing|-er\" and then Fetch `hello`.\n", ""},
		{"later coordinated result", selectFunction + "Define \"Count\" as 1 and then Select as \"Fetch|-es|-ed|-ing|-er\" and then Fetch `hello` as \"Reply\".\n", ""},
		{"recursive activation", functionSource("Repeat|-s|-ed|-ing|-er", "\"Ready\" as Truth and \"Message\" as Text", "Text", "If Ready, Return Message.\nRepeat true and Message as \"Nested\".\nReturn Nested.") + "Repeat false and `hello` as \"Result\".\nShow Result.\n", ""},
		{"branch callback alias", identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Saved\" as Echo and \"Message\" as Text", "Text", "If false, Use Saved as \"Relay|-s|-ed|-ing|-er\", else Return a New Relayer of Message.\nReturn Message."), "not definitely assigned"},
		{"invalid alias subject", identityFunction + "Define \"Name\" as 7.\nName Uses Echo as \"Repeat|-s|-ed|-ing|-er\".", "unsupported subjective instruction"},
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
			if (err == nil) != (test.want == "") || err != nil && !strings.Contains(err.Error(), test.want) {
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
	requireFrontendSuccess(t, err)
	return plan
}

func TestNaturalFunctionResults(t *testing.T) {
	source := identityFunction +
		functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") +
		pairFunction +
		functionSource("Exercise|-s|-d|--ing|--er", "\"Message\" as Text and \"Alternate\" as Text and \"Ready\" as Truth", "Text and Number", "Define \"Flag\" as Ready.\nIf Flag is false, Return Alternate and 0.\nApply Echo and Message as \"Reply\".\nPair Reply and 7 as \"Left\" and \"Right\".\nDefine \"Count\" as Right.\nReturn Left and Count.")
	routine := "Define \"Routine|-s|-like|--ing\" as `<DEF>FW{|Func{Key: <@ID|Text@>, Inputs: <@Params|Props@>, Outputs: <@Types|Texts@>}Func|}^(<@Body@>)<DEF>`.\n" +
		"Define any Routine's \"End|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return <@Items|Results@>;~|}<DEF>`.\n\n"
	for _, program := range []string{source, routine + strings.NewReplacer("New Function", "New Routine", "Return ", "End ", "Replay Message", "Replay a New Echoer of Message").Replace(source)} {
		c := compileDefinitionSource(t, program, "natural.l")
		testNativeDefinitionLibrary(t, c, "Exercise", "natural", `#[path="src/natural.rs"] mod generated;
fn main() {
    let message = String::from("hello 雪");
    let (text, number) = generated::exercise(&message, "other", true);
    assert_eq!((text,number), ("hello 雪",7.0));
    assert_eq!(text.as_ptr(), message.as_ptr());
    assert_eq!(generated::exercise(&message, "other", false),("other",0.0));
}`)
	}
}

func TestNaturalStatementSequence(t *testing.T) {
	for _, action := range []string{"Opening and then Closing", "Marking 1 and then Marking 2", "Recording 1 and 2", "Processing a New Process for Recording 1 and 2"} {
		t.Run(action, func(t *testing.T) {
			source := "Define \"Mark|-s|-ed|-ing|-er\" to `<DEF>KY{|Key: ~crate::mark~, Inputs: ~&[<@Value@>]&~|}<DEF>`.\n\n" +
				"    Publicly create \"Open|-s|-ed|-ing|-er\" as a Generic `open` Function with No Inputs and No Outputs.\nMark 1.\n\n" +
				"    Publicly create \"Close|-s|-d|--ing|--er\" as a Generic `close` Function with No Inputs and No Outputs.\nMark 2.\n\n" +
				"Create \"Record|-s|-ed|-ing|-er\" for Marking any Number.\nCreate \"Perform|-s|-ed|-ing|-er\" for " + action + ".\n\n" +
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
	const grouped = "GE^(E{|Statement: ~<@V@>~|}*E{|Statement: ~/* marker */~|})"
	const tail = "GE^(E{|Statement: ~<@V@>~|}*<@Tail@>)"
	const marker = "Define \"Marker|-s|-like|-ing\" as `<DEF>E{|Statement: ~/* marker */~|}<DEF>`.\n\n"
	const wrappers = "Define \"Bind|-s|----ound|-ing|-er\" to `<DEF>MOB{|Key: ~<@Name|Label@>~|}^(<@Body|Syllable@>)<DEF>`.\n" +
		"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>(MOB){|Key: ~_~|}^<@Body@><DEF>`.\n\n"
	for _, form := range []string{
		tail, "DOB{|Key: ~_~|}^" + tail, "GE^(E{|Statement: ~<@V@>~|}*GE^<@Tail@>)",
		"GE^(E{|Statement: ~<@V@>~|}*<@Tail@>*E{|Statement: ~/* after */~|})",
		grouped, "DOB{|Key: ~_~|}^GE^(E{|Statement: ~/* marker */~|}*E{|Statement: ~<@V@>~|})",
		"GE{|Key: ~Evaluate~|}^(E{|Statement: ~/* ( * ^ ) */~|}*" + grouped + ")",
		"O{|Key: ~_~, Value: ~<@V@>~|}", "DOB{|Key: ~_~|}^E{|Statement: ~<@V@>~|}",
		"DOB{|Key: ~_~|}^E{|Statement: ~\t<@V@>\t~|}", "DOB{|Key: ~_~|}^E{|Statement: ~/* marker */ <@V@>~|}",
		`OB{|Key: ~_~, Val/*|a b|*\ue: ~<@V@>~|}`, `OB{|Key: ~_~, Val/*|a:b|*\ue: ~<@V@>~|}`,
		`O/*|foo|*\B{|Key: ~_~, Value: ~<@V@>~|}`, `OB{|Key: ~_~, Val/*|foo|*\ue: ~<@V@>~|}`,
		"OB{|Key: ~_~, Value: ~<@V@>~|}", "(OB){|Key: ~_~, Values: ~&[<@V@>]&~|}",
		"OB{|Keys: ~&[_]&~, Values: ~&[<@V|Atoms@>]&~|}", `["OB{|Key: ~_~, Value: ~<@V@>~|}"]`,
	} {
		source := nativeFamilyFunction + "Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>" + form + "<DEF>`.\n\n" + exerciseHeader
		args := "a New Reader"
		if strings.Contains(form, "<@Tail@>") {
			source, args = marker+source, args+" and a New Marker"
		}
		if form == tail {
			testExercise(t, compileDefinitionSource(t, source+"Return a New Passer of "+args+".\n", "tail.l"))
		}
		source += "Pass " + args + ".\nReturn 9.\n"
		want := "requires 1 result"
		if strings.Contains(form, "/*|") {
			want = "fixed glyph and field names"
		}
		if _, err := compileDefinitionSource(t, source, "discard.l").ComposeDefinition("Exercise"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s discarded an output: %v", form, err)
		}
	}
	typed := functionSource("Read|-s|-|-ing|-er", "", "Number", "Return 7.")
	const pass = "Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>" + grouped + "<DEF>`.\n\n"
	testExercise(t, compileDefinitionSource(t, nativeFamilyFunction+pass+exerciseHeader+"Return a New Passer of a New Reader.\n", "grouped.l"))
	const nested = "Define \"Wrap|-s|-ped|-ping|-per\" to `<DEF>GE^(E{|Statement: ~/* before */~|}*<@Body@>)<DEF>`.\n\n"
	testExercise(t, compileDefinitionSource(t, nativeFamilyFunction+pass+nested+exerciseHeader+"Return a New Wrapper of a New Passer of a New Reader.\n", "nested.l"))
	testExercise(t, compileDefinitionSource(t, typed+wrappers+exerciseHeader+"Create \"Packed\" as a New Binder of a New Reader.\nReturn Packed.\n", "typed-binder.l"))
	const pair = "    Publicly create \"Pair|-s|-ed|-ing|-er\" as a Generic `pair` Function with No Inputs and Outputs of `f64` and `f64`.\nReturn 7 and 8.\n\n"
	const write = "    Publicly create \"Write|-s|--ten|--ing|--er\" as a Generic `write` Function with No Inputs and No Outputs.\nPrint `ok`.\n\n"
	const supply = "Define \"Tuple|-s|-like|-ing\" as `<DEF>E{|Statement: ~(7.0,8.0)~|}<DEF>`.\n\n" +
		"    Publicly create \"Supply|--ies|--ied|-ing|--ier\" as a Generic `supply` Function with No Inputs and Outputs of `(f64,f64)`.\nReturn a New Tuple.\n\n"
	for _, tc := range []struct{ body, outputs, want string }{
		{"Read.", "f64", "requires 1 result"}, {"Read as \"Value\" and \"Extra\".", "f64", "got 2 result names"},
		{"Create \"Packed\" as a New Pairer.\nReturn Packed.", "(f64,f64)", "one result, got 2"},
		{"Create \"Packed\" as a New Writer.\nReturn Packed.", "()", "one result, got 0"},
		{"Create \"Packed\" as a New Binder of a New Pairer.\nReturn Packed.", "(f64,f64)", "one result, got 2"},
		{"Create \"Packed\" as a New Binder of a New Writer.\nReturn Packed.", "()", "one result, got 0"},
		{"Pass a New Reader.\nReturn 9.", "f64", "requires 1 result"},
		{"Create \"Packed\" as a New Binder of a New Reader.\nReturn Packed.", "f64", ""},
		{"Return.", "()", "Return requires 1"}, {"Return 7 and 8.", "(f64,f64)", "Return requires 1"}, {"Print `ok`.", "()", "does not return"},
		{"Return a New Supplier.", "f64` and `f64", "Return requires 2"},
		{"Return a New Read.", "f64", "actor form"}, {"Return a New Reader with No Outputs.", "f64", "signature"},
		{"Read as \"Value\".\nReturn Value.", "f64", ""},
	} {
		source := nativeFamilyFunction + pair + write + supply + wrappers + strings.Replace(exerciseHeader, "f64", tc.outputs, 1) + tc.body + "\n"
		c := NewLygerService(canonicalTestOptions()).NewCompilation([]byte(source), "result.l")
		c.Make()
		if tc.want == "" {
			testNativeDefinitionLibrary(t, c, "Exercise", "results", `#[path="src/results.rs"] mod generated;fn main(){assert_eq!(generated::exercise(),7.0);}`)
		} else if _, err := c.ComposeDefinition("Exercise"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", tc.body, tc.want, err)
		}
	}
}

func TestTypedFunctionMetadata(t *testing.T) {
	for _, slot := range []string{"Thing", "text"} {
		t.Run(slot, func(t *testing.T) {
			source := functionSource("Fetch|-es|-ed|-ing|-er", "", "Text", "Return `fetched`.") +
				"Define \"Check|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~assert_eq!(<@Value|" + slot + "@>, \"fetched\");~|}<DEF>`.\n" +
				"Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}<DEF>`.\n" +
				"Define \"Bind|-s|----ound|-ing|-er\" to `<DEF>MOB{|Key: ~<@Name|Label@>~|}^(<@Body|Syllable@>)<DEF>`.\n" +
				exerciseHeader + "Check a New Fetcher.\nCreate \"Saved\" as a New Holder of a New Fetcher.\nCheck Saved.\nCreate \"BoundValue\" as a New Binder of a New Fetcher.\nCheck BoundValue.\nCreate \"Copy\" as a New Holder of Saved.\nCheck Copy.\nReturn 7.\n"
			testExercise(t, compileDefinitionSource(t, source, "typed-slot.l"))
		})
	}
}

func TestNaturalAppRejectsWrongSignature(t *testing.T) {
	source := identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text", "Text", "Replay Message as \"Nested\".\nReturn Nested.") + "Create \"Demo\" as a New Basic App.\n"
	for _, call := range []string{"Prints a New Echo of `root`", "Prints Echo of `root`", "Echoes a New Text from Demo's Output as \"Reply\"", "Prints No Echoer of `hidden`", "Prints a New Echoer of `x` from Demo's Output", "Echoes 7 as \"Result\"", "Echoes true as \"Result\"", "Applies No Echo and `x` as \"Hidden\"", "Applies Apply and `hello` as \"Result\"", "Echoes `discarded`"} {
		if _, err := NewLygerService(canonicalTestOptions()).Compile([]byte(source+"Demo "+call+".\n"), "wrong.l"); err == nil {
			t.Errorf("accepted %s", call)
		}
	}
}

func TestNaturalOneResultOperand(t *testing.T) {
	for outputs, body := range map[string]string{
		"No Outputs": "Print `read`.", "Outputs of `f64` and `f64`": "Return 7 and 8.",
		"Outputs of `(f64,f64)`": "Return a New Tuple.", "Outputs of `()`": "Return a New Unit.",
	} {
		source := "Define \"Tuple|-s|-like|-ing\" as `<DEF>E{|Statement: ~(7.0,8.0)~|}<DEF>`.\nDefine \"Unit|-s|-like|-ing\" as `<DEF>E{|Statement: ~()~|}<DEF>`.\n\n" +
			"    Publicly create \"Read|-s|-|-ing|-er\" as a Generic `read` Function with No Inputs and " + outputs + ".\n" + body + "\n\n" +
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

func TestActorBindings(t *testing.T) {
	exercise := func(t *testing.T, program string) {
		t.Helper()
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, program, "callback.l"), "Exercise", "callback", `#[path="src/callback.rs"] mod generated;
fn main(){let input=String::from("ok");let output=generated::exercise(&input);assert_eq!(output,input);assert_eq!(output.as_ptr(),input.as_ptr());}`)
	}
	const native = "    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with Inputs of \"Message\" as `&str` and Outputs of `&str`.\n"
	borrow := functionSource("Borrow|-s|-ed|-ing|-er", "\"Value\" as `&str`", "`&str`", "Return Value.")
	for _, body := range []string{
		"Return a New Text of a Borrower of Message.",
		"Use Borrow as \"Lend|-s|--nt|-ing|-er\".\nReturn a New Text of a Lender of Message.",
		"Define \"Saved\" as a Borrower of Message.\nDefine \"Copy\" as a New Text of Saved.\nReturn Copy.",
		"Borrow Message as \"Prior\".\nDefine \"Saved\" as a New Text of Prior.\nReturn Saved.",
		"Define \"Saved\" as a New Text of a New Borrower of Message.\nReturn Saved.",
	} {
		t.Run(body, func(t *testing.T) { exercise(t, borrow+native+body) })
	}
	const relay = "\nReturn a New Relayer of Message.\n"
	for _, body := range []string{
		"Use Message as \"Alpha\" and then Use Alpha as \"Beta\" and then Return Beta.",
		"Use Message as \"Alpha\".\nUse Alpha as \"Beta\".\nReturn Beta.",
		"Define \"Saved\" as a New Text of Message.\nDefine \"Copy\" as a New Text of Saved.\nReturn Copy.",
		"Define \"Saved\" as Message.\nUse Saved as \"Alias\".\nDefine \"Copy\" as a New Text of Alias.\nReturn Copy.",
		"Define \"Nested\" as a New Text of a New Echoer of Message.\nReturn Nested.",
	} {
		t.Run(body, func(t *testing.T) {
			exercise(t, identityFunction+native+body)
			exercise(t, identityFunction+functionSource("Exercise|-s|-d|--ing|-r", "\"Message\" as Text", "Text", body))
		})
	}
	for _, body := range []string{
		`Define "Relay|-s|-ed|-ing|-er" as Echo.` + relay,
		"Define \"Prior\" as `ok`.\nDefine \"Copy\" as it.\nEcho Copy as \"Check\".\nReturn Message.\n",
		"Define \"Copy\" as a New Text of Message.\nEcho Copy as \"Prior\".\nDefine \"Saved\" as a New Text of it.\nReturn Saved.\n",
		"Define \"Stored\" as Echo.\nUse Stored as \"Relay|-s|-ed|-ing|-er\"." + relay,
		"Create \"Stored\" as a New Selector.\nUse Stored as \"Relay|-s|-ed|-ing|-er\"." + relay,
		"Create \"Relay|-s|-ed|-ing|-er\" as a New Selector." + relay,
		"Create \"Stored\" as a New Selector.\nDefine \"Relay|-s|-ed|-ing|-er\" as Stored." + relay,
	} {
		t.Run(body, func(t *testing.T) { exercise(t, selectFunction+native+body) })
	}
	const replay = "\"Replay|-s|-ed|-ing|-er\" as Echo and \"Message\" as Text"
	const copies = "Define \"Saved\" as Relay.\nDefine \"Assist|-s|-ed|-ing|-er\" as Relay.\nReturn a New Applier of Saved and a New Assister of Message."
	source := selectFunction + functionSource("Apply|--ies|--ied|-ing|--ier", replay, "Text", "Define \"Stored\" as Replay.\nDefine \"Repeat|-s|-ed|-ing|-er\" as Stored.\nUse Repeat as \"Reflect|-s|-ed|-ing|-or\".\nReplay Message as \"Reply\".\nReturn a New Reflector of a New Replayer of Reply.") +
		functionSource("Join|-s|-ed|-ing|-er", "\"Left\" as Text and \"Right\" as Text", "Text", "Return Left.") +
		functionSource("Forward|-s|-ed|-ing|-er", replay, "Text", "Use Replay as \"Relay|-s|-ed|-ing|-er\".\n"+copies)
	for _, body := range []string{
		"Return a New Forwarder of Echo and Message.",
		"Select as \"Saved\".\nReturn a New Applier of it and Message.",
		"Select as \"Saved\".\nDefine \"Relay|-s|-ed|-ing|-er\" as it.\nReturn a New Relayer of Message.",
		"Echo Message as \"Saved\".\nDefine \"Copy\" as it.\nReturn Copy.",
		"Select as \"Saved\".\nUse it as \"Relay|-s|-ed|-ing|-er\".\nReturn a New Relayer of Message.",
		"Echo Message as \"Saved\".\nUse it as \"Alias\".\nReturn Alias.",
		"If true, Use Echo as \"Relay|-s|-ed|-ing|-er\" and then Return a New Relayer of Message.\nReturn `wrong`.",
		selectAlias + `Relay Message as "Nested" and then Return Nested.`,
		selectAlias + `Use Relay as "Assist|-s|-ed|-ing|-er" and then Return a New Joiner of a New Assister of Message and Message.`,
		selectAlias + `Echo Message as "First" and then Return a New Applier of Relay and First.`,
		`Select as "Stored" and then Use Stored as "Relay|-s|-ed|-ing|-er" and then Return a New Joiner of a New Relayer of Message and Message.`,
		"Select as \"Fetch|-es|-ed|-ing|-er\".\nUse Fetch as \"Relay|-s|-ed|-ing|-er\".\n" + copies,
		"Select as \"Fetch|-es|-ed|-ing|-er\".\nUse Fetch as \"Relay|-s|-ed|-ing|-er\".\nRelay Message as \"Nested\".\nReturn a New Applier of Echo and a New Fetcher of Nested.",
		"Select as \"Fetch|-es|-ed|-ing|-er\" and then Fetch Message as \"Nested\" and then Return Nested.",
		"Select as \"Fetch|-es|-ed|-ing|-er\" and then Return a New Applier of Fetch and Message.",
		"Select as \"Fetch|-es|-ed|-ing|-er\" and then Return a New Applier of Echo and a New Fetcher of Message.",
		"Select as \"Fetch|-es|-ed|-ing|-er\" and then Return a New Joiner of a New Fetcher of Message and Message.",
		"If true, Select as \"Fetch|-es|-ed|-ing|-\" and then Return a New Fetch of Message.\nReturn `wrong`.",
	} {
		t.Run(body, func(t *testing.T) {
			exercise(t, source+functionSource("Exercise|-s|-d|--ing|-r", "\"Message\" as Text", "Text", body))
		})
	}
}

func TestCopiedActor(t *testing.T) {
	const echo = "    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic `echo` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nReturn Value.\n\n"
	for _, fn := range []struct{ source, target, input string }{{nativeFamilyFunction, "Read", ""}, {echo, "Echo", " 7"}} {
		for _, copy := range nativeFunctionFamilyCopies("Task|-s|-ed|-ing|-er", fn.target, true) {
			t.Run(fn.target+"/"+copy.name, func(t *testing.T) {
				source := fn.source + copy.source + exerciseHeader + "Task" + fn.input + " as \"Reply\".\nReturn Reply.\n"
				testExercise(t, compileDefinitionSource(t, source, "copy.l"))
			})
		}
	}
	for _, copy := range nativeFunctionFamilyCopies("Task|-s|-ed|-ing|-er", "Echo", false) {
		for _, expr := range []string{"Task of 7", "Task using 7", "a New Tasker of 7"} {
			c := compileDefinitionSource(t, echo+copy.source+exerciseHeader+"Return "+expr+".\n", "copy.l")
			_, err := c.ComposeDefinition("Exercise")
			if strings.Contains(expr, "Tasker") != (err == nil) || err != nil && !strings.Contains(err.Error(), "actor form") {
				t.Errorf("%s %s: %v", copy.name, expr, err)
			}
		}
	}
}

func standaloneFunctionError(source string) error {
	r, err := NewLygerService(canonicalTestOptions()).Compile([]byte(source), "unused.l")
	if err != nil {
		return err
	}
	return r.ValidateStandaloneApp()
}

func TestForwardedReturnType(t *testing.T) {
	prefix := functionContractSource()
	for _, body := range []string{"Printing `start` and then ", "Processing a New Process for "} {
		for result, output := range map[string]string{"7": "Text", "Respond": "Echo", "Echo": "Echo"} {
			source := prefix + "Create \"Finish|-es|-ed|-ing|-er\" for " + body + "Function's Returning " + result + ".\n\n" + functionSource("Select|-s|-ed|-ing|-or", "", output, "Finish.") + "Create \"Demo\" as a New Basic App.\nDemo Prints `ok`.\n"
			err := standaloneFunctionError(source)
			if (err == nil) != (result == output) {
				t.Errorf("%s%s as %s: %v", body, result, output, err)
			}
		}
	}
}

func TestProcessActorResults(t *testing.T) {
	const wrappers = "Define \"Bind|-s|----ound|-ing|-er\" to `<DEF>MOB{|Key: ~<@Name|Label@>~|}^<@Body@><DEF>`.\n" +
		"Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}<DEF>`.\n"
	read := functionSource("Read|-s|-|-ing|-er", "", "Number", "Return 7.") + wrappers
	for _, branch := range []string{"If false, Hide, else Print `ok`.", "If true, Print `ok`, else Hide."} {
		source := read + "Create \"Hide|-s|---dden|--ing|--er\" for Processing a New Holder of a New Reader.\n\n" +
			functionSource("Try|--ies|--ied|-ing|--ier", "", "", branch) + "Create \"Demo\" as a New Basic App.\nDemo Prints `ok`.\n"
		err := standaloneFunctionError(source)
		if err == nil || !strings.Contains(err.Error(), "result") {
			t.Errorf("unchecked branch %s: %v", branch, err)
		}
	}
	for _, action := range []string{"Processing a New Reader", "Printing `start` and then Processing a New Reader", "Processing a New Binder of a New Reader", "Processing a New Holder of a New Reader"} {
		source := read + "Create \"Hide|-s|---dden|--ing|--er\" for " + action + ".\nCreate \"Demo\" as a New Basic App.\nDemo Hides.\n"
		if _, err := NewLygerService(canonicalTestOptions()).Compile([]byte(source), "discard.l"); err == nil || !strings.Contains(err.Error(), "result") {
			t.Errorf("%s discarded a result: %v", action, err)
		}
	}
}

func TestUnusedFunctionContract(t *testing.T) {
	for _, body := range []string{"Print `oops`.", "If false, Return `unreachable`.", "Print 7.\nReturn `ok`."} {
		source := functionSource("Fail|-s|-ed|-ing|-er", "", "Text", body) + "Create \"Demo\" as a New Basic App.\nDemo Prints `ok`.\n"
		err := standaloneFunctionError(source)
		if err == nil {
			t.Errorf("accepted invalid unused body %s", body)
		}
	}
}

func TestActorOverlap(t *testing.T) {
	source := strings.Replace(identityFunction, "-ing|-er", "-ing|-", 1) + "Create \"Demo\" as a New Basic App.\nDemo Prints a New Echo of `ok`.\n"
	if _, err := NewLygerService(canonicalTestOptions()).Compile([]byte(source), "overlap.l"); err != nil {
		t.Fatal(err)
	}
}
