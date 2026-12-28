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
	const original = "Define any Function's \"Return|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return <@Statement@>;~|}<DEF>`."
	const returned = "Define \"Finish|-es|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return /* composed_return */ <@Statement@>;~|}<DEF>`.\nCreate Function's \"Return|-s|-ed|-ing|-er\" for Processing a New Finisher."
	const program = "Create \"Invoke|-s|-d|--ing|--er\" for Printing any Text.\nCreate \"Words\" as a Dictionary.\n\n" +
		"    Publicly create Words's \"Mark|-s|-ed|-ing|-er\" as a Generic `mark` Function with No Inputs and No Outputs.\nPrint `called`.\n\n" +
		"    Publicly create Words's \"Echo|-es|-ed|-ing|-er\" as a Generic `echo` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nWords's Mark.\nReturn Value.\n\n" +
		"    Publicly create Words's \"Supply|--ies|--ied|-ing|--ier\" as a Generic `supply` Function with No Inputs and Outputs of `f64`.\nReturn a New Words's Echoer of 3.\n"
	for _, tc := range []struct{ old, replacement, want string }{
		{"", "", ""},
		{"composed_", "changed_", ""},
		{"Target|Callable", "Callee|Callable", ""},
		{`Define "Finish`, `Define "Conclude`, "no Return definition"},
		{`"exit":"Return"`, `"exit":"Missing"`, "no Missing definition"},
		{returned, "", "no Return definition"},
		{returned, `Use Print as Function's "Return|-s|-ed|-ing|-er".`, "exit alias"},
		{returned, strings.Replace(original, `Return|-s|-ed|-ing|-er" to`, `Return|-s|-like|-ing" as`, 1), "no Return definition"},
		{"(<@Process@>)", "(W^BOD^E{|Statement: ~return;~|}*<@Process@>)", "callable"},
		{`"call"`, `"unknown"`, "role"},
		{", Inputs: ~&[<@Arguments|Atoms@>]&~", "", "Callable"},
		{"Target|Callable", "Target", "Callable"},
		{"Key: ~(/* composed_call */", "Receiver: ~(", "Callable"},
		{"Inputs: ~&[<@Arguments|Atoms@>]&~", "Receiver: ~&[<@Arguments|Atoms@>]&~", "Callable"},
		{"<@Arguments|Atoms@>", "<@Arguments|Atoms@>, <@Arguments|Atoms@>", "Callable"},
		{"KY{|Key: ~(/* composed_call */", "BOM^KY{|Key: ~(", "Callable"},
		{"<@Target|Callable@>", "/* <@Target|Callable@> */ mark", "Callable"},
		{"<@Arguments|Atoms@>", "/* <@Arguments|Atoms@> */ 7", "Callable"},
	} {
		t.Run(tc.old, func(t *testing.T) {
			files := dictionaryIndexFilesystem(t)
			core := files["builtins/eng/core.l"]
			source := strings.NewReplacer("<@Target|", "/* composed_call */ <@Target|", original, returned).Replace(string(core.Data))
			source = strings.ReplaceAll(source, tc.old, tc.replacement)
			core.Data = []byte(strings.Replace(source, "Arguments|Atoms", "Values|Atoms", 1))
			before := bytes.Clone(core.Data)
			service := NewLygerService(Options{Resources: files})
			if tc.want != "" {
				appWant := tc.want
				if tc.old == `Define "Finish` {
					appWant = "unresolved references" // The delegate must bind before lowering Main.
				}
				for body, want := range map[string]string{program: tc.want, "Create \"Child\" as a New Basic App.\nThe App Prints `hello`.\n": appWant} {
					if _, err := service.Compile([]byte(body), "members.l"); err == nil || !strings.Contains(err.Error(), want) {
						t.Errorf("expected %s, got %v", want, err)
					}
				}
				return
			}
			c := service.NewCompilation([]byte(program), "members.l")
			c.Make()
			aml, bundle := generateTestLibrary(t, c, "Words", "members")
			for _, marker := range []string{"composed_return", "composed_call"} {
				marker = strings.ReplaceAll(marker, tc.old, tc.replacement)
				if !bytes.Contains(aml, []byte(marker)) || strings.Count(generatedRustSource(bundle), marker) != 2 {
					t.Fatalf("selected composition %s missing or duplicated", marker)
				}
			}
			if !bytes.Equal(core.Data, before) {
				t.Fatal("composition mutated selected definitions")
			}
		})
	}
}

