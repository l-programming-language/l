package Lyger

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/l-programming-language/l/lerrors"
)

func TestComposedFunctionMembers(t *testing.T) {
	const invocation = "Define \"Invoke|-s|-d|--ing|--er\" to `<DEF>KY{|Key: ~(<@Target|Callable@>)~, Inputs: ~&[<@Arguments|Atoms@>]&~|}<DEF>`."
	const private = "Create \"Invoke|-s|-d|--ing|--er\" for Forwarding a New Application."
	const composed = "Define \"Application|-s|---ve|--------ying\" as `<DEF>KY{|Key: ~(/* composed_invoke */ <@Target|Callable@>)~, Inputs: ~&[<@Arguments|Atoms@>]&~|}<DEF>`.\n" +
		"Define \"Forward|-s|-ed|-ing|-er\" to `<DEF><@Expression@><DEF>`.\n" + private
	const returned = "Define \"Finish|-es|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return /* composed_return */ <@Statement@>;~|}<DEF>`.\nCreate Function's \"Return|-s|-ed|-ing|-er\" for Processing a New Finisher."
	const program = "Create \"Words\" as a Dictionary.\n\n" +
		"    Publicly create Words's \"Mark|-s|-ed|-ing|-er\" as a Generic `mark` Function with No Inputs and No Outputs.\nPrint `called`.\n\n" +
		"    Publicly create Words's \"Echo|-es|-ed|-ing|-er\" as a Generic `echo` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nWords's Mark.\nReturn Value.\n\n" +
		"    Publicly create Words's \"Supply|--ies|--ied|-ing|--ier\" as a Generic `supply` Function with No Inputs and Outputs of `f64`.\nReturn a New Words's Echoer of 3.\n"
	for _, tc := range []struct {
		name, old, replacement, want string
		kind                         error
	}{
		{"selected", "", "", "", nil},
		{"changed", "composed_", "changed_", "", nil},
		{"renamed", "Target|Callable", "Callee|Callable", "", nil},
		{"missing return component", `Define "Finish`, `Define "Conclude`, "no Return definition", nil},
		{"missing invoke component", `Define "Forward`, `Define "Relay`, "Forward", nil},
		{"missing invocation arguments", ", Inputs: ~&[<@Arguments|Atoms@>]&~", "", "Callable", lerrors.Syntax},
		{"untyped target", "Target|Callable", "Target", "Callable and Atoms", lerrors.InvalidConfiguration},
		{"misplaced target", "Key: ~(/* composed_invoke */", "Receiver: ~(", "Callable", lerrors.Syntax},
		{"misplaced arguments", "Inputs: ~&[<@Arguments|Atoms@>]&~", "Receiver: ~&[<@Arguments|Atoms@>]&~", "Callable", lerrors.Syntax},
		{"duplicated arguments", "<@Arguments|Atoms@>", "<@Arguments|Atoms@>, <@Arguments|Atoms@>", "Callable", lerrors.Syntax},
		{"opaque wrapper", "<@Expression@>", "BOM^<@Expression@>", "Invoke", lerrors.InvalidConfiguration},
		{"grouped", "<@Expression@>", "(<@Expression@>)", "", nil},
		{"redirected", "<@Target|Callable@>", "/* <@Target|Callable@> */ mark", "Callable", lerrors.Syntax},
		{"replaced arguments", "<@Arguments|Atoms@>", "/* <@Arguments|Atoms@> */ 7", "Callable", lerrors.Syntax},
		{"public", private, "Publicly create" + private[len("Create"):], "private", lerrors.InvalidConfiguration},
		{"missing core invoke", private, "", "builtin definition Invoke is absent", lerrors.InvalidConfiguration},
		{"program invoke cannot replace missing core", private, "", "builtin definition Invoke is absent", lerrors.InvalidConfiguration},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dictionaryIndexFilesystem(t)
			core := files["builtins/eng/core.l"]
			source := string(core.Data)
			for _, line := range strings.Split(source, "\n") {
				if strings.HasPrefix(line, `Define any Function's "Return`) {
					source = strings.Replace(source, line, returned, 1)
				}
			}
			source = strings.Replace(source, invocation, composed, 1)
			if tc.old != "" {
				source = strings.ReplaceAll(source, tc.old, tc.replacement)
			}
			if tc.name == "renamed" {
				source = strings.ReplaceAll(source, "Arguments|Atoms", "Values|Atoms")
			}
			core.Data = []byte(source)
			caller := program
			if tc.name == "renamed" || strings.HasPrefix(tc.name, "program") {
				caller = invocation + "\n\n" + caller
			}
			c := NewLygerService(Options{Resources: files}).NewCompilation([]byte(caller), "members.l")
			c.Make()
			if tc.want != "" {
				_, err := c.ComposeLibrary("Words", "members")
				if err == nil || tc.kind != nil && !errors.Is(err, tc.kind) || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("expected %s, got %v", tc.want, err)
				}
				return
			}
			aml, bundle := generateTestLibrary(t, c, "Words", "members")
			for _, marker := range []string{"composed_return", "composed_invoke"} {
				if tc.name == "changed" {
					marker = strings.Replace(marker, "composed_", "changed_", 1)
				}
				if !bytes.Contains(aml, []byte(marker)) || strings.Count(generatedRustSource(bundle), marker) != 2 {
					t.Fatalf("selected composition %s missing or duplicated", marker)
				}
			}
			if !bytes.Equal(core.Data, []byte(source)) {
				t.Fatal("composition mutated selected definitions")
			}
		})
	}
}

