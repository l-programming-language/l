package Lyger

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/l-programming-language/l/lerrors"
)

func TestCoreInvokeIdentity(t *testing.T) {
	c := compileDefinitionSource(t, "Define \"Value\" as 7.\n", "invoke-identity.l")
	root := c.Semantics.invoke
	if root == nil || root.ID != "Invoke" || c.Semantics.Declarations[root].source.Unit.Kind != SourceBuiltin {
		t.Fatal("missing private Invoke family")
	}
	for _, form := range []string{"Invoke", "Invokes", "Invoked", "Invoking", "Invoker"} {
		if binding, ok := root.binding(newBindingQuery([]byte(form))); !ok || binding.Record != root {
			t.Fatalf("%s lost canonical Invoke identity", form)
		}
	}
	for _, form := range []string{"Invoke", "Invokes", "Invoked", "Invoking", "Invoker", "Function.Invoke", "Delegate", "Delegator"} {
		if binding, _, err := c.resolver().lookup(&token{rawBytes: []byte(form), scope: c.Scope.Root}); err != nil || binding != nil {
			t.Errorf("internal or retired word visible in core: %s", form)
		}
	}
}

const exerciseHeader = "\n    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with No Inputs and Outputs of `f64`.\n"
const relayTemplate = "Define \"Relay|-s|-ed|-ing|-er\" to `<DEF>KY{|Key: ~(<@Callee|Callable@>)~, Inputs: ~&[<@Values|Atoms@>]&~|}<DEF>`.\n"

func TestFunctionReferenceForwarding(t *testing.T) {
	for _, label := range []string{"Saved", "Replay|-s|-ed|-ing|-er"} {
		name, _, _ := strings.Cut(label, "|")
		c := compileDefinitionSource(t, relayTemplate+"\n"+identityFunction+"Define \""+label+"\" as Echo.\n"+exerciseHeader+"Return a New Relayer of "+name+" and `value`.\n", "dynamic-source.l")
		if _, err := c.ComposeDefinition("Exercise"); !errors.Is(err, lerrors.Unsupported) || !strings.Contains(err.Error(), "runtime value") || label == "Saved" && c.Memory[name].hasInvocationFamily() {
			t.Fatalf("dynamic Function storage acquired call permission: %v", err)
		}
	}

	const forward = "Define \"Forward|-s|-ed|-ing|-er\" to `<DEF><@Value@><DEF>`.\n"
	const noun = "Define \"Task|-s|-like|-ing\" as a New Forwarder of Read.\n"
	const yield = "Create \"Yield|-s|-ed|-ing|-er\" for Forwarding Read.\n"
	const alias = yield + "Use Yielder as \"Task|-s|-like|-ing\".\n"
	const apply = "Create \"Apply|--ies|--ied|-ing|--ier\" for Relaying any Thing.\n"
	for _, tc := range []struct {
		name, declarations, target string
		allowed                    bool
	}{
		{"reference", "", "Relayer of Read", true},
		{"actor reference", "", "Relayer of Reader", true},
		{"expression", "", "Relayer of a New Forwarder of Read", true},
		{"noun binding", noun, "Relayer of Task", false},
		{"noun construction", noun, "Relayer of a New Task", false},
		{"source formal", noun + apply, "Applier of Task", false},
		{"constructed formal", noun + apply, "Applier of a New Task", false},
		{"forwarded expression", apply, "Applier of a New Forwarder of Read", true},
		{"action result expression", yield, "Relayer of a New Yielder", true},
		{"action result noun alias", alias, "Relayer of Task", false},
		{"action alias formal", alias + apply, "Applier of Task", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := compileDefinitionSource(t, nativeFamilyFunction+forward+relayTemplate+tc.declarations+exerciseHeader+"Return a New "+tc.target+".\n", "reference-forwarding.l")
			if !tc.allowed {
				requireBindingFamily(t, c, "Exercise")
				return
			}
			testExercise(t, c)
		})
	}
}

func requireBindingFamily(t *testing.T, c *Compilation, name string) {
	t.Helper()
	if _, err := c.ComposeDefinition(name); !errors.Is(err, lerrors.Syntax) || !strings.Contains(err.Error(), "this binding's complete verb family") {
		t.Fatalf("noun alias acquired Function invocation permission: %v", err)
	}
}