func TestCheckedFunctionTarget(t *testing.T) {
	parseTestDefinition(t, strings.Replace(callableType, callTemplate, "(KY){|Key: ~(<@Callee|Callable@>)~, Inputs: ~&[ <@Args|Atoms@> ]&~|}", 1))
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
	for _, key := range []string{"job", "(job)", "r#job", "( /* mark */ (job))", "job::<f64>", "job /* :: */", "job /* ~, call */", "job /* ~,  Receiver: ~fake */", "job /* ~, Receiver: ~fake */", `job("~, Receiver: ~fake")`, "job /* ~, Receiver : ~fake */"} {
		reject(key, declarations+fixed(key)+invoke+exerciseHeader+call)
	}
	for key, input := range map[string]string{"K": "K", "e\u0301": "é"} {
		reject(key, declarations+fixed(key)+strings.Replace(invoke, "job", input, 1)+exerciseHeader+call)
	}
	method := declarations + fixed("job~, Receiver: ~Void") + strings.Replace(invoke, "Inputs of", "Inputs of \"Void\" as `crate::Marker` and", 1)
	testNativeDefinitionLibrary(t, compileDefinitionSource(t, method, "method.l"), "Apply", "receiver", `pub struct Marker;impl Marker{pub fn job(self)->f64{17.0}} #[path="src/receiver.rs"]mod generated;fn main(){assert_eq!(generated::apply(Marker,||7.0),17.0);}`)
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
	const hit = `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(Some(||7.0)),17.0);assert_eq!(generated::exercise(None),9.0);}`
	const miss = `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(Some(||7.0)),9.0);assert_eq!(generated::exercise(None),17.0);}`
	const callCases = "Dispatch Value, a New Payloadcase using a New Process for Returning a New Relayer, and a New Vacancy using a New Process for Returning 9.\n"
	const seed = "Supply as \"Seed\".\n"
	option := strings.Replace(exerciseHeader, "No Inputs", "Inputs of \"value\" as `Option<fn()->f64>`", 1)
	for _, key := range []string{"Some(job)", "job", "job @ Some(_)"} {
		pattern := strings.Replace(processPatternSource, "Some(<@Payload|Label@>)", key, 1)
		reject(key, fixed("job")+pattern+"\n"+option+callCases)
	}
	const choice = "E{|Statement: ~Some(job)~|}"
	const grouped = "GE^(E{|Statement: ~Some~|}*E{|Statement: ~(job)~|})"
	const match = "BOG^GI{|Key: ~<@Value@>~|}^(" + choice + "*<@Hit@>*E{|Statement: ~None~|}*<@Miss@>)"
	withPattern := func(pattern string) string { return strings.Replace(match, choice, pattern, 1) }
	detached := withPattern("<@Choice@>")
	const loopMatch = "BOP^X{|Iterable: ~<@Value@>~, Key: ~item~, RangeArity: ~1~|}^W^BOG^GI{|Key: ~item~|}^(" + choice + "*<@Hit@>*E{|Statement: ~None~|}*<@Miss@>)"
	for _, guard := range []string{
		match, withPattern("GE^" + choice), withPattern("GE{|Key: ~Evaluate~|}^" + choice),
		withPattern(grouped), withPattern("GE^(E{|Statement: ~/* marker */~|}*" + grouped + ")"),
		detached, strings.Replace(detached, "None", "/*(*/None", 1), `["` + detached + `"]`, loopMatch,
		detached + "*OB{|Key: ~_~, Value: ~0_u8~|}",
		detached + "*BOG^GI{|Key: ~true~|}^(E{|Statement: ~true~|}*W^OB{|Key: ~observed~, Value: ~1~|}*E{|Statement: ~false~|}*W^OB{|Key: ~alternate~, Value: ~2~|})",
		withPattern("GE^<@Choice@>"),
		withPattern("GE{|Key: ~Evaluate~|}^<@Choice@>"),
		withPattern("GE^(<@Choice@>*E{|Statement: ~/* marker */~|})"),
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
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, job+fixed("self::job")+source, "match.l"), "Exercise", "target", hit)
		if hasMiss {
			sibling := strings.Replace(source, "a New Relayer and a New Process for Returning 9", "9 and a New Process for Returning a New Relayer", 1)
			testNativeDefinitionLibrary(t, compileDefinitionSource(t, job+fixed("job")+sibling, "sibling.l"), "Exercise", "target", miss)
		}
	}
	for _, pattern := range []string{choice, grouped} {
		cases := strings.Replace(processPatternSource, "E{|Statement: ~Some(<@Payload|Label@>)~|}", pattern, 1) + option + seed + callCases
		reject(pattern, job+fixed("job")+cases)
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, job+fixed("self::job")+cases, "grouped.l"), "Exercise", "target", hit)
		const inline = "W^MOB{|Key: ~_~|}^KY{|Key: ~job~|}"
		mixed := strings.Replace(processPatternSource, "<@Payloadcase@>", pattern+"*<@Hit@>", 1) + option + seed +
			"Dispatch Value, a New Process for Returning 9, and a New Vacancy using a New Process for Returning a New Relayer.\n"
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, job+fixed("job")+mixed, "mixed.l"), "Exercise", "target", miss)
		program := func(arm string) string {
			return job + "Define \"Dispatch|-es|-ed|-ing|-er\" to `<DEF>" + strings.Replace(withPattern(pattern), arm, inline, 1) + "<DEF>`.\n" + option + seed +
				"Dispatch Value and a New Process for Returning 9.\nReturn 7.\n"
		}
		reject(pattern, program("<@Hit@>"))
		testNativeDefinitionLibrary(t, compileDefinitionSource(t, program("<@Miss@>"), "inline.l"), "Exercise", "target", `#[path="src/target.rs"]mod generated;fn main(){assert_eq!(generated::exercise(Some(||7.0)),9.0);assert_eq!(generated::exercise(None),7.0);}`)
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

func TestNestedEntryUsesSelectedType(t *testing.T) {
	source, err := os.ReadFile("test/classes/recursive.l")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ variant, old, replacement, want string }{
		{"selected", "<@Target|Callable@>", "/* entry */ <@Callee|Callable@>", ""},
		{"missing", `"call"`, `"other"`, "role"},
		{"invalid", "Target|Callable", "Target|Text", "Callable"},
		{"input", "No Inputs", "Inputs of \"Value\" as `f64`", "main"},
		{"output", "No Outputs", "Outputs of `f64`", "main"},
	} {
		t.Run(tc.variant, func(t *testing.T) {
			files := dictionaryIndexFilesystem(t)
			core := files["builtins/eng/core.l"]
			core.Data = bytes.Replace(core.Data, []byte(tc.old), []byte(tc.replacement), 1)
			core.Data = []byte(strings.NewReplacer("Function", "Routine", "Name|Text", "Symbol|Text", "Inputs|Props", "Params|Props", "Outputs|Texts", "Returns|Texts", "Process@", "Body@", "Definitions|Syllables", "Steps|Syllables").Replace(string(core.Data)))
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