func TestInvokeCannotBeExported(t *testing.T) {
	for declaration, actor := range map[string]string{
		`use Invoke as "Apply|--ies|--ied|-ing|--ier"`:                 "Applier",
		`use Invoker as "Application|-s|---ve|--------ying"`:           "Application",
		`define "Apply|--ies|--ied|-ing|--ier" as Invoke`:              "Applier",
		`create "Apply|--ies|--ied|-ing|--ier" for Invoking any Thing`: "Applier",
	} {
		files := dictionaryIndexFilesystem(t)
		core := files["builtins/eng/core.l"]
		core.Data = bytes.Replace(core.Data, []byte("\n\n\"Objective\""), []byte("\nPublicly "+declaration+".\n\n\"Objective\""), 1)
		c := NewLygerService(Options{Resources: files}).NewCompilation([]byte(nativeFamilyFunction+exerciseHeader+"Return a New "+actor+" of Read.\n"), "private.l")
		c.Make()
		if _, err := c.ComposeLibrary("Exercise", "private"); err == nil || !strings.Contains(err.Error(), "private Invoke") {
			t.Errorf("%s: %v", declaration, err)
		}
	}
}

func TestCheckedFunctionTarget(t *testing.T) {
	parseTestDefinition(t, "(KY){|Key: ~(<@Callee|Callable@>)~, Inputs: ~&[ <@Args|Atoms@> ]&~|}")
	const declarations = nativeFamilyFunction + "Use Reader as \"Task|-s|-like|-ing\".\n" +
		"Define \"Forward|-s|-ed|-ing|-er\" to `<DEF><@Value@><DEF>`.\n" +
		"Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}<DEF>`.\n"
	const stored = "Create \"Stored\" as a New Holder of Task.\n"
	const spaced = "Define \"Keep|-s|----ept|-ing|-er\" to `<DEF>OB{|Key : ~<@Name|Label@>~, Value: ~<@Value@>~|}<DEF>`.\n"
	const copies = "Create \"Forwarded\" as a New Forwarder of Task.\nCreate \"Spaced\" as a New Keeper of Task.\n"
	reject := func(key, source string) {
		t.Helper()
		c := compileDefinitionSource(t, source, "unchecked.l")
		if _, err := c.ComposeDefinition("Exercise"); !errors.Is(err, lerrors.TypeMismatch) || !strings.Contains(err.Error(), "Callable") {
			t.Errorf("unchecked target %s: %v", key, err)
		}
	}
	for _, key := range []string{
		"KY{|Key: ~(<@Value@>)~", "KY{|Key : ~<@Value@>~", "KY{|Key: ~<@Value|Atoms@>~",
		"KY{|Key: ~(/* mark, call */ <@Value@>)~", "KY{|Key: ~(/* ~, call */ <@Value@>)~", "KYC{|Key: ~(<@Value@>)~",
		"(KY){|Key: ~(<@Value@>)~", "K(Y){|Key: ~(<@Value@>)~", "(KYC){|Key: ~(<@Value@>)~",
	} {
		for _, target := range []string{"Task", "Read", "a New Forwarder of Task", "Stored", "Forwarded", "Spaced"} {
			source := declarations + spaced + "Define \"Relay|-s|-ed|-ing|-er\" to `<DEF>" + key + "|}<DEF>`.\n" + exerciseHeader + stored + copies + "Return a New Relayer of " + target + ".\n"
			reject(key+" "+target, source)
		}
	}
	const relay = "Define \"Relay|-s|-ed|-ing|-er\" to `<DEF>KY{|Key: ~(<@Value@>)~|}<DEF>`.\n"
	for _, storage := range []string{
		`["OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}"]`,
		"W^OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}",
		"(OB){|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}",
		"O(B){|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}",
		"(DOB){|Key: ~<@Name|Label@>~|}^E{|Statement: ~<@Value@>~|}",
		"OB{|Keys: ~&[<@Name|Label@>]&~, Values: ~&[<@Value@>]&~|}",
		"DOB{|Key: ~<@Name|Label@>~|}^E{|Statement: ~<@Value@>~|}",
		"OB{|Key: ~<@Name|Label@>~, Values: ~&[<@Value@>]&~|}",
		"OB{|Key: ~<@Name|Label@>~, Value: ~<@Value|Atoms@>~|}",
		"OB{|Key: ~<@Name|Label@>~, Values: ~&[<@Value|Atoms@>]&~|}",
		"E{|Statement: ~<@Value@>~|}",
		"KY{|Key: ~std::convert::identity~, Inputs: ~&[<@Value@>]&~|}",
	} {
		source := strings.Replace(declarations, "OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}", storage, 1) + relay + exerciseHeader + stored + "Return a New Relayer of Stored.\n"
		reject(storage, source)
	}
	source := declarations + "\n    Publicly create \"Save|-s|-d|--ing|-r\" as a Generic `save` Function with No Inputs and Outputs of `fn()->f64`.\n" + stored + "Return Stored.\n"
	testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "saved.l"), "Save", "saved", `#[path="src/saved.rs"]mod generated;fn main(){let f=generated::save();assert_eq!(f(),7.0);}`)
	for _, body := range []string{"Save as \"Saved\".\nReturn a New Relayer of Saved.", "Return a New Relayer of a New Saver.", "Return a New Relayer of a New `mine` Saver."} {
		reject(body, relay+"\n"+source+exerciseHeader+body+"\n")
	}
	const apply = "\n    Publicly create \"Apply|--ies|--ied|-ing|--ier\" as a Generic `apply` Function with Inputs of \"Job\" as `fn()->f64` and Outputs of `f64`.\n"
	const call = "Return a New Applier of Task.\n"
	reject("native parameter", declarations+relay+apply+"Return a New Relayer of Job.\n"+exerciseHeader+call)
	fixed := func(key string) string {
		return strings.Replace(relay, "(<@Value@>)", key, 1)
	}
	invoke := strings.Replace(apply, "Job", "job", 1) + "Return a New Relayer.\n"
	for _, key := range []string{"job", "(job)", "r#job", "( /* mark */ (job))", "job::<f64>", "job /* :: */", "job /* ~, call */"} {
		reject(key, declarations+fixed(key)+invoke+exerciseHeader+call)
	}
	for key, input := range map[string]string{"K": "K", "e\u0301": "é"} {
		reject(key, declarations+fixed(key)+strings.Replace(invoke, "job", input, 1)+exerciseHeader+call)
	}
	reject("local", declarations+fixed("stored")+exerciseHeader+stored+"Return a New Relayer.\n")
	for _, label := range []string{"Key: ~job~", "Keys: ~&[r#job]&~", "Key: ~mut job~", "Key: ~job /* local */~"} {
		holder := strings.Replace(declarations, "Key: ~<@Name|Label@>~", label, 1)
		reject(label, holder+fixed("job")+exerciseHeader+"Hold Task.\nReturn a New Relayer.\n")
	}
	reject("temporary", source+"\n"+fixed("__l_nested_0")+exerciseHeader+"Save as \"Saved\".\nReturn a New Relayer.\n")
	reject("process", fixed("__l_nested_0")+typedProcessSource("fn()->f64", "Inputs of \"payload\" as `fn()->f64`", "Returning a New Relayer"))
	const job = "\n    Publicly create \"Supply|--ies|--ied|-ing|--ier\" as a Generic `job` Function with No Inputs and Outputs of `f64`.\nReturn 17.\n\n"
	holder := func(label string) string { return strings.Replace(declarations, "<@Name|Label@>", label, 1) }
	const body = "Return a New Relayer.\n"
	const perform = "Create \"Perform|-s|-ed|-ing|-er\" for Processing any Process.\n"
	reject("Process", holder("job")+perform+fixed("job")+exerciseHeader+"Perform a New Process for Holding Task.\n"+body)
	for _, label := range []string{"<@Label|Type@>", "job @ <@Label|Type@>"} {
		reject(label, holder(label)+fixed("job")+exerciseHeader+"Hold `job` and Task.\n"+body)
	}
	const seed = "Supply as \"Seed\".\n"
	option := strings.Replace(exerciseHeader, "No Inputs", "Inputs of \"value\" as `Option<fn()->f64>`", 1)
	for _, key := range []string{"Some(job)", "job", "job @ Some(_)"} {
		pattern := strings.Replace(processPatternSource, "Some(<@Payload|Label@>)", key, 1)
		reject(key, fixed("job")+pattern+"\n"+option+
			"Dispatch Value, a New Payloadcase using a New Process for Returning a New Relayer, and a New Vacancy using a New Process for Returning 9.\n")
	}
	const choice = "E{|Statement: ~Some(job)~|}"
	const match = "BOG^GI{|Key: ~<@Value@>~|}^(" + choice + "*<@Hit@>*E{|Statement: ~None~|}*<@Miss@>)"
	detached := strings.Replace(match, choice, "<@Choice@>", 1)
	const loopMatch = "BOP^X{|Iterable: ~<@Value@>~, Key: ~item~, RangeArity: ~1~|}^W^BOG^GI{|Key: ~item~|}^(" + choice + "*<@Hit@>*E{|Statement: ~None~|}*<@Miss@>)"
	for _, guard := range []string{
		match, strings.Replace(match, "^(E", "^(GE^E", 1), strings.Replace(match, "^(E", "^(GE{|Key: ~Evaluate~|}^E", 1),
		detached, strings.Replace(detached, "None", "/*(*/None", 1), `["` + detached + `"]`, loopMatch,
		strings.Replace(match, choice, "GE^<@Choice@>", 1),
		strings.Replace(match, choice, "GE{|Key: ~Evaluate~|}^<@Choice@>", 1),
		"BOP^X^(OG{|Key: ~Some(job)~, Value: ~<@Value@>~|}*<@Hit@>)",
		"BOP^X^(DOG{|Key: ~Some(job)~|}^E{|Statement: ~<@Value@>~|}*<@Hit@>)",
	} {
		hasMiss := strings.Contains(guard, "<@Miss@>")
		source := "Define \"Dispatch|-es|-ed|-ing|-er\" to `<DEF>" + guard + "<DEF>`.\n" + option + seed + "Dispatch Value and a New Process for Returning a New Relayer"
		if strings.Contains(guard, "<@Choice@>") {
			source = "Define \"Choice|-s|-like|-ing\" as `<DEF>" + choice + "<DEF>`.\n" + strings.Replace(source, "Dispatch Value and", "Dispatch Value, a New Choice, and", 1)
		}
		if hasMiss {
			source += " and a New Process for Returning 9"
		}
		source += ".\nReturn 9.\n"
		if guard == loopMatch {
			source = strings.Replace(source, "Option<fn()->f64>", "Vec<Option<fn()->f64>>", 1)
		}
		for _, key := range []string{"job", "(r#job)"} {
			reject(guard, job+fixed(key)+source)
		}
		if guard == loopMatch {
			example := job + fixed("self::job") + source
			if _, err := compileDefinitionSource(t, strings.TrimSuffix(example, "Return 9.\n"), "partial.l").ComposeDefinition("Exercise"); err == nil || !strings.Contains(err.Error(), "does not return") {
				t.Errorf("empty iteration: %v", err)
			}
			testNativeDefinitionLibrary(t, compileDefinitionSource(t, example, "loop.l"), "Exercise", "target", `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(vec![Some(||7.0)]),17.0);assert_eq!(generated::exercise(vec![]),9.0);}`)
			continue
		}
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, job+fixed("self::job")+source, "match.l"), "Exercise", "target", `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(Some(||7.0)),17.0);assert_eq!(generated::exercise(None),9.0);}`)
		if hasMiss {
			sibling := strings.Replace(source, "a New Relayer and a New Process for Returning 9", "9 and a New Process for Returning a New Relayer", 1)
			testNativeDefinitionLibrary(t, compileDefinitionSource(t, job+fixed("job")+sibling, "sibling.l"), "Exercise", "target", `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(Some(||7.0)),9.0);assert_eq!(generated::exercise(None),17.0);}`)
		}
	}
	const pair = "X{|Iterable: ~<@Rows@>~, Key: ~job~, Index: ~i~, RangeArity: ~2~|}"
	traverse := func(loop string) string {
		header := strings.Replace(exerciseHeader, "No Inputs", "Inputs of \"rows\" as `Vec<(usize,fn()->f64)>`", 1)
		return "Define \"Traverse|-s|-d|--ing|-r\" to `<DEF>BOP^" + loop + "^(<@Body@>)<DEF>`.\n" + header
	}
	for _, loop := range []string{pair, "CX{|Iterable: ~<@Rows@>~, Key: ~job~, RangeArity: ~1~|}"} {
		reject(loop, fixed("job")+traverse(loop)+"Traverse Rows and a New Process for Returning a New Relayer.\nReturn 9.\n")
	}
	for _, selected := range []string{"Supplier", "Relayer"} {
		source := job + fixed("self::job") + traverse(pair) + "Supply as \"Seed\".\nTraverse Rows and a New Process for Returning a New " + selected + ".\nReturn 9.\n"
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "loop.l"), "Exercise", "target", `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(vec![(0,||7.0)]),17.0);}`)
	}
	const main = `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(),17.0);}`
	for _, name := range []string{"drop", "r#drop", "(r#drop)"} {
		for _, nested := range []string{"", "a New Holder of "} {
			t.Run(name+nested, func(t *testing.T) {
				source := declarations + fixed(name+"~, Inputs: ~&[0_u8]&") + exerciseHeader + "Create \"Drop\" as " + nested + "a New Relayer.\nReturn 17.\n"
				testNativeDefinitionLibrary(t, compileDefinitionSource(t, source, "initializer.l"), "Exercise", "target", main)
			})
		}
	}
	for _, program := range []string{
		declarations + job + fixed("job") + strings.Replace(apply, "Job", "job", 1) + "Return 7.\n" + exerciseHeader + "Supply as \"Seed\".\nReturn a New Relayer.\n",
		declarations + job + fixed("self::job") + invoke + exerciseHeader + "Supply as \"Seed\".\n" + call,
		declarations + fixed("drop~, Inputs: ~&[0_u8]&") + exerciseHeader + "If false, Create \"Drop\" as a New Holder of Task, else Relay.\nReturn 17.\n",
		strings.Replace(declarations, "<@Name|Label@>", "job", 1) + job + exerciseHeader + "Hold Task.\nReturn a New Supplier.\n",
	} {
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, program, "target.l"), "Exercise", "target", main)
	}
	reject("type", nativeFamilyFunction+strings.Replace(relay, "<@Value@>", "<@Value|Type@>", 1)+exerciseHeader+"Read as \"Seed\".\nReturn a New Relayer of `read`.\n")
	for _, key := range []string{
		`["(KY){|Key: ~(<@Value|Type@>)~|}"]`, `K(YC){|Key: ~<@Value|Type@>~|}`,
		`KY{|Func{Key: <@Value|Type@>}Func|}`, `BOM^KY{|Func{Key: <@Value|Type@>}Func|}`,
		`<@Form|Type@>{|Key: ~<@Value|Type@>~|}`, `KY{|<@Field|Type@>: ~<@Value|Type@>~|}`,
		`KY{|Inputs: ~&[]&~, K/*|a b|*\ey: ~<@Value|Type@>~|}`,
		`KY{|K/*|marker|*\ey: ~<@Value|Type@>~|}`, `<@Value|Type@>`,
	} {
		values := map[string]DefinitionArgument{"Value": {Kind: "Text", Text: "read"}, "Field": {Kind: "Text", Text: "Key"}, "Form": {Kind: "Text", Text: "KY"}}
		if _, err := parseTestDefinition(t, key).Instantiate(values); !errors.Is(err, lerrors.TypeMismatch) {
			t.Errorf("unchecked call %s: %v", key, err)
		}
	}
}

