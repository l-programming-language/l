package Lyger

import (
	"strings"
	"testing"
)

const legacyCall = `KY{|Key: ~(<@Callee|Callable@>)~, Inputs: ~&[<@Values|Atoms@>]&~|}`
const functionDeclaration = `FW{|Func{Key: <@Name|Text@>, Inputs: <@Inputs|Props@>, Outputs: <@Outputs|Texts@>}Func|}^(<@Process@>)`
const legacyType = `{"declaration":"` + functionDeclaration + `","call":"` + legacyCall + `","exit":"Return"}`

func TestCallableRoles(t *testing.T) {
	for _, body := range []string{
		legacyCall, "(" + legacyCall + ")", `["` + legacyCall + `"]`,
		functionDeclaration,
		"KY{|Key: ~finish~, Inputs: ~&[<@Values|Results@>]&~|}",
		"BOD^E{|Statement: ~return <@V|Results@>, <@V|Results@>;~|}",
		"BOD^E{|Statement: ~return <@V|Results@>, <@Extra@>;~|}",
		"BOD^E{|Statement: ~return <@V|Results@>;~|}*W",
		"BOD^E{|Statement: ~/* <@V|Results@> */ return 7;~|}",
		"BOD^E{|Statement: ~/* outer /* inner */ <@V|Results@> */ return 7;~|}",
		"BOD^E{|Statement: ~return 7; // <@V|Results@>~|}",
		`BOD^E{|Statement: ~"<@V|Results@>";~|}`,
		`["BOD^E{|Statement: ~return <@V|Results@>;~|}"]`,
	} {
		source := "    Define \"Relay|-s|-ed|-ing|-er\" to `<DEF>" + body + "<DEF>`.\n"
		if c := compileMemberResolutionSource(t, memberResolutionSource{main: source}); c.Error == nil {
			t.Errorf("registered invalid private declaration: %s", body)
		}
	}
	for _, source := range []string{
		"Define \"Legacy|--ies|-like|-ing\" as `<DEF>" + legacyType + "<DEF>`.",
		"Define \"Result|-s|-like|-ing\" as `<DEF>BOD^E{|Statement: ~return <@Value|Results@>;~|}<DEF>`.",
		"\"Special\" describes any Function as `<DEF>" + legacyType + "<DEF>`.",
		"\"Special\" describes any Function as `<DEF>BOD^E{|Statement: ~return <@V|Results@>;~|}<DEF>`.",
		"Define \"Special\" as a New Adjective describing any Function.\nIt describes any Function as `<DEF>" + legacyCall + "<DEF>`.",
	} {
		if c := compileMemberResolutionSource(t, memberResolutionSource{main: source}); c.Error == nil {
			t.Errorf("accepted invalid callable role: %s", source)
		}
	}
	alias := alternateConstructor + "Use Print as Alternate's \"Return|-s|-ed|-ing|-er\".\n\n" + strings.Replace(identityFunction, "Function", "Alternate", 1)
	if _, err := compileFunctionPlan(t, alias); err == nil || !strings.Contains(err.Error(), "does not return") {
		t.Errorf("ordinary verb used as a result transfer: %v", err)
	}
	for _, fragment := range []string{
		"If false, " + alternateConstructor,
		strings.Replace(alternateConstructor, "^(<@Process@>)", "^<@Process@>)*W", 1),
		strings.Replace(alternateConstructor, "}Func|}", "}Func, GenericTypes: ~<@Name|Text@>~|}", 1),
		strings.Replace(alternateConstructor, "}Func|}", "}Func, GenericTypes: ~<@More|Text@>~|}", 1),
		strings.Replace(alternateConstructor, "Outputs:", "Inputs:", 1),
		strings.Replace(alternateConstructor, "Key:", "Bogus: 7, Key:", 1),
		strings.Replace(alternateConstructor, "^(<@Process@>)", "^(<@Process@>)*BOD^E{|Statement: ~extra();~|}", 1),
		strings.Replace(alternateConstructor, "FW{|", "E{|", 1),
		strings.Replace(alternateConstructor, "Outputs|Texts", "Outputs|Number", 1),
		strings.Replace(alternateConstructor, "^(<@Process@>)", "", 1),
		strings.Replace(alternateConstructor, "<@Process@>", "<@Process@>*<@Process@>", 1),
		strings.Replace(alternateConstructor, "<@Process@>", "W^BOD^E{|Statement: ~return 11_f64;~|}*<@Process@>", 1),
		strings.Replace(alternateConstructor, "<@Process@>", "<@Process@>*A", 1),
		strings.Replace(alternateConstructor, "<@Process@>", "W^<@Process@>", 1),
		strings.Replace(alternateConstructor, "<@Process@>", "W^BOD^E{|Statement: ~/*<@Process@>*/ return 11_f64;~|}", 1),
	} {
		for _, use := range []string{
			"    Publicly create \"Deliver|-s|-ed|-ing|-er\" as a New Alternate with No Inputs and No Outputs.\nPrint `done`.\n",
			functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Alternate", "", "Replay."),
		} {
			if c := compileMemberResolutionSource(t, memberResolutionSource{main: fragment + "\n" + use}); c.Error == nil {
				t.Errorf("accepted invalid callable structure: %s%s", fragment, use)
			}
		}
	}
	if typ := parseTestDefinition(t, functionDeclaration); !typ.IsFunction() || len(typ.Slots) != 4 {
		t.Fatalf("declaration includes call operands: %v", typ.Slots)
	}
}

