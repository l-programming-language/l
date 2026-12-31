package Lyger

import (
	"errors"
	"strings"
	"testing"

	"github.com/l-programming-language/l/lerrors"
)

const alternateConstructor = "Define \"Alternate|-s|-ive|--ing\" as `<DEF>" + functionDeclaration + "<DEF>`.\n"

func TestExitPreservesSelectedOperation(t *testing.T) {
	const member = "Define any Alternate's \"End|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return -(<@Value|Results@>);~|}<DEF>`.\n"
	const free = "Define \"End|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return <@Value|Results@>;~|}<DEF>`.\n"
	for _, order := range []struct{ before, after string }{{member, ""}, {free + "\n" + nativeFamilyFunction, member}} {
		for _, tc := range []struct{ action, body, want string }{
			{"Function's Returning", "Function's Return 7.", "7.0"},
			{"Function's Returning", "Finish 7.\nEnd 9.", "7.0"}, {"Function's Returning", "Finish 7.", "7.0"},
			{"Processing a New Function's Returner of", "Finish 7.", "7.0"}, {"Function's Returning", "End 7.", "-7.0"},
		} {
			for kind, declaration := range map[string]string{"generic": exerciseHeader + tc.body + "\n", "ordinary": functionSource("Exercise|-s|-d|--ing|-r", "", "Number", tc.body)} {
				t.Run(kind+"/"+tc.action+"/"+tc.body, func(t *testing.T) {
					source := alternateConstructor + order.before + "\nCreate \"Finish|-es|-ed|-ing|-er\" for " + tc.action + " any Number.\n\n" + strings.Replace(declaration, "Function", "Alternate", 1) + "\n" + order.after
					c := compileDefinitionSource(t, source, "exit.l")
					if testExportedRecord(t, c, "Exercise").function.Body[0].Kind != instructionReturn {
						t.Error("selected exit left a continuing path")
					}
					testNativeDefinitionLibrary(t, c, "Exercise", "exit", `#[path="src/exit.rs"]mod generated;fn main(){assert_eq!(generated::exercise(),`+tc.want+`);}`)
				})
			}
		}
	}
}

func TestConditionalExit(t *testing.T) {
	for _, def := range []string{
		"Create Alternate's \"Return|-s|-ed|-ing|-er\" for Function's Returning any Number.",
		"Use Function's Return as Alternate's \"Return|-s|-ed|-ing|-er\".",
		"Define any Alternate's \"Return|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return <@Value|Results@>;~|}<DEF>`.",
	} {
		source := alternateConstructor + "If false, " + def + "\n" + strings.Replace(exerciseHeader, "Function", "Alternate", 1) + "Return 7.\n"
		c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
		if !errors.Is(c.Error, lerrors.InvalidInput) || !strings.Contains(c.Error.Error(), "not definitely assigned") {
			t.Errorf("conditional exit %s: %v", def, c.Error)
		}
	}
}

func TestRecursiveReturnRejectsUnresolvedMember(t *testing.T) {
	source := alternateConstructor +
		"Create \"Repeat|-s|-ed|-ing|-er\" for Repeating any Number.\nCreate Alternate's \"Return|-s|-ed|-ing|-er\" for Repeating any Number.\n\n" +
		"    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic `choose` Alternate with No Inputs and Outputs of `f64`.\nReturn 7.\n"
	c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
	if !errors.Is(c.Error, lerrors.UnresolvedReference) || !strings.Contains(c.Error.Error(), "Repeat") {
		t.Fatalf("recursive Return member must remain unresolved: %v", c.Error)
	}
}