func testExercise(t *testing.T, c *Compilation) {
	t.Helper()
	testNativeDefinitionLibrary(t, c, "Exercise", "invocation_family", `#[path="src/invocation_family.rs"]mod generated;fn main(){assert_eq!(generated::exercise(),7.0);}`)
}

func TestCoreInvokeNativeEffectsAndOwnership(t *testing.T) {
	for _, tc := range []struct{ name, source, observer string }{
		{"ordered", "Define \"Note|-s|-d|--ing|-r\" to `<DEF>KY{|Key: ~crate::note~, Inputs: ~&[<@Value@>]&~|}<DEF>`.\n\n" +
			"    Publicly create \"Read|-s|-|-ing|-er\" as a Generic `read` Function with Inputs of \"First\" as `f64` and \"Second\" as `f64` and Outputs of `f64`.\nReturn First.\n\n" +
			"    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with No Inputs and Outputs of `f64`.\nReturn a New Reader of a New Noter of 1 and a New Noter of 2.\n",
			`static SEEN:std::sync::Mutex<Vec<f64>>=std::sync::Mutex::new(Vec::new());pub fn note(value:f64)->f64{SEEN.lock().unwrap().push(value);value}fn main(){assert_eq!(generated::exercise(),1.0);assert_eq!(generated::exercise(),1.0);assert_eq!(*SEEN.lock().unwrap(),vec![1.0,2.0,1.0,2.0]);}`},
		{"owned", "    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic `echo` Function with Inputs of \"Value\" as `crate::Payload` and Outputs of `crate::Payload`.\nReturn Value.\n\n" +
			"    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with Inputs of \"Value\" as `crate::Payload` and Outputs of `crate::Payload`.\nReturn a New Echoer of Value.\n",
			`static DROPS:std::sync::atomic::AtomicUsize=std::sync::atomic::AtomicUsize::new(0);pub struct Payload(Box<u8>);impl Drop for Payload{fn drop(&mut self){DROPS.fetch_add(1,std::sync::atomic::Ordering::SeqCst);}}fn main(){let value=Payload(Box::new(7));let pointer=&*value.0 as *const u8;let output=generated::exercise(value);assert_eq!(&*output.0 as *const u8,pointer);assert_eq!(DROPS.load(std::sync::atomic::Ordering::SeqCst),0);drop(output);assert_eq!(DROPS.load(std::sync::atomic::Ordering::SeqCst),1);}`},
		{"borrowed unit", "Define \"Append|-s|-ed|-ing|-er\" to `<DEF>KY{|Key: ~Vec::push~, Inputs: ~&[<@Values@>, 7_u8]&~|}<DEF>`.\n\n" +
			"    Publicly create \"Touch|-es|-ed|-ing|-er\" as a Generic `touch` Function with Inputs of \"Values\" as `&mut Vec<u8>` and No Outputs.\nAppend Values.\n\n" +
			"    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with Inputs of \"Values\" as `&mut Vec<u8>` and No Outputs.\nTouch Values.\nTouch Values.\n",
			`fn main(){let mut values=vec![9];generated::exercise(&mut values);assert_eq!(values,vec![9,7,7]);}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := compileDefinitionSource(t, tc.source, "invoke-effects.l")
			testNativeDefinitionLibrary(t, c, "Exercise", "invoke_effects", `#[path="src/invoke_effects.rs"]mod generated;`+tc.observer)
		})
	}
}