func TestCallableDescriptorPreservesSignature(t *testing.T) {
	read := strings.Replace(nativeFamilyFunction, "`read` Function with No Inputs", "Adapted Function with Inputs of \"unused\" as `f64`", 1)
	for _, tc := range []struct{ slot, replacement string }{
		{"<@Name|Text@>", `"renamed"`}, {"<@Inputs|Props@>", "&[]&"}, {"<@Outputs|Texts@>", `["f64"]`},
		{"Key:", "Receiver: ignored, Key:"}, {"<@Process@>", "W^BOD^E{|Statement: ~return 11_f64;~|}*<@Process@>"},
		{functionDeclaration, "FW{|Func{Key: renamed}Func|}^(<@Function@>)"},
		{functionDeclaration, "<@Function@>*<@Function@>"},
		{functionDeclaration, "<@Handle@>"}, {"<@Process@>", "<@Body@>"},
		{functionDeclaration, "<@Function@>"}, {"", ""},
	} {
		t.Run(tc.slot, func(t *testing.T) {
			callee := read
			if tc.slot == "<@Outputs|Texts@>" {
				callee = strings.Replace(read, "Outputs of `f64`", "Outputs of `bool`", 1)
			}
			descriptor := "\"Adapted\" describes any Function as `<DEF>" + strings.Replace(functionDeclaration, tc.slot, tc.replacement, 1) + "<DEF>`.\n\n"
			if tc.replacement == "<@Body@>" {
				descriptor = identityFunction + "If false, Use Echo as \"Body|-s|-ed|-ing|-er\".\n" + descriptor
			}
			if tc.replacement == "<@Handle@>" {
				descriptor = "If false, Use Function as \"Handle|-s|-like|--ing\".\n" + descriptor
			}
			c := compileDefinitionSource(t, descriptor+callee+exerciseHeader+"Return a New Reader of 5.\n", "adapted.l")
			if tc.slot == "" || tc.replacement == "<@Function@>" || tc.replacement == "<@Body@>" {
				testNativeDefinitionLibrary(t, c, "Exercise", "adapted", `#[path="src/adapted.rs"]mod generated;fn main(){assert_eq!(generated::exercise(),7.0);}`)
			} else if _, err := c.ComposeLibrary("Exercise", "adapted"); err == nil || !(strings.Contains(err.Error(), "callable") || tc.replacement == "<@Handle@>" && strings.Contains(err.Error(), "not definitely assigned")) {
				t.Fatalf("invalid callable descriptor: %v", err)
			}
		})
	}
}