func TestNestedEntrySelectsInvoke(t *testing.T) {
	source, err := os.ReadFile("test/classes/recursive.l")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ variant, old, replacement, want string }{
		{"selected", "<@Target|Callable@>", "/* entry */ <@Callee|Callable@>", ""},
		{"missing", "Invoke|-s", "Apply|--ies", "Invoke"},
		{"public", `    Define "Invoke`, `Define "Invoke`, "private"},
		{"input", "No Inputs", "Inputs of \"Value\" as `f64`", "main"},
		{"output", "No Outputs", "Outputs of `f64`", "main"},
	} {
		t.Run(tc.variant, func(t *testing.T) {
			files := dictionaryIndexFilesystem(t)
			core := files["builtins/eng/core.l"]
			core.Data = bytes.Replace(core.Data, []byte(tc.old), []byte(tc.replacement), 1)
			c := NewLygerService(Options{Resources: files}).NewCompilation(source, "recursive.l")
			c.Make()
			if tc.want != "" {
				if c.Error == nil || !strings.Contains(c.Error.Error(), tc.want) {
					t.Fatalf("invalid nested entry: %v", c.Error)
				}
				return
			}
			if c.Error != nil || bytes.Count(c.ASMBytes, []byte("BOM^KY{|Key: ~(/* entry */ outer::middle::leaf::main::main)~")) != 1 {
				t.Fatalf("missing selected tail call: %v\n%s", c.Error, c.ASMBytes)
			}
		})
	}
}