func TestFunctionArguments(t *testing.T) {
	for _, tc := range []struct{ wrapper, action string }{
		{relayTemplate, "Relay Read."},
		{"Create \"Hide|-s|--|--ing|--er\" for Processing a New Reader.\n", "Hide."},
		{"Define \"Wrap|-s|-ped|-ping|-per\" to `<DEF>W^<@Body@><DEF>`.\n", "Wrap a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>(<@Body@>)<DEF>`.\n", "Pass a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>(W^(<@Body@>))<DEF>`.\n", "Pass a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>[\"<@Body@>\"]<DEF>`.\n", "Pass a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>W^(<@Body@>)<DEF>`.\n", "Pass a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF><@Body|Syllable@><DEF>`.\n", "Pass a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>(MOB){|Key: ~ /* note */ (_) ~|}^<@Body@><DEF>`.\n", "Pass a New Reader."},
		{"Define \"Pass|-es|-ed|-ing|-er\" to `<DEF>[\"MOB{|Key: ~some~|}^<@Body@>\",\"MOB{|Key: ~_~|}^<@Body@>\"]<DEF>`.\n", "Pass a New Reader."},
	} {
		c := compileDefinitionSource(t, nativeFamilyFunction+tc.wrapper+exerciseHeader+tc.action+"\nReturn 7.\n", "typed-discard.l")
		if _, err := c.ComposeDefinition("Exercise"); !errors.Is(err, lerrors.TypeMismatch) || !strings.Contains(err.Error(), "requires 1 result") {
			t.Errorf("discarding the result of Read via %s: %v", tc.action, err)
		}
	}

	const prefix = relayTemplate + "\n    Publicly create \"Read|-s|-|-ing|-er\" as a Generic `read` Function with Inputs of \"Value\" as `f64` and Outputs of `f64`.\nReturn Value.\n"
	for _, tc := range []struct{ target, want string }{
		{"Reader of 7", ""},
		{"Relayer of Read and 7", ""},
		{"Reader", "requires 1 arguments, got 0"},
		{"Relayer of Read", "requires 1 arguments, got 0"},
		{"Relayer of Read and 7 and 8", "requires 1 arguments, got 2"},
		{"Relayer of `read` and 7", "Callable"},
		{"Relayer of `std::convert::identity` and 7", "Callable"},
		{"Relayer of 7 and 8", "Callable"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			c := compileDefinitionSource(t, prefix+exerciseHeader+"Return a New "+tc.target+".\n", "function-arguments.l")
			if tc.want == "" {
				testExercise(t, c)
			} else if _, err := c.ComposeDefinition("Exercise"); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s: %v", tc.want, err)
			}
		})
	}
}

func TestAuthoredFamiliesRejectIncompleteRegistration(t *testing.T) {
	for _, source := range []string{
		"Create \"Start\" for Building any App and then Running it.",
		"Define \"Process\" as `<DEF>W^<@Definitions|Syllables@><DEF>`.",
		"\"Bare\" is `<DEF>W^<@Definitions|Syllables@><DEF>`.",
		"Create \"Quiet|-|-|-|-\" for Printing any Text.",
		functionSource("Echo", "\"Value\" as Text", "Text", "Return Value."),
		"Use Print as \"Say\".",
		"Use Print as \"Say\".\nUse Say as \"Tell\".",
		"Use Printer as \"Writer\".",
	} {
		t.Run(source, func(t *testing.T) {
			c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
			if c.Error == nil {
				t.Fatal("incomplete authored family was accepted")
			}
			if !strings.Contains(c.Error.Error(), "famil") && !strings.Contains(c.Error.Error(), "case") {
				t.Fatalf("failed outside family validation: %v", c.Error)
			}
		})
	}
}

func TestFamilyRequirementIncludesPrivateImportsAndCore(t *testing.T) {
	const invalid = "Define \"Facet\" as `<DEF>E{|Statement: ~7~|}<DEF>`.\n"
	for _, source := range []string{invalid, "Create \"Start\" for Printing any Text.\n", "Define \"Facet|-s|-like|-ing's\" as `<DEF>E{|Statement: ~7~|}<DEF>`.\n", "Define \"Facet|-s|-like|-ing,\" as `<DEF>E{|Statement: ~7~|}<DEF>`.\n"} {
		c := compileMemberResolutionSource(t, memberResolutionSource{main: "Use `local-words.l`.\n", library: "    " + source})
		if c.Error == nil || !strings.Contains(c.Error.Error(), "family") || !strings.Contains(c.Error.Error(), "local-words.l") {
			t.Fatalf("private imported declaration escaped validation: %v", c.Error)
		}
		files := dictionaryIndexFilesystem(t)
		files["builtins/eng/core.l"] = &fstest.MapFile{Data: append(append([]byte(nil), files["builtins/eng/core.l"].Data...), []byte("\n"+source)...)}
		c = NewLygerService(Options{Resources: files}).NewCompilation([]byte("Define \"Value\" as 7.\n"), "main.l")
		c.Make()
		if c.Error == nil || !strings.Contains(c.Error.Error(), "family") || !strings.Contains(c.Error.Error(), "core.l") {
			t.Fatalf("selected core declaration escaped validation: %v", c.Error)
		}
	}
}