func TestCallableSlotContract(t *testing.T) {
	for _, body := range []string{
		`KY{|Key: ~<@Target|Callable@>~|}`,
		`KY{|Key: ~<@Target|Callable@>~, Inputs: ~<@Values|Text@>~|}`,
		`KY{|Inputs: ~&[<@Values|Atoms@>]&~, Key: ~<@Target|Callable@>~|}`,
		`KY{|Key: ~<@Target|Callable@>~, Inputs: ~&[<@Other|Callable@>, <@Values|Atoms@>]&~|}`,
		`KY{|Key: ~<@Target|Callable@>~, Inputs: ~&[<@Values|Atoms@>]&~, Receiver: ~<@Receiver@>~|}`,
	} {
		if _, err := ParseDefinitionTemplate([]byte(body), SourceSpan{}); err == nil || !strings.Contains(err.Error(), "Callable") {
			t.Errorf("invalid callable interface accepted: %s: %v", body, err)
		}
	}
	c := &Compilation{}
	for _, target := range []DefinitionArgument{{Kind: "Text", Text: "std::convert::identity"}, definitionReferenceArgument("read"), {Kind: "Number", Text: "7"}} {
		if _, err := c.applyCallable(target, nil); err == nil {
			t.Errorf("unproven callable accepted: %+v", target)
		}
	}
}