func TestFunctionActorKeepsCallerLive(t *testing.T) {
	source := "Define \"Mark|-s|-ed|-ing|-er\" to `<DEF>MOB{|Key: ~_~|}^KY{|Key: ~crate::mark~|}<DEF>`.\n\n" +
		"    Publicly create \"Finish|-es|-ed|-ing|-er\" as a Generic `finish` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nReturn Value.\n\n" +
		"Create \"Forward|-s|-ed|-ing|-er\" for Processing a New Process for Creating \"Finished\" as a New Finisher of any Number.\n\n" +
		"    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic `choose` Function with No Inputs and Outputs of `f64`.\nForward 7.\nMark.\nReturn 42.\n"
	c := compileDefinitionSource(t, source, "function-actor-boundary.l")
	rec := testExportedRecord(t, c, "Choose")
	planner := &orchestrationPlanner{semantics: c.Semantics}
	planned, _, err := planner.instructions(rec.function.Body, newOrchestrationFlow())
	if err != nil || rec.function.Body[0].Kind != instructionCall || len(planned) != 3 || !planned[0].ReachesNext {
		t.Fatalf("Function actor terminated its caller: %+v, %v", planned, err)
	}
	testNativeDefinitionLibrary(t, c, "Choose", "function_actor", `use std::sync::atomic::{AtomicUsize,Ordering}; static MARKS:AtomicUsize=AtomicUsize::new(0); pub fn mark(){MARKS.fetch_add(1,Ordering::SeqCst);} #[path="src/function_actor.rs"] mod generated; fn main(){assert_eq!(generated::choose(),42.0);assert_eq!(MARKS.load(Ordering::SeqCst),1);}`)
}

func TestCompatibleOwnedReturn(t *testing.T) {
	source := "    Publicly create \"Own|-s|-ed|-ing|-er\" as a Generic `owner` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nPublicly create \"Finish|-es|-ed|-ing|-er\" for Returning any Number.\nReturn Value.\n\n" +
		"    Publicly create \"Respond|-s|-ed|-ing|-er\" as a Generic `other` Function with No Inputs and Outputs of `f64`.\nFinish 7.\n"
	for _, program := range []string{source, alternateConstructor + "\n" + strings.NewReplacer("Generic `owner` Function", "Generic `owner` Alternate", "for Returning", "for Function's Returning", "Return Value.", "Function's Return Value.").Replace(source)} {
		c := compileDefinitionSource(t, program, "compatible-owned-return.l")
		testNativeDefinitionLibrary(t, c, "Respond", "compatible_return", `#[path="src/compatible_return.rs"] mod generated; fn main(){assert_eq!(generated::other(),7.0);}`)
	}
}

func TestExactSourceFormals(t *testing.T) {
	for name, test := range map[string]struct{ source, call string }{
		"two declarations":  {"Create \"ReturnText|-s|-ed|-ing|-er\" for Function's Returning any Text and then Create \"ReturnNumber|-s|-ed|-ing|-er\" for Function's Returning any Number.\n\n    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic `choose` Function with No Inputs and Outputs of `f64`.\nReturnNumber 7.\n", "generated::choose()"},
		"header and action": {"    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic `choose` Function with Inputs of \"value\" as `f64` and Outputs of `f64` and then Create \"Finish|-es|-ed|-ing|-er\" for Function's Returning any Number.\nFinish Value.\n", "generated::choose(7.0)"},
	} {
		t.Run(name, func(t *testing.T) {
			c := compileDefinitionSource(t, test.source, "exact-source-formals.l")
			composeTestDefinition(t, c, "Choose")
			testNativeDefinitionLibrary(t, c, "Choose", "source_formals", `#[path="src/source_formals.rs"] mod generated; fn main(){assert_eq!(`+test.call+`,7.0);}`)
		})
	}
}