func TestAuthoredFamilyAliasesPreserveIdentity(t *testing.T) {
	const library = "Create \"Catalog\" as a Dictionary.\n\n    Publicly create Catalog's \"Route|-s|-d|--ing|--er\" for Showing any Text.\n"
	for _, alias := range []string{"Route", "Guide|-s|-d|--ing|--er"} {
		root := strings.Split(alias, "|")[0]
		source := "Use `local-words.l`.\nUse Catalog's Route as \"" + alias + "\".\n" + root + " `hello`.\n"
		c := compileMemberResolutionSource(t, memberResolutionSource{main: source, library: library})
		if c.Error != nil {
			t.Fatal(c.Error)
		}
		found := false
		for local, target := range c.Semantics.Aliases {
			if strings.EqualFold(local.ID, root) {
				found = true
				canonical, err := canonicalRecord(target, c.Semantics.Aliases)
				if err != nil || !strings.EqualFold(canonical.ID, "Catalog.Route") {
					t.Fatalf("alias changed identity: %v, %v", canonical, err)
				}
			}
		}
		if !found {
			t.Fatal("missing local alias")
		}
	}
}

func TestQualifiedAliasRequiresOwnFamily(t *testing.T) {
	for _, label := range []string{"Return", "Return|-s|-ed|-ing|-er"} {
		source := "Create \"Catalog\" as a Dictionary.\nUse Function's Return as Catalog's \"" + label + "\".\n"
		c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
		if label == "Return" {
			if c.Error == nil || !strings.Contains(c.Error.Error(), "family") {
				t.Fatalf("qualified alias inherited a family without unqualifying: %v", c.Error)
			}
		} else if c.Error != nil {
			t.Fatal(c.Error)
		}
	}
}

func TestAliasChainsRequireCanonicalRootAndRole(t *testing.T) {
	const dictionary = "Create \"Catalog\" as a Dictionary.\n"
	for _, tc := range []struct {
		declaration, root, alias string
		valid                    bool
	}{
		{"Use Function's Return as Catalog's \"Return|-s|-ed|-ing|-er\".", "Return", "Return", true},
		{"Use Function's Return as Catalog's \"Finish|-es|-ed|-ing|-er\".", "Finish", "Finish", false},
		{"Use Function's Return as Catalog's \"Finish|-es|-ed|-ing|-er\".", "Finish", "Return", false},
		{"Use Function's Returner as Catalog's \"Return|-s|-like|-ing\".", "Return", "Return", false},
	} {
		t.Run(tc.declaration, func(t *testing.T) {
			c := compileMemberResolutionSource(t, memberResolutionSource{main: dictionary + tc.declaration + "\nUse Catalog's " + tc.root + " as \"" + tc.alias + "\".\n"})
			if tc.valid {
				if c.Error != nil {
					t.Fatal(c.Error)
				}
			} else if c.Error == nil || !strings.Contains(c.Error.Error(), "family") {
				t.Fatalf("renamed or actor alias chain bypassed declaration: %v", c.Error)
			}
		})
	}
}

