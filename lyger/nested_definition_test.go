package Lyger

import (
	nativetest "github.com/l-programming-language/l/internal/testsupport/native"
	"path/filepath"
	"strings"
	"testing"
)

func TestNestedDefinitionOperands(t *testing.T) {
	source := "Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}<DEF>`.\n" +
		"Define \"Count|-s|-ed|-ing|-er\" to `<DEF>MOB{|Key: ~<@Name|Label@>~|}^KY{|Key: ~fetch_add~, Receiver: ~<@Value@>~, Inputs: ~&[1, std::sync::atomic::Ordering::SeqCst]&~|}<DEF>`.\n\n" +
		"    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic Function with Inputs of \"value\" as `&std::sync::atomic::AtomicUsize` and Outputs of `usize`.\nReturn a New Counter of Value.\n\n" +
		"Use Echo as \"Relay|-s|-ed|-ing|-er\".\n\n" +
		"    Publicly create \"Calculate|-s|-d|--ing|-r\" as a Generic `result` Function with Inputs of \"__l_nested_0\" as `&std::sync::atomic::AtomicUsize` and Outputs of `usize`.\nCreate \"Previous\" as a New Holder of a New Relayer of __l_nested_0.\nReturn a New Holder of a New Relayer of __l_nested_0.\n"
	c := compileDefinitionSource(t, source, "nested.l")
	definition := composeTestDefinition(t, c, "Calculate")
	line := strings.Count(source[:strings.Index(source, "Return a New Holder")], "\n") + 1
	provenance := false
	for _, binding := range definition.Bindings {
		for _, span := range binding.Sources {
			provenance = provenance || span.Path == "nested.l" && span.Start.Line == line
		}
	}
	if !provenance {
		t.Fatal("nested result lost its use-site source span")
	}
	testNativeDefinitionLibrary(t, c, "Calculate", "nested", `#[path="src/nested.rs"] mod generated; fn main(){let value=std::sync::atomic::AtomicUsize::new(7);assert_eq!(generated::result(&value),8);assert_eq!(value.load(std::sync::atomic::Ordering::SeqCst),9);}`)
}

func TestNestedExplicitNames(t *testing.T) {
	const echo = "    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic `echo` Function with Inputs of \"Value\" as `f64` and Outputs of `f64`.\nReturn Value.\n"
	const header = "    Publicly create \"Exercise|-s|-d|--ing|--er\" as a Generic `exercise` Function with Inputs of \"value\" as `f64` and Outputs of `f64` and `f64`.\n"
	for _, name := range []string{"__l_nested_0", "echo", "value", "r#value", "other"} {
		t.Run(name, func(t *testing.T) {
			call := "a New `" + name + "` Echoer of "
			body := "Echo 1 as \"First\".\nEcho " + call + "2 as \"Second\".\n" +
				"Define \"Other\" as " + call + "First.\nDefine \"Later\" as " + call + "2.\nReturn Other and Value.\n"
			testNativeDefinitionLibrary(t, compileDefinitionSource(t, echo+"\n"+header+body, "named.l"), "Exercise", "named", `#[path="src/named.rs"]mod generated;fn main(){assert_eq!(generated::exercise(42.0),(1.0,42.0));}`)
		})
	}
	for _, names := range []struct{ input, local, label string }{
		{"r#value", "Value", ""}, {"__l_name_5f", "_", ""},
		{"K", "Other", "`K` "}, {"K", "Other", "`K` "}, {"é", "Other", "`e\u0301` "},
	} {
		input, local := names.input, names.local
		t.Run(input, func(t *testing.T) {
			source := echo + "\n" + strings.Replace(header, "\"value\"", "\""+input+"\"", 1) + "Define \"" + local + "\" as a New " + names.label + "Echoer of 2.\nReturn " + local + " and " + input + ".\n"
			testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "named.l"), "Exercise", "named", `#[path="src/named.rs"]mod generated;fn main(){assert_eq!(generated::exercise(42.0),(2.0,42.0));}`)
		})
	}
}

func TestNamedActorResults(t *testing.T) {
	source := identityFunction + functionSource("Select|-s|-ed|-ing|-or", "", "Echo", "Return Echo.") +
		functionSource("Apply|--ies|--ied|-ing|--ier", `"Replay|-s|-ed|-ing|-er" as Echo and "Message" as Text`, "Text", "Return a New Replayer of Message.") +
		functionSource("Exercise|-s|-d|--ing|--er", `"Value" as Text`, "Text",
			"Echo a New `unique` Echoer of Value as \"Other\".\nReturn a New Applier of a New `nested` Selector and Other.")
	testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "typed.l"), "Exercise", "typed", `#[path="src/typed.rs"]mod generated;fn main(){let text=String::from("value");assert_eq!(generated::exercise(&text).as_ptr(),text.as_ptr());}`)
}

func TestDefinitionChildAndSiblingGrouping(t *testing.T) {
	for source, want := range map[string]string{
		"W^((BOD^E*MOB^KY)*BOD^E)":              "W^(BOD^E*MOB^KY*BOD^E)",
		"(MOB^KY*BOD^E)":                        "MOB^KY*BOD^E",
		"W^(MOB^KY*(OB*BOD^E))":                 "W^(MOB^KY*OB*BOD^E)",
		"GI^(E*W^(MOB^KY*OB)*E*W^BOD^E)":        "GI^(E*W^(MOB^KY*OB)*E*W^BOD^E)",
		"W^((MOB^KY*OB))":                       "W^(MOB^KY*OB)",
		"W^(MOB{|Key: ~value~|}^KY*(OB*BOD^E))": "W^(MOB{|Key: ~value~|}^KY*OB*BOD^E)",
	} {
		got, _, err := normalizeDefinitionGroups(source)
		if err != nil || got != want {
			t.Fatalf("grouping %q: got %q, want %q: %v", source, got, want, err)
		}
	}
}

func testNativeDefinitionLibrary(t *testing.T, c *Compilation, name, filename, observer string) {
	t.Helper()
	checkNativeLibrary(t, c, name, filename, observer, "")
}

func checkNativeLibrary(t *testing.T, c *Compilation, name, filename, observer, rejection string) {
	t.Helper()
	_, bundle := generateTestLibrary(t, c, name, filename)
	files := make(map[string][]byte)
	for index, name := range bundle.MapArrays[0] {
		files[strings.TrimPrefix(name, "/")] = bundle.ByteArrays[0][index]
	}
	files["observe.rs"] = []byte(observer)
	directory := nativetest.Materialize(t, files)
	tools := nativetest.Toolchain(t)
	binary := filepath.Join(directory, "observe")
	_, diagnostic, err := nativetest.BuildPrerequisite.Run(t, tools.Rustc, directory, nativetest.CleanEnvironment(tools.Rustc), "--edition=2024", "observe.rs", "-o", binary)
	if rejection != "" {
		if err == nil || !strings.Contains(string(diagnostic), rejection) {
			t.Fatalf("expected native rejection %q: %v: %s", rejection, err, diagnostic)
		}
		return
	}
	if err != nil {
		t.Fatalf("native nested composition: %v: %s", err, diagnostic)
	}
	if _, diagnostic, err = nativetest.RuntimeExecution.Run(t, binary, directory, nil); err != nil {
		t.Fatalf("nested result: %v: %s", err, diagnostic)
	}
}