func TestNativeActionRejectsForeignReturn(t *testing.T) {
	const shared = "Use Function's Return as Alternate's \"Return|-s|-ed|-ing|-er\".\n"
	for _, test := range []struct{ name, returned, input, wrapper, caller string }{
		{"distinct Return", "Define any Alternate's \"Return|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return <@Statement|Results@>;~|}<DEF>`.\n", "Thing", "", "Finish"},
		{"delegated", "Create Alternate's \"Return|-s|-ed|-ing|-er\" for Function's Returning any Number.\n", "Number", "", "Finish"},
		{"shared Return alias", shared, "Thing", "", "Finish"},
		{"actor", shared, "Number", "Create \"Forward|-s|-ed|-ing|-er\" for Processing a New Finisher of any Number.\n\n", "Forward"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := alternateConstructor + test.returned + "\n" +
				"    Publicly create \"Own|-s|-ed|-ing|-er\" as a Generic Alternate with Inputs of \"value\" as `f64` and Outputs of `f64`.\nPublicly create \"Finish|-es|-ed|-ing|-er\" for Returning any " + test.input + ".\nReturn Value.\n\n" + test.wrapper +
				"    Publicly create \"Respond|-s|-ed|-ing|-er\" as a Generic Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\n" + test.caller + " Value.\n"
			c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
			if !errors.Is(c.Error, lerrors.TypeMismatch) || !strings.Contains(c.Error.Error(), "Return belongs to a different Function constructor contract") {
				t.Fatalf("foreign authored Return was rebound: %v", c.Error)
			}
		})
	}
}

func TestComposedReturnDelegation(t *testing.T) {
	for name, delegate := range map[string]string{"direct": "Function's Returning", "source helper": "Finishing"} {
		t.Run(name, func(t *testing.T) {
			source := alternateConstructor +
				"Define \"Witness|-es|-like|-ing\" as `<DEF>KY{|Key: ~crate::selected~, Inputs: ~&[<@Value@>]&~|}<DEF>`.\n" +
				"Create \"Finish|-es|-ed|-ing|-er\" for Function's Returning any Number.\n" +
				"Create Alternate's \"Return|-s|-ed|-ing|-er\" for " + delegate + " a New Witness of any Number.\n\n" +
				"    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic `choose` Alternate with No Inputs and Outputs of `f64`.\nReturn 7.\n"
			c := compileDefinitionSource(t, source, "composed-return-delegation.l")
			composeTestDefinition(t, c, "Choose")
			testNativeDefinitionLibrary(t, c, "Choose", "return_delegation", `use std::sync::atomic::{AtomicUsize,Ordering}; static RETURNS:AtomicUsize=AtomicUsize::new(0); pub fn selected(value:f64)->f64{RETURNS.fetch_add(1,Ordering::SeqCst);value} #[path="src/return_delegation.rs"] mod generated; fn main(){assert_eq!(generated::choose(),7.0);assert_eq!(RETURNS.load(Ordering::SeqCst),1);}`)
		})
	}
}

func TestFunctionInvocationUsesEnclosingReturnComposition(t *testing.T) {
	source := alternateConstructor +
		"Define any Alternate's \"End|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return /* callee */ <@Statement|Results@>;~|}<DEF>`.\n\n" +
		"    Publicly create \"Finish|-es|-ed|-ing|-er\" as a Generic `supply` Alternate with Inputs of \"value\" as `f64` and Outputs of `f64`.\nEnd Value.\n\n" +
		"    Publicly create \"Call|-s|-ed|-ing|-er\" as a Generic `caller` Function with No Inputs and Outputs of `f64`.\nReturn a New Finisher of 7.\n"
	c := compileDefinitionSource(t, source, "enclosing-return.l")
	caller := composeTestDefinition(t, c, "Call")
	if !strings.Contains(caller.Expression, "KY{|Key: ~(supply)~") || !strings.Contains(caller.Expression, "return ") || strings.Contains(caller.Expression, "/* callee */") {
		t.Fatalf("callee Return replaced its caller's Return: %s", caller.Expression)
	}
	testNativeDefinitionLibrary(t, c, "Call", "enclosing_return", `#[path="src/enclosing_return.rs"]mod generated;fn main(){assert_eq!(generated::caller(),7.0);}`)
}