func TestFunctionBindingsRequireOwnInvocationFamily(t *testing.T) {
	base := functionSource("Read|-s|-|-ing|-er", "\"Value\" as Text", "Text", "Return Value.")
	for _, declaration := range []string{"Define \"Saved\" as Read.", "\"Saved\" is Read."} {
		c := compileMemberResolutionSource(t, memberResolutionSource{main: base + declaration})
		if c.Error != nil {
			t.Fatalf("Function data assignment rejected: %v", c.Error)
		}
		c = compileMemberResolutionSource(t, memberResolutionSource{main: base + declaration + "\nSaved `value` as \"Result\"."})
		if c.Error == nil {
			t.Fatal("single-name Function copy acquired an invocation family")
		}
	}
	for _, source := range []string{
		base + "Define \"Replay|-s|-ed|-ing|-er\" as Read.\nReplay `value` as \"Result\".",
		base + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Read", "Text", "Replay `value` as \"Result\".\nReturn Result.") + "Apply Read as \"Result\".",
		base + functionSource("Select|-s|-ed|-ing|-or", "", "Read", "Return Read.") + "Select as \"Replay|-s|-ed|-ing|-er\".\nReplay `value` as \"Result\".",
	} {
		c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
		if c.Error != nil {
			t.Fatalf("explicit callable family failed: %v", c.Error)
		}
		if _, err := planOrchestration(c.Semantics); err != nil {
			t.Fatal(err)
		}
	}
	for _, source := range []string{
		base + functionSource("Apply|--ies|--ied|-ing|--ier", "\"Callback\" as Read", "Text", "Callback `value` as \"Result\".\nReturn Result."),
		base + "Use Reader as \"Task|-s|-like|-ing\".\nCreate \"Apply|--ies|--ied|-ing|--ier\" for Tasking any Text.\nApply `value` as \"Result\".",
	} {
		if c := compileMemberResolutionSource(t, memberResolutionSource{main: source}); c.Error == nil {
			t.Fatal("parameter or nominal alias acquired an implicit invocation family")
		}
	}
}

func TestMemberValueAliasesRemainData(t *testing.T) {
	source := memberResolutionFixture(t)
	source.main += "\nUse y as \"Snapshot\".\nShow Snapshot.\n"
	c := compileMemberResolutionSource(t, source)
	if c.Error != nil {
		t.Fatal(c.Error)
	}
	if c.Memory["Snapshot"] == nil || c.Memory["Snapshot"].Value.Runtime == nil {
		t.Fatal("member-value alias lost its source projection")
	}
}

func TestNativeDataAliasesRemainData(t *testing.T) {
	const header = "    Publicly create \"Exercise|-s|-d|--ing|--er\" as a Generic `exercise` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\n"
	for _, tc := range []struct{ name, source, observer string }{
		{"parameter", header + "Use Value as \"Snapshot\".\nReturn Snapshot.\n", `assert_eq!(generated::exercise(7.0),7.0);`},
		{"local", "Define \"Cell|-s|-ular|-ing\" as `<DEF>OB{|Key: ~<@Name|Label@>~, Value: ~<@Value@>~|}<DEF>`.\n\n" + header + "Create \"Local\" as a New Cell of Value.\nUse Local as \"Snapshot\".\nReturn Snapshot.\n", `assert_eq!(generated::exercise(7.0),7.0);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := compileDefinitionSource(t, tc.source, "data-alias.l")
			testNativeDefinitionLibrary(t, c, "Exercise", "data_alias", `pub fn fallback()->String{String::new()}#[path="src/data_alias.rs"]mod generated;fn main(){`+tc.observer+`}`)
		})
	}
}

const nativeFamilyFunction = "    Publicly create \"Read|-s|-|-ing|-er\" as a Generic `read` Function with No Inputs and Outputs of `f64`.\nReturn 7.\n\n"

func nativeFunctionFamilyCopies(family, target string, passive bool) []struct{ name, source string } {
	intermediate := strings.Replace(family, "Task", "Saved", 1)
	var cases []struct{ name, source string }
	declarations := []struct{ name, format string }{
		{"alias", "Use %s as \"%s\".\n"},
		{"define", "Define \"%[2]s\" as %[1]s.\n"},
	}
	if passive {
		declarations = append(declarations, struct{ name, format string }{"passive", "\"%[2]s\" is %[1]s.\n"})
	}
	for _, declaration := range declarations {
		cases = append(cases, struct{ name, source string }{declaration.name, fmt.Sprintf(declaration.format, target, family)})
		for _, prior := range []struct{ name, source, target string }{
			{"copy", fmt.Sprintf("Define \"%s\" as %s.\n", intermediate, target), "Saved"},
			{"qualified", fmt.Sprintf("Create \"Catalog\" as a Dictionary.\nDefine Catalog's \"%s\" as %s.\n", intermediate, target), "Catalog's Saved"},
		} {
			cases = append(cases, struct{ name, source string }{prior.name + "/" + declaration.name, prior.source + fmt.Sprintf(declaration.format, prior.target, family)})
		}
	}
	return cases
}

