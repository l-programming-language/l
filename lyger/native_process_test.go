package Lyger

import (
	"strings"
	"testing"
)

const processPatternSource = "Define \"Dispatch|-es|-ed|-ing|-er\" to `<DEF>BOG^GI{|Key: ~<@Value@>~|}^(<@Payloadcase@>*<@Vacancy@>)<DEF>`.\n" +
	"Define \"Payloadcase|-s|-like|-ing\" as `<DEF>E{|Statement: ~Some(<@Payload|Label@>)~|}*(<@Body@>)<DEF>`.\n" +
	"Define \"Vacancy|--ies|---t|----ting\" as `<DEF>E{|Statement: ~None~|}*(<@Body@>)<DEF>`.\n"

func typedProcessSource(nativeType, signature, body string) string {
	if signature != "" {
		signature = " with " + signature
	}
	return processPatternSource +
		"Define \"Fallback|-s|-like|-ing\" as `<DEF>KY{|Key: ~crate::fallback~|}<DEF>`.\n\n" +
		"    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with Inputs of \"value\" as `Option<" + nativeType + ">` and Outputs of `" + nativeType + "`.\n" +
		"Dispatch Value, a New Payloadcase using a New Process" + signature + " for " + body + ", and a New Vacancy using a New Process for Returning a New Fallback.\n"
}

func TestTypedProcessInputComposition(t *testing.T) {
	source := typedProcessSource("String", "Inputs of \"payload\" as `String`", "Returning Payload")
	for _, body := range []string{"(<@Body@>)", "<@Body@>", "((<@Body@>))", "(((<@Body|Syllable@>)))"} {
		t.Run(body, func(t *testing.T) {
			c := compileDefinitionSource(t, strings.ReplaceAll(source, "(<@Body@>)", body), "typed-process.l")
			if generated := generatedDefinitionSource(t, c, "Exercise"); !strings.Contains(generated, ": String;") {
				t.Fatalf("Process input annotation disappeared: %s", generated)
			}
			testNativeDefinitionLibrary(t, c, "Exercise", "typed_process", `pub fn fallback()->String{String::new()}#[path="src/typed_process.rs"]mod generated;fn main(){assert_eq!(generated::exercise(Some(String::from("selected"))),"selected");assert_eq!(generated::exercise(None),"");}`)
		})
	}
}

func TestTypedProcessInputMovesOnlySelectedPayload(t *testing.T) {
	source := typedProcessSource("crate::Probe", "Inputs of \"payload\" as `crate::Probe`", "Returning Payload")
	c := compileDefinitionSource(t, source, "process-ownership.l")
	testNativeDefinitionLibrary(t, c, "Exercise", "process_ownership", `
use std::sync::atomic::{AtomicUsize,Ordering};
static DROPS:AtomicUsize=AtomicUsize::new(0);static FALLBACKS:AtomicUsize=AtomicUsize::new(0);
pub struct Probe(&'static str);impl Drop for Probe{fn drop(&mut self){DROPS.fetch_add(1,Ordering::SeqCst);}}
pub fn fallback()->Probe{FALLBACKS.fetch_add(1,Ordering::SeqCst);Probe("fallback")}
#[path="src/process_ownership.rs"]mod generated;
fn main(){let selected=generated::exercise(Some(Probe("payload")));assert_eq!(selected.0,"payload");assert_eq!(FALLBACKS.load(Ordering::SeqCst),0);assert_eq!(DROPS.load(Ordering::SeqCst),0);drop(selected);assert_eq!(DROPS.load(Ordering::SeqCst),1);let vacant=generated::exercise(None);assert_eq!(vacant.0,"fallback");assert_eq!(FALLBACKS.load(Ordering::SeqCst),1);drop(vacant);assert_eq!(DROPS.load(Ordering::SeqCst),2);}`)
}

func TestTypedProcessInputRejectsMismatchedNativeType(t *testing.T) {
	source := typedProcessSource("String", "Inputs of \"payload\" as `f64`", "Returning Payload")
	requireProcessNativeRejection(t, source, "expected `f64`, found `String`")
}

func TestTypedProcessInputRejectsDoubleMove(t *testing.T) {
	source := "Define \"Consume|-s|-d|--ing|--er\" to `<DEF>MOB{|Key: ~_~|}^KY{|Key: ~crate::consume~, Inputs: ~&[<@Value@>]&~|}<DEF>`.\n" + typedProcessSource("String", "Inputs of \"payload\" as `String`", "Consuming Payload and then Returning Payload")
	requireProcessNativeRejection(t, source, "use of moved value")
}

func requireProcessNativeRejection(t *testing.T, source, diagnosticFragment string) {
	t.Helper()
	c := compileDefinitionSource(t, source, "process-input.l")
	checkNativeLibrary(t, c, "Exercise", "process_input", `pub fn fallback()->String{String::new()}pub fn consume(_:String){}#[path="src/process_input.rs"]mod generated;fn main(){let _=generated::exercise(None);}`, diagnosticFragment)
}

func TestNativeMatchRequiresEveryReturn(t *testing.T) {
	source := typedProcessSource("String", "Inputs of \"payload\" as `String`", "Returning Payload")
	source = strings.Replace(source, "Returning a New Fallback", "Printing `empty`", 1)
	if _, err := compileDefinitionSource(t, source, "partial.l").ComposeDefinition("Exercise"); err == nil || !strings.Contains(err.Error(), "does not return") {
		t.Fatalf("missing branch return: %v", err)
	}
}

func TestStructuredProcessBindingArity(t *testing.T) {
	for _, tc := range []struct{ name, signature, body, diagnostic string }{
		{"missing", "", "Returning a New Fallback", "missing argument for Body"},
		{"extra", "Inputs of \"payload\" as `String` and \"extra\" as `String`", "Returning Payload", "structured body provides 2 inputs for 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewLygerService(canonicalTestOptions()).NewCompilation([]byte(typedProcessSource("String", tc.signature, tc.body)), "process-arity.l")
			c.Make()
			err := c.Error
			if err == nil {
				_, err = c.ComposeLibrary("Exercise", "process_arity")
			}
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("invalid Process binding accepted or wrong diagnostic: %v", err)
			}
		})
	}
}

func TestNativeMatchBranchLabels(t *testing.T) {
	source := "Define \"Relay|-s|-ed|-ing|-er\" to `<DEF>KY{|Key: ~drop~, Inputs: ~&[0_u8]&~|}<DEF>`.\n" +
		"Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~drop~, Value: ~<@Value@>~|}<DEF>`.\n" +
		"Define \"Dispatch|-es|-ed|-ing|-er\" to `<DEF>BOG^GI{|Key: ~<@Value@>~|}^(E{|Statement: ~Some(job)~|}*<@Hit@>*E{|Statement: ~None~|}*<@Miss@>)<DEF>`.\n" +
		strings.Replace(exerciseHeader, "No Inputs", "Inputs of \"value\" as `Option<f64>`", 1) +
		"Dispatch Value, a New Process for Holding 7, and a New Process for Relaying.\nRelay.\nReturn 9.\n"
	testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "branches.l"), "Exercise", "arms", `#[path="src/arms.rs"]mod generated;fn main(){for v in [Some(7.0),None]{assert_eq!(generated::exercise(v),9.0);}}`)
}