func TestSourceCompositionBindsEachConstructor(t *testing.T) {
	source := "Define \"Emit|-s|-ted|-ting|-ter\" to `<DEF>BOD^E{|Statement: ~println!(\"{}\", <@Value|Text@>);~|}<DEF>`.\n" +
		"Create \"Report|-s|-ed|-ing|-er\" for Processing a New Emitter of `first` and then Processing a New Emitter of `second`.\n" +
		"Define \"Worker\" as a New Basic App.\nThe App Reports.\n"
	c := compileDefinitionSource(t, source, "composition.l")
	body, err := c.lowerAppBody(c.Semantics.Apps[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || body[0].Expression != `W^(BOD^E{|Statement: ~println!("{}", "first");~|}*BOD^E{|Statement: ~println!("{}", "second");~|})` {
		t.Fatalf("constructor operands lost: %+v", body)
	}
	var operands []DefinitionBinding
	for _, binding := range body[0].Bindings {
		if binding.Slot.Name == "Value" {
			operands = append(operands, binding)
		}
	}
	if len(operands) != 2 {
		t.Fatalf("constructor binding ledger = %+v", body[0].Bindings)
	}
	for i, expected := range []string{`"first"`, `"second"`} {
		binding := operands[i]
		if binding.Slot.Name != "Value" || binding.Emitted != expected || len(binding.Sources) != 1 || binding.Sources[0].Path != "composition.l" || binding.Sources[0].Start.Line != 2 {
			t.Fatalf("constructor %d provenance = %+v", i, binding)
		}
	}

	supplied := NewLygerService(canonicalTestOptions()).NewCompilation([]byte(strings.Replace(source, "The App Reports.", "The App Reports `extra`.", 1)), "composition.l")
	supplied.Make()
	if supplied.Error == nil || !strings.Contains(supplied.Error.Error(), "unused arguments") {
		t.Fatalf("unused argument accepted: %v", supplied.Error)
	}
}

func TestSourceCompositionConstructsNativeFunction(t *testing.T) {
	source := "Define \"Echo|-es|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return <@Value@>;~|}<DEF>`.\n" +
		"Create \"Produce|-s|-d|--ing|--er\" for Processing a Generic `identity` Function of a New `value` Echoer with Inputs of \"value\" as `f64` and Outputs of `f64`.\n"
	c := compileDefinitionSource(t, source, "signature.l")
	instance := composeTestDefinition(t, c, "Produce")
	want := `W^FW{|Key: ~identity~, Inputs: ~&[Prop{Key: value, Type: f64}Prop]&~, Outputs: ~&[(f64)]&~|}^BOD^E{|Statement: ~return value;~|}`
	if instance.Expression != want {
		t.Fatalf("typed source construction = %s", instance.Expression)
	}
}

func TestStaticFunctionOwnsInvocation(t *testing.T) {
	source := "    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nReturn Value.\n\n" +
		"    Publicly create \"Supply|--ies|--ied|-ing|--ier\" as a Generic `supply` Function with No Inputs and Outputs of `f64`.\nReturn a New Echoer of 2.\n"
	c := compileDefinitionSource(t, source, "static.l")
	declaration := composeTestDefinition(t, c, "Echo")
	if declaration.definition == nil || declaration.Symbol != "Echo" || declaration.Span.Path != "static.l" {
		t.Fatalf("declaration provenance: %+v", declaration)
	}
	call := composeTestDefinition(t, c, "Supply")
	closure, err := definitionClosure(call)
	if err != nil {
		t.Fatal(err)
	}
	if len(closure) != 2 || closure[0].definition != declaration.definition || closure[0].Expression != declaration.Expression {
		t.Fatalf("invocation dependencies = %+v", closure)
	}
}

func TestStaticFunctionBindsLocalConstructor(t *testing.T) {
	source := "Define \"Subtract|-s|-ed|-ing|-or\" to `<DEF>DOB{|Key: ~<@Name@>~|}^DE{|Ops: ~&[Op{Type: Calculate, Operator: -, Operands: &[<@Left@>, <@Right@>]&}Op]&~|}<DEF>`.\n\n" +
		"    Publicly create \"Reduce|-s|-d|--ing|--er\" as a Generic Function with Inputs of \"left\" as `f64` and \"right\" as `f64` and Outputs of `f64`.\nCreate \"Final\" as a New Subtractor of Left and Right.\nReturn Final.\n"
	c := compileDefinitionSource(t, source, "locals.l")
	definition := composeTestDefinition(t, c, "Reduce")
	if !strings.Contains(definition.Expression, "Operands: &[left, right]&") || !strings.Contains(definition.Expression, "return __l_name_66696e616c;") {
		t.Fatalf("local constructor lost references: %s", definition.Expression)
	}
}

func TestStaticFunctionBranchComposition(t *testing.T) {
	source := "    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic Function with Inputs of \"flag\" as `bool` and \"left\" as `f64` and \"right\" as `f64` and Outputs of `f64`.\nIf Flag, Return Left, else Return Right.\n"
	c := compileDefinitionSource(t, source, "branch.l")
	testNativeDefinitionLibrary(t, c, "Choose", "branch", `#[path="src/branch.rs"] mod generated; fn main(){assert_eq!(generated::choose(true,1.0,2.0),1.0);assert_eq!(generated::choose(false,1.0,2.0),2.0);}`)
}

func TestStaticSignatureOwnsSelectedTypeDeclaration(t *testing.T) {
	source := "Define \"Carrier|-s|-like|----ying\" as `<DEF>HY{|Key: ~NativeCarrier~, Props: ~&[]&~|}<DEF>`.\n\n" +
		"    Publicly create \"Preserve|-s|-d|--ing|--er\" as a Generic Function with Inputs of \"value\" as Carrier and Outputs of Carrier.\nReturn Value.\n"
	c := compileDefinitionSource(t, source, "types.l")
	definition := composeTestDefinition(t, c, "Preserve")
	closure, err := definitionClosure(definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(closure) != 2 || closure[0].Symbol != "Carrier" || !strings.Contains(definition.Expression, "Type: NativeCarrier") || !strings.Contains(definition.Expression, "Outputs: ~&[(NativeCarrier)]&~") {
		t.Fatalf("signature declaration dependency lost: %+v", closure)
	}
}

func TestStaticFunctionReferenceOwnsDeclaration(t *testing.T) {
	source := "Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~<@Name@>~, Value: ~<@Value@>~|}<DEF>`.\n\n" +
		"    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nReturn Value.\n\n" +
		"    Publicly create \"Provide|-s|-d|--ing|--er\" as a Generic Function with No Inputs and Outputs of `fn(f64) -> f64`.\nCreate \"Callback\" as a New Holder of Echoer.\nReturn Callback.\n"
	c := compileDefinitionSource(t, source, "references.l")
	definition := composeTestDefinition(t, c, "Provide")
	closure, err := definitionClosure(definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(closure) != 2 || closure[0].Symbol != "Echo" || !strings.Contains(definition.Expression, "Value: ~echo~") {
		t.Fatalf("callback declaration dependency lost: %+v", closure)
	}
}

func TestStaticFunctionConditionalDeclaration(t *testing.T) {
	source := "Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~<@Name@>~, Value: ~<@Value@>~|}<DEF>`.\n\n" +
		"    Publicly create \"Choose|-s|----se|--ing|-r\" as a Generic Function with Inputs of \"flag\" as `bool` and \"value\" as `f64` and Outputs of `f64`.\nIf Flag, Create \"Result\" as a New Holder of Value and then Return Result.\nReturn Value.\n"
	c := compileDefinitionSource(t, source, "conditional.l")
	definition := composeTestDefinition(t, c, "Choose")
	if !strings.Contains(definition.Expression, "Value: ~value~") || !strings.Contains(definition.Expression, "return result;") {
		t.Fatal(definition.Expression)
	}
	testNativeDefinitionLibrary(t, c, "Choose", "conditional", `#[path="src/conditional.rs"]mod generated;fn main(){assert_eq!(generated::choose(true,7.0),7.0);assert_eq!(generated::choose(false,8.0),8.0);}`)
}

func TestConditionalResultIdentity(t *testing.T) {
	const header = nativeFamilyFunction + "    Publicly create \"Exercise|-s|-d|--ing|-r\" as a Generic `exercise` Function with Inputs of \"r#value\" as `f64` and Outputs of `f64`.\n"
	const local = "Create \"Value\" as a New Reader"
	for _, body := range []string{
		local + ".\nIf Value is 7, Return Value.\nReturn 8.",
		local + ".\nIf 7 is Value, Return Value.\nReturn 8.",
		"Read as \"Value\".\nIf Value is 7, Return Value.\nReturn 8.",
	} {
		t.Run(body, func(t *testing.T) {
			c := compileDefinitionSource(t, header+body+"\n", "locals.l")
			testNativeDefinitionLibrary(t, c, "Exercise", "locals", `#[path="src/locals.rs"]mod generated;fn main(){assert_eq!(generated::exercise(42.0),7.0);}`)
		})
	}
	for _, binding := range []string{"value", "<@Name@>", "<@Name|Label@>"} {
		hold := "Define \"Hold|-s|----eld|-ing|-er\" to `<DEF>OB{|Key: ~" + binding + "~, Value: ~<@Value@>~|}<DEF>`.\n"
		call := "Hold Value and 7."
		if binding == "value" {
			call = "Hold 7."
		}
		if _, err := compileDefinitionSource(t, hold+"\n"+strings.Replace(header, "r#value", "value", 1)+call+"\nReturn Value.\n", "shadow.l").ComposeDefinition("Exercise"); err == nil {
			t.Errorf("binding %s hid a live input", binding)
		}
	}
	for _, body := range []string{"If 1 is 1, " + local + ".\nReturn Value.", "If 1 is 1, " + local + ", else Return Value.\nReturn 1."} {
		if err := standaloneFunctionError(header + body + "\n\nCreate \"Demo\" as a New Basic App.\nDemo Prints `ok`.\n"); err == nil {
			t.Errorf("escaped local: %s", body)
		}
	}
}

func TestSourceSequenceComposesWithoutNesting(t *testing.T) {
	source := "Define \"Emit|-s|-ted|-ting|-ter\" to `<DEF>BOD^E{|Statement: ~println!(\"{}\", <@Value|Text@>);~|}<DEF>`.\n" +
		"Create \"Report|-s|-ed|-ing|-er\" for Processing a New Emitter of `first` and then Processing a New Emitter of `second`.\n\n" +
		"    Publicly create \"Notice|-s|-d|--ing|-r\" as a Generic Function with No Inputs and No Outputs.\nReport.\n"
	c := compileDefinitionSource(t, source, "sequence.l")
	generateTestLibrary(t, c, "Notice", "sequence")
	sequence := parseTestDefinition(t, `<DEF>W^<@Steps|Syllables@><DEF>`)
	modified := parseTestDefinition(t, `<DEF>BOD^W^<@Steps|Syllables@><DEF>`)
	leaf := DefinitionInstance{Expression: "BOD^E"}
	arguments := map[string]DefinitionArgument{"Steps": {Kind: "Syllables", Syllables: []string{leaf.Expression}, sequence: []DefinitionInstance{leaf}}}
	child := bindTestDefinition(t, modified, arguments)
	parent := bindTestDefinition(t, sequence, map[string]DefinitionArgument{"Steps": {Kind: "Syllables", Syllables: []string{child.Expression}, sequence: []DefinitionInstance{child}}})
	if child.sequence != nil || parent.Expression != "W^BOD^W^BOD^E" {
		t.Fatalf("non-sequence behavior was flattened: %+v", parent)
	}
}

func TestStaticFunctionDescriptorOwnsLocalTypeInputs(t *testing.T) {
	source := "\"Borrowing\" describes any Function as `<DEF>FW{|Func{Key: <@Name|Text@>, Inputs: <@Inputs|Props@>, Outputs: <@Outputs|Texts@>}Func, Lifetimes: ~'a~, GenericTypes: ~T: 'a~|}^(<@Process@>)<DEF>`.\n\n" +
		"    Publicly create \"Preserve|-s|-d|--ing|-r\" as a Generic Borrowing Function with Inputs of \"value\" as `&'a T` and Outputs of `&'a T`.\nReturn Value.\n"
	c := compileDefinitionSource(t, source, "generic.l")
	aml, _ := generateTestLibrary(t, c, "Preserve", "generic")
	for _, local := range []string{"Lifetimes: ~'a~", "GenericTypes: ~T: 'a~"} {
		if !strings.Contains(string(aml), local) {
			t.Fatalf("selected Function descriptor lost %s: %s", local, aml)
		}
	}
	for _, local := range []string{"Lifetimes: ~~", "GenericTypes: ~ ~", "Deferred: ~true~", "Lifetimes: ~'a~, Lifetimes: ~'b~"} {
		template := parseTestDefinition(t, `<DEF>FW{|Func{Key: "invalid", Inputs: &[]&, Outputs: []}Func, `+local+`|}^W<DEF>`)
		if _, err := template.Instantiate(nil); err == nil {
			t.Fatalf("invalid local input accepted: %s", local)
		}
	}
}

func TestSourceTypeSlotRetainsSelectedDeclaration(t *testing.T) {
	source := "Define \"Carrier|-s|-like|----ying\" as `<DEF>HY{|Key: ~NativeCarrier~, Props: ~&[]&~|}<DEF>`.\n" +
		"Define \"Buffer|-s|-like|-ing\" as `<DEF>MOB{|Key: ~<@Name@>~, Type: ~Vec<<@Element|Type@>>~|}^KY{|Key: ~Vec::new~|}<DEF>`.\n\n" +
		"    Publicly create \"Collect|-s|-ed|-ing|-or\" as a Generic Function with No Inputs and Outputs of `Vec<NativeCarrier>`.\nCreate \"Result\" as a New Buffer of Carrier.\nReturn Result.\n"
	c := compileDefinitionSource(t, source, "type-slot.l")
	aml, _ := generateTestLibrary(t, c, "Collect", "typed")
	if strings.Count(string(aml), "HY{|Key: ~NativeCarrier~") != 1 || !strings.Contains(string(aml), "Type: ~Vec<NativeCarrier>~") {
		t.Fatalf("selected type was quoted or lost its declaration: %s", aml)
	}
	template := parseTestDefinition(t, `<DEF>OB{|Key: ~value~, Type: ~<@Shape|Type@>~|}<DEF>`)
	value := bindTestDefinition(t, template, map[string]DefinitionArgument{"Shape": {Kind: "Text", Text: "Vec<u8>"}})
	if value.Expression != "OB{|Key: ~value~, Type: ~Vec<u8>~|}" {
		t.Fatal(value.Expression)
	}
	for _, invalid := range []DefinitionArgument{definitionReferenceArgument("runtime_value"), {Kind: "Text", Text: ""}, {Kind: "Definition", Definition: &DefinitionInstance{Expression: "BOD^E"}}, {Kind: "Text", Text: "&[]&~, Key: ~read"}} {
		if _, err := template.Instantiate(map[string]DefinitionArgument{"Shape": invalid}); err == nil {
			t.Fatalf("invalid type data accepted: %+v", invalid)
		}
	}
}

func TestSourceInvocationAtomOrderAndCardinality(t *testing.T) {
	template := parseTestDefinition(t, `<DEF>KY{|Key: ~selected~, Inputs: ~&[<@Values|Atoms@>]&~|}<DEF>`)
	for _, arguments := range [][]DefinitionArgument{nil, {{Kind: "Number", Text: "2"}, {Kind: "Text", Text: "a\nb"}, definitionReferenceArgument("last")}} {
		bindings, err := bindDefinitionArguments(template, arguments, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		instance := bindTestDefinition(t, template, bindings)
		expected := "KY{|Key: ~selected~, Inputs: ~&[]&~|}"
		if len(arguments) > 0 {
			expected = `KY{|Key: ~selected~, Inputs: ~&[2_f64, "a\nb", last]&~|}`
		}
		if instance.Expression != expected {
			t.Fatalf("source invocation changed argument bytes, order or count: %s", instance.Expression)
		}
	}
	bindings, err := bindDefinitionArguments(template, []DefinitionArgument{{Kind: "Definition", Definition: &DefinitionInstance{Expression: "BOD^E"}}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := template.Instantiate(bindings); err == nil {
		t.Fatal("executable composition accepted as an invocation metadata atom")
	}
}

func TestSourceNativeDeclarationOwnsConstituentTypes(t *testing.T) {
	source := "Define \"Value|-s|-like|--ing\" as `<DEF>HY{|Key: ~Value~, Props: ~&[]&~|}<DEF>`.\n" +
		"Define \"Layout|-s|-like|-ing\" as `<DEF>HY{|Key: ~Container~, Props: ~&[Prop{Key: value, Type: Option<<@Type|Type@>>}Prop]&~|}<DEF>`.\n" +
		"Define \"Container|-s|-like|---ing\" as a New Layout of Value.\n\n" +
		"    Publicly create \"Keep|-s|---pt|-ing|-er\" as a Generic Function with Inputs of \"value\" as Container and Outputs of Container.\nReturn Value.\n"
	c := compileDefinitionSource(t, source, "types.l")
	declaration := composeTestDefinition(t, c, "Keep")
	closure, err := definitionClosure(declaration)
	if err != nil {
		t.Fatal(err)
	}
	if len(closure) != 3 || closure[0].Symbol != "Value" || closure[1].Symbol != "Container" || closure[1].Span.Path != "types.l" {
		t.Fatalf("source constituent closure = %+v", closure)
	}
	if !strings.Contains(closure[1].Expression, "Type: Option<Value>") {
		t.Fatal(closure[1].Expression)
	}
	generateTestLibrary(t, c, "Keep", "types")
}