func TestNativeFunctionBindingsRequireOwnInvocationFamily(t *testing.T) {
	for _, alias := range []struct{ name, family, active string }{
		{"distinct", "Task|-s|-like|-ing", "Tasking"},
		{"root overlap", "Task|-s|-like|-", "Task"},
		{"plural overlap", "Task|-s|-like|-s", "Tasks"},
		{"descriptive overlap", "Task|-s|-like|-like", "Tasklike"},
	} {
		for _, copy := range nativeFunctionFamilyCopies(alias.family, "Reader", true) {
			t.Run(alias.name+"/"+copy.name, func(t *testing.T) {
				testNativeFunctionInvocationFamily(t, copy.source, alias.active)
			})
		}
	}
}

func TestNativeFunctionInertWrappersRequireOwnInvocationFamily(t *testing.T) {
	const marker = "Define \"Marker|-s|-like|-ing\" as `<DEF>E{|Statement: ~1~|}<DEF>`.\n"
	for _, target := range []string{"Public Reader", "Markerlike Reader", "Reader with No Outputs", "Markerlike Reader with No Outputs"} {
		for _, declaration := range []string{"Define \"Task|-s|-like|-ing\" as %s.\n", "\"Task|-s|-like|-ing\" is %s.\n"} {
			t.Run(target+"/"+declaration, func(t *testing.T) {
				testNativeFunctionInvocationFamily(t, marker+fmt.Sprintf(declaration, target), "Tasking")
			})
		}
		for _, copy := range nativeFunctionFamilyCopies("Task|-s|-like|-ing", "Origin", true) {
			// The wrapper belongs to a source definition before each alias or
			// source-copy chain; it is never import-alias syntax.
			source := marker + fmt.Sprintf("Define \"Origin|-s|-like|-ing\" as %s.\n", target) + copy.source
			t.Run(target+"/chain/"+copy.name, func(t *testing.T) {
				testNativeFunctionInvocationFamily(t, source, "Tasking")
			})
		}
	}
}

func testNativeFunctionInvocationFamily(t *testing.T, declaration, action string) {
	t.Helper()
	source := nativeFamilyFunction + declaration + "Create \"Perform|-s|-ed|-ing|-er\" for " + action + ".\n"
	for _, tc := range []struct{ route, entry, body string }{
		{"positional action", "Perform", ""},
		{"named action", "Perform", ""},
		{"native body", "Exercise", exerciseHeader + "Return a New Performer.\n"},
		{"construction", "Exercise", exerciseHeader + "Return a New Task.\n"},
	} {
		t.Run(tc.route, func(t *testing.T) {
			c := compileDefinitionSource(t, source+tc.body, "native-invocation-family.l")
			if tc.route != "named action" {
				requireBindingFamily(t, c, tc.entry)
				return
			}
			_, err := c.instantiateDefinition(c.Memory[tc.entry], map[string]DefinitionArgument{})
			if !errors.Is(err, lerrors.Syntax) || !strings.Contains(err.Error(), "this binding's complete verb family") {
				t.Fatalf("noun alias acquired Function invocation permission: %v", err)
			}
		})
	}
}

func TestNativeFunctionBindingFamiliesPreserveConstructionAndCalls(t *testing.T) {
	echo := functionSource("Echo|-es|-ed|-ing|-er", "\"Value\" as `f64`", "`f64`", "Return Value.")
	join := functionSource("Join|-s|-ed|-ing|-er", "\"Left\" as `f64` and \"Right\" as `f64`", "`f64`", "Return Left.")
	for _, call := range []string{`Relay 7 as "Reply" and then Return Reply`, `Use Relay as "Fetch|-es|-ed|-ing|-er" and then Return a New Joiner of a New Fetcher of 7 and 8`} {
		source := echo + join + exerciseHeader + `Use Echo as "Relay|-s|-ed|-ing|-er" and then ` + call + ".\n"
		testExercise(t, compileDefinitionSource(t, source, "native-alias.l"))
	}
	for _, tc := range []struct{ family, target, result, actor string }{
		{"Task|-s|-like|-ing", "Reader", "Task", "Reader"},
		{"Task|-s|-like|-s", "Reader", "Tasks", "Fetcher"},
		{"Task|-s|-ed|-ing|-er", "Read", "Tasker", ""},
	} {
		for _, copy := range nativeFunctionFamilyCopies(tc.family, tc.target, tc.target == "Reader") {
			t.Run(tc.result+"/"+copy.name, func(t *testing.T) {
				source := nativeFamilyFunction + copy.source
				if tc.target == "Reader" {
					c := compileDefinitionSource(t, source+exerciseHeader+"Return a New "+tc.result+".\n", "native-invocation-control.l")
					requireBindingFamily(t, c, "Exercise")
					control := source + "Use Read as \"Fetch|-es|-ed|-ing|-er\".\n" + exerciseHeader + "Return a New " + tc.actor + ".\n"
					testExercise(t, compileDefinitionSource(t, control, "native-actor.l"))
					return
				}
				source += "Create \"Perform|-s|-ed|-ing|-er\" for Tasking.\n"
				c := compileDefinitionSource(t, source+exerciseHeader+"Return a New Performer.\n", "native-invocation-control.l")
				instance, err := c.instantiateDefinition(c.Memory["Perform"], map[string]DefinitionArgument{})
				if err != nil || !strings.Contains(instance.Expression, "Key: ~(read)~") {
					t.Fatalf("named source action lost its explicit invocation family: %s, %v", instance.Expression, err)
				}
				testExercise(t, c)
			})
		}
	}
}

func TestNativeFunctionCopyWrappersPreserveConstruction(t *testing.T) {
	for _, tc := range []struct{ name, target, setup, expected string }{
		{"new", "New Reader", "", "7.0"},
		{"generic", "Generic Reader", "", "7.0"},
		{"operand", "Echoer using 7", "    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic `echo` Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nReturn Value.\n\n", "7.0"},
		{"source descriptor", "Selected Reader", "Define \"Selected\" as a New Adjective describing any Reader.\nIt describes a Generic Reader.\n", "7.0"},
		{"replacement", "Changed Reader", "Define \"Changed\" as a New Adjective describing any Reader.\nIt describes any Reader as `<DEF>E{|Statement: ~11.0~|}<DEF>`.\n", "11.0"},
		{"wrapper", "Observed Reader", "Define \"Observed\" as a New Adjective describing any Reader.\nIt describes any Reader as `<DEF>(<@Reader@>*BOD^E{|Statement: ~crate::observe(<@Name|Label@>);~|})<DEF>`.\n", "7.0"},
	} {
		for _, declaration := range []string{"Define \"Task|-s|-like|-ing\" as %s.\n", "\"Task|-s|-like|-ing\" is %s.\n", "Define \"Saved|-s|-like|-ing\" as %s.\nUse Saved as \"Task|-s|-like|-ing\".\n"} {
			t.Run(tc.name+"/"+declaration, func(t *testing.T) {
				source := nativeFamilyFunction + tc.setup + fmt.Sprintf(declaration, tc.target) + "Create \"Perform|-s|-ed|-ing|-er\" for Tasking.\n\n    Publicly create \"Exercise|-s|-d|--ing|--er\" as a Generic `exercise` Function with No Inputs and Outputs of `f64`.\nReturn a New Performer.\n"
				c := compileDefinitionSource(t, source, "native-construction-wrapper.l")
				defer c.definitionScope()()
				composeTestDefinition(t, c, "Perform")
				if _, err := c.instantiateDefinition(c.Memory["Perform"], map[string]DefinitionArgument{}); err != nil {
					t.Fatal(err)
				}
				observed := "0"
				if tc.name == "wrapper" {
					observed = "1"
				}
				testNativeDefinitionLibrary(t, c, "Exercise", "construction_wrapper", `static CALLS:std::sync::atomic::AtomicUsize=std::sync::atomic::AtomicUsize::new(0);pub fn observe(value:f64)->f64{assert_eq!(value,7.0);CALLS.fetch_add(1,std::sync::atomic::Ordering::SeqCst);value}#[path="src/construction_wrapper.rs"]mod generated;fn main(){assert_eq!(generated::exercise(),`+tc.expected+`);assert_eq!(CALLS.load(std::sync::atomic::Ordering::SeqCst),`+observed+`);}`)
			})
		}
	}
}
