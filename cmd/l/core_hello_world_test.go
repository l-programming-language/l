//go:build darwin || linux

package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	distribution "github.com/l-programming-language/l"
	nativetest "github.com/l-programming-language/l/internal/testsupport/native"
	"github.com/l-programming-language/l/lerrors"
	Logiceme "github.com/l-programming-language/l/logiceme"
	Lyger "github.com/l-programming-language/l/lyger"
)

const checkFlag = "    Publicly create \"Check|-s|-ed|-ing|-er\" as a New Function with Inputs of \"Flag\" as Truth and No Outputs.\n"

const fetch = `    Publicly create "Fetch|-es|-ed|-ing|-er" as a New Function with No Inputs and Outputs of Text.
Print ` + "`once`" + `.
Return ` + "`fetched`" + `.

`

const nativeWrap = "\n    Publicly create \"Wrap|-s|-ped|-ping|-per\" as a Generic `wrapper` Function with No Inputs and No Outputs.\n"

const ordinaryWrap = `
    Publicly create "Wrap|-s|-ped|-ping|-per" as a New Function with No Inputs and No Outputs.
`

const echo = `    Publicly create "Echo|-es|-ed|-ing|-er" as a New Function with Inputs of "Value" as Text and Outputs of Text.
Return Value.

`

const copies = `Create "Value" as a New Fetcher.
Define "First" as Value.
Create "Second" as Value.
"Third" is Value.
Use Value as "Alias".
Print Value and First and Second and Third and Alias.
Define "Nested" as a New Text of a New Fetcher.
Use Nested as "Alpha" and then Use Alpha as "Beta" and then Print Beta.
` + "Print `after`.\n\nCreate \"Demo\" as a New Basic App.\nDemo Wraps.\n"

const copied = "once\nfetched\nfetched\nfetched\nfetched\nfetched\nonce\nfetched\nafter\n"

func TestCoreHelloWorld(t *testing.T) {
	greet, err := os.ReadFile("../../demo/greet/main.l")
	if err != nil {
		t.Fatal(err)
	}
	greeting, _, _ := strings.Cut(string(greet), "Create")
	for _, test := range []struct{ name, source, output string }{
		{"copies", fetch + nativeWrap + copies, copied},
		{"closed-actor", fetch + "Create \"Report|-s|-ed|-ing|-er\" for Printing any Text and then Printing a New Fetcher.\nCreate \"Demo\" as a New Basic App.\nDemo Reports `first`.\n", "first\nonce\nfetched\n"},
		{"ordinary-copies", fetch + ordinaryWrap + copies, copied},
		{"relations", fetch + echo + `Create "Demo" as a New Basic App.
Demo Prints a New Echoer of a New Fetcher.
Demo Prints a New Echoer using a New Fetcher.
`, "once\nfetched\nonce\nfetched\n"},
		{"coordinated", "Create \"Wrap|-s|-ped|-ping|-per\" for Printing `a` and `b`.\nCreate \"Demo\" as a New Basic App.\nDemo Wraps.\n", "a\nb\n"},
		{"natural", string(greet), "Ada\nBea\n"},
		{"app-alias", echo + `    Publicly create "Relay|-s|-ed|-ing|-er" as a New Function with Inputs of "Value" as Text and Outputs of Text.
Return ` + "`global`" + `.

Create "Demo" as a New Basic App.
The App Prints a New Relayer of ` + "`forward`" + `.
Demo Uses Echo as "Relay|-s|-ed|-ing|-er" and then Uses Relay as "Assist|-s|-ed|-ing|-er" and then Assists ` + "`local`" + ` as "Reply" and then Prints Reply.
Use Demo as "Other".
Other Relays ` + "`verb`" + ` as "Returned" and then Prints Returned.

    Other Prints a New Assister of ` + "`again`" + `.
` + ordinaryWrap + "Print a New Relayer of `outer`.\n\nDemo Wraps.\n", "forward\nlocal\nverb\nagain\nglobal\n"},
		{"shadow", greeting + `    Publicly create "Announce|-s|-d|--ing|--er" as a New Function with Inputs of "Message" as Text and No Outputs.
Print ` + "`WRONG`" + `.

Use Greet as "Welcome|-s|-d|--ing|--er".

    Publicly create "Wrap|-s|-ped|-ping|-per" as a New Function with Inputs of "Greet" as Announce and No Outputs.
Welcome ` + "`RIGHT`" + `.

Create "Demo" as a New Basic App.
Demo Wraps Announce.
`, "RIGHT\n"},
		{"collisions", greeting + `Use Greet as "Welcome|-s|-d|--ing|--er".

    Publicly create "Main|-s|-ed|-ing|-er" as a New Function with Inputs of "Greet" as Text and Outputs of Text.
Welcome Greet.
Return Greet.

    Publicly create "__l_name_main|-s|-ed|-ing|-er" as a New Function with No Inputs and No Outputs.
Print ` + "`ALT`" + `.

    Publicly create "__l_nested_0|-s|-ed|-ing|-er" as a New Function with No Inputs and No Outputs.
Print ` + "`LAST`" + `.

Create "Demo" as a New Basic App.
Demo Mains ` + "`MAIN`" + ` as "Saved".
Demo __l_name_mains.
Demo __l_nested_0s.
`, "MAIN\nALT\nLAST\n"},
		{"wrapper", strings.ReplaceAll(strings.Replace(string(greet), "Create \"Demo", "Create \"Relay|-s|-ed|-ing|-er\" for Greeting any Text.\nCreate \"Demo", 1), "App Greets", "App Relays"), "Ada\nBea\n"},
		{"callback", echo + `    Publicly create "Apply|--ies|--ied|-ing|--ier" as a New Function with Inputs of "Replay|-s|-ed|-ing|-er" as Echo and "Message" as Text and No Outputs.
Replay Message as "Nested".
Print Nested.

    Publicly create "Compare|-s|-d|--ing|--er" as a New Function with Inputs of "Replay|-s|-ed|-ing|-er" as Echo and Outputs of Text and Text.
Return Echoer of ` + "`first`" + ` and Replayer of ` + "`second`" + `.

    Publicly create "Pair|-s|-ed|-ing|-er" as a New Function with No Inputs and Outputs of Text and Number.
Print ` + "`once`" + `.
Return ` + "`done`" + ` and 7.

    Publicly create "Select|-s|-ed|-ing|-or" as a New Function with No Inputs and Outputs of Echo.
Return Echo.

    Publicly create "Deliver|-s|-ed|-ing|-er" as a New Function with Inputs of "Message" as Text and No Outputs.
Echo a New Echoer of Message as "Reply".
Apply a New Selector and Reply.

Use Echo as "Reflect|-s|-ed|-ing|-or".
Create "Demo" as a New Basic App.
The App Pairs as "Reply" and "Count".
Demo Selects as "Relay|-s|-ed|-ing|-er".
Demo Relays Reply as "Forwarded".
Demo Applies Reflect and Forwarded.
Demo Applies a New Selector and Reply.
Demo Prints a New Echoer of Reply.
Demo Echoes a New Echoer of Reply as "Again".
Demo Delivers Again.
Demo Compares Echo as "Left" and "Right".
Demo Prints Left and then Prints Right.
Demo Selects as "Target" and then Uses Target as "Assist|-s|-ed|-ing|-er" and then Assists ` + "`x`" + ` as "X" and then Prints X.
Demo Selects as "Stored".
Demo Uses it as "Repeat|-s|-ed|-ing|-er".
Demo Repeats ` + "`y`" + ` as "Y" and then Uses Y as "Copy" and then Prints Copy.
`, "once\ndone\ndone\ndone\ndone\nfirst\nsecond\nx\ny\n"},
		{"pronoun", greeting + "Create \"Demo\" as a New Basic App.\nIt Greets `hello`.\nDefine \"Message\" as `again`.\nDemo Prints it.\nDefine \"Copy\" as a New Text of it.\nDemo Prints Copy.\n", "hello\nagain\nagain\n"},
		{"negation", checkFlag + "If not Flag, Print `not`.\nIf Flag is No true, Print `no`.\n\n" +
			"Create \"Demo\" as a New Basic App.\nDefine \"Data\" as true.\nDefine \"Copy\" as Data.\n" +
			"Demo Checks Copy.\nDemo Prints `then`.\nDemo Checks false.\n", "then\nnot\nno\n"},
		{"forward", fetch + `Create "Report|-s|-ed|-ing|-er" for Printing any Text.
Create "Demo" as a New Basic App.
Demo Reports a New Fetcher.
`, "once\nfetched\n"},
		{"ordered-actions", greeting + fetch + `Create "Report|-s|-ed|-ing|-er" for Printing any Text and then Greeting it.
Create "Relay|-s|-ed|-ing|-er" for Greeting any Text and then Printing it.
Create "Wrap|-s|-ped|-ping|-per" for Reporting a New Fetcher and a New Fetcher and then Printing ` + "`end`" + `.
Create "Demo" as a New Basic App.
Demo Reports a New Fetcher.
Demo Relays a New Fetcher.
Demo Wraps.
`, strings.Repeat("once\nfetched\nfetched\n", 4) + "end\n"},
		{"typed-wrapper", fetch + greeting + `Create "Relay|-s|-ed|-ing|-er" for Greeting any Text.
Create "Report|-s|-ed|-ing|-er" for Relaying any Text.

    Publicly create "Wrap|-s|-ped|-ping|-per" as a New Function with Inputs of "Message" as Text and No Outputs.
Report Message.
Report Message and ` + "`two`" + `.
Print Message and ` + "`three`" + `.
Define "Copy" as a New Text of Message.
Print Copy.
Fetch as "Prior".
Define "Second" as a New Text of it.
Define "Saved" as a New Text of Prior.
Print Second and Saved.

Create "Demo" as a New Basic App.
Demo Wraps ` + "`hello`.\n", "hello\nhello\ntwo\nhello\nthree\nhello\nonce\nfetched\nfetched\n"},
		{"local-alias", greeting + `    Publicly create "Wrap|-s|-ped|-ping|-per" as a New Function with Inputs of "Message" as Text and No Outputs.
Use Greet as "Welcome|-s|-d|--ing|--er".
Welcome Message.

Create "Demo" as a New Basic App.
Demo Wraps ` + "`hello`.\n", "hello\n"},
		{"text-boundary", `    Publicly create "Pair|-s|-ed|-ing|-er" as a New Function with Inputs of "First" as Text and "Second" as Text and Outputs of Text and Text.
Return a New Text of First and Second.

Create "Demo" as a New Basic App.
Demo Pairs a New Text of ` + "`one` and `two`" + ` as "Left" and "Right".
Demo Prints Left and then Prints Right.
`, "one\ntwo\n"},
		{"active-overlap", "Create \"Fold|-|-ed|-ing|-er\" for Printing any Text.\nCreate \"Overlap\" as a New Basic App.\nOverlap Fold `first`.\nThe App Fold `second`.\n", "first\nsecond\n"},
		{"literal", "Create \"Hello\" as a New Basic App.\nThe App Prints `Hello World!`.\n", "Hello World!\n"},
		{"binding", "\"message\" is `Rain, \"quoted\" snow 雪!`.\nCreate \"Weather\" as a New Basic App.\nThe App Prints message.\n", "Rain, \"quoted\" snow 雪!\n"},
		{"ordered", "Create \"Lines\" as a New Basic App.\nThe App Prints `first` and then Prints `second`.\n", "first\nsecond\n"},
		{"constructed-text", "Create \"Relay|-s|-ed|-ing|-er\" for Printing a New Text of any Text.\n" +
			"Use Print as \"Display|-s|-ed|-ing|-er\".\nCreate \"Lines\" as a New Basic App.\n" +
			"Lines Prints a New Text of `  snow 雪*\nsecond line  ` and then Displays a New Text of ``.\n" +
			"Lines Relays a New Text of a New Text of `nested`.\n", "  snow 雪*\nsecond line  \n\nnested\n"},
		{"declared-text", "Define \"first\" as a New Text of `  \\\\雪  `.\nUse first as \"copy\".\n" +
			"\"second\" is a New Text of copy.\nCreate \"Lines\" as a New Basic App.\n" +
			"Lines Prints second and then Prints a New Text of copy.\n", "  \\\\雪  \n  \\\\雪  \n"},
		{"borrowed-text", "    Publicly create \"Relay|-s|-ed|-ing|-er\" as a Generic `relay` Function with Inputs of \"Message\" as `&str` and No Outputs.\n" +
			"Print a New Text of Message.\n\nCreate \"Lines\" as a New Basic App.\nLines Relays `borrowed 雪`.\n", "borrowed 雪\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, "main.l")
			if err := os.WriteFile(path, []byte(test.source), 0600); err != nil {
				t.Fatal(err)
			}
			compiler := newCompiler(&cliData{jobType: "build", mainPath: path})
			compiler.initialize()
			generated := compiler.process()
			if compiler.err != nil || generated == nil {
				t.Fatalf("generate standalone App: %v", compiler.err)
			}
			assertCoreBundle(t, generated)
			nativetest.RecordBundle(t, "core-hello-world", generated.Sources)
			var stdout, stderr bytes.Buffer
			if status := run(context.Background(), []string{"build", "--output-dir", directory, path}, &stdout, &stderr); status != 0 {
				t.Fatalf("CLI build status %d: stdout=%q stderr=%q", status, stdout.String(), stderr.String())
			}
			executable := filepath.Join(directory, "main")
			if stdout.String() != executable+"\n" || stderr.Len() != 0 {
				t.Fatalf("CLI output: stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
			checkPublishedApp(t, executable, test.output)
		})
	}
}

func checkPublishedApp(t *testing.T, executable, expected string) {
	t.Helper()
	nativetest.AssertNativeArtifact(t, executable)
	var manifest generationManifest
	generation := nativetest.ReadPublishedGeneration(t, executable, &manifest)
	if len(manifest.Apps) != 1 {
		t.Fatalf("published App inventory: %+v", manifest.Apps)
	}
	app := manifest.Apps[0]
	if app.SHA256 != nativetest.NativeArtifactHash(t, executable) || app.SHA256 != nativetest.NativeArtifactHash(t, filepath.Join(filepath.Dir(generation), app.Executable)) {
		t.Fatal("published entry is not the compiled App artifact")
	}
	actual, diagnostics, err := nativetest.RuntimeExecution.Run(t, executable, filepath.Dir(executable), nil)
	if err != nil || string(actual) != expected || len(diagnostics) != 0 {
		t.Fatalf("App execution: %v stdout=%q stderr=%q; want %q", err, actual, diagnostics, expected)
	}
}

func assertCoreBundle(t *testing.T, generated *generatedProgram) {
	t.Helper()
	if len(generated.Sources.ByteArrays) != 1 || len(generated.Sources.MapArrays) != 1 {
		t.Fatalf("expected one real App bundle: %v", generated.Sources.MapArrays)
	}
	for index, name := range generated.Sources.MapArrays[0] {
		data := generated.Sources.ByteArrays[0][index]
		for _, retired := range []string{"runtime::", "tokio", "support/runtime", "mod runtime", "Storage"} {
			if strings.Contains(name, retired) || bytes.Contains(data, []byte(retired)) {
				t.Errorf("%s contains retired support %q", name, retired)
			}
		}
	}
	for _, origin := range generated.Compilation.Compilation.SourceOrigins {
		if strings.HasPrefix(origin.Name, "stdlib/") || strings.Contains(origin.Name, "/storage/") || strings.HasSuffix(origin.Name, "/prelude.l") {
			t.Errorf("standalone source loaded retired resource %s", origin.Name)
		}
	}
}

func TestConditionalVisibility(t *testing.T) {
	for _, wrap := range []string{ordinaryWrap, nativeWrap} {
		for _, join := range []string{", else ", ".\n"} {
			for _, body := range []string{
				`Use Fetch as "Relay|-s|-ed|-ing|-er"` + join + `Relay as "V" and then Print V.`,
				"Define \"Secret\" as `never`" + join + "Print Secret.",
			} {
				source := fetch + wrap + "If false, " + body + "\n\nCreate \"Demo\" as a New Basic App.\nDemo Wraps.\n"
				if compiler := coreSourceCompiler(distribution.Files(), source); compiler.process() != nil || compiler.err == nil || !strings.Contains(compiler.err.Error(), "not definitely assigned") {
					t.Errorf("out-of-scope declaration in %s: %v", source, compiler.err)
				}
			}
		}
	}
}

func TestCoreHelloWorldRejectsRuntimeEffects(t *testing.T) {
	const greet = "\n    Publicly create \"Greet|-s|-ed|-ing|-er\" as a New Function with No Inputs and No Outputs.\nPrint `hidden`.\n\n"
	for _, action := range []string{
		"Hello is Hello's Output.", "\n" + fetch + "Hello is a New Fetcher and then Prints `after`.",
		strings.Replace(greet, "No Inputs", "Inputs of \"Name\" as Text", 1) + "Hello is Greeted `Ada`.", greet + nativeWrap + "Hello's Output Greets.\n\nHello Wraps.",
		nativeWrap + "Define \"Saved\" as Hello's Output.\nPrint `after`.\n\nHello Wraps.",
		"\n" + fetch + nativeWrap + "Define \"Saved\" as a New List of a New Fetcher.\nPrint `after`.\n\nHello Wraps.",
		"Create \"Repeat|-s|-ed|-ing|-er\" for Processing No Printer.\nHello Repeats `visible`.",
		"Create \"Repeat|-s|-ed|-ing|-er\" for Processing a New Printer from Hello's Output.\nHello Repeats `visible`.",
		"\n" + fetch + "Create \"Repeat|-s|-ed|-ing|-er\" for Processing a New Printer from a New Fetcher.\nHello Repeats `visible`.",
		strings.Replace(nativeWrap, "Function with", "Function of a New Text from Hello's Output with", 1) + "Print `after`.\n",
		"Build Hello.", "Run Hello.", "Stop Hello.", "Await Hello.", "Start Hello.", "Execute Hello.",
		"No Hello Prints `hidden`.", "No It Prints `hidden`.",
		"Hello from Hello's Error Prints `hidden`.", "It from Hello's Output Prints `hidden`.",
		greet + "No Hello Greets.", greet + "Use Hello as \"Other\".\nIt from Hello's Output Greets.",
		strings.Replace(greet, "create ", "create No ", 1) + "Hello Greets.",
		greet + `Use Greet as No "Welcome|-s|-d|--ing|--er".`,
		"\n" + fetch + `Use a New Fetcher as "Task|-s|-like|-ing".`,
		`Use Print as "Display|-s|-ed|-ing|-er" from Hello's Error.`,
		"Define No \"Data\" as 7.", "No \"Data\" is 7.",
		`"Data" from Hello's Output is 7.`, "\n" + fetch + `"Data" of a New Fetcher is 7.`,
		"Define \"Data\" as 7.\nDefine \"Copy\" as Data from Hello's Output.",
		"Define \"Data\" as 7.\n\"Copy\" is No Data.",
		"Define \"Copy\" as No 7.", "Define \"Copy\" as No true.",
		"Define \"Flag\" as true.\nDefine \"Copy\" as No Flag from Hello's Error.",
		"Define \"Other\" as No Hello from Hello's Error.\nOther Prints `hidden`.",
		"\n" + checkFlag + "If No Flag, Print `hidden`.\n\nHello Checks true.",
		"Define \"Message\" as `hello`.\nDefine \"Name\" as No Message from Hello's Output.\nHello Prints Name.",
		"Define \"Message\" as `hello`.\nDefine \"Name\" as Message from Hello's Error.\nHello Prints Name.",
		"Hello Prints a New Text from Hello's Output.", "Hello Prints a New Text of Hello's Output.",
		"Hello Prints Text from Hello's Output.", "Hello Prints No Text.", "Hello Prints No `hidden`.",
		"Hello Not Prints `hidden`.", "Hello is Not Printed `hidden`.", "Hello Less Prints `hidden`.",
		"Hello Prints `left` or Prints `right`.", "Hello Prints `left` and then Not Prints `right`.",
		"Use Print as \"Display|-s|-ed|-ing|-er\".\nHello Not Displays `hidden`.",
		"Create \"Relay|-s|-ed|-ing|-er\" for Not Printing any Text.\nHello Relays `hidden`.",
		"Create \"Relay|-s|-ed|-ing|-er\" for Printing any Text or then Printing it.\nHello Relays `hidden`.",
		"Create \"Relay|-s|-ed|-ing|-er\" for Printing any Text.\nHello Relays a New Text from Hello's Output.",
		"Create \"Relay|-s|-ed|-ing|-er\" for Printing any Text from Hello's Output.\nHello Relays `hidden`.",
		"Show Hello's Output.", "Show `outside`.", "Exit.",
		"Create \"Second\" as a New Basic App.\nThe App Prints `second`.",
	} {
		t.Run(action, func(t *testing.T) {
			compiler := coreSourceCompiler(distribution.Files(), "Create \"Hello\" as a New Basic App.\nThe App Prints `inside`.\n"+action+"\n")
			if generated := compiler.process(); generated != nil || compiler.err == nil {
				t.Fatalf("runtime effect was silently discarded: %s", action)
			}
			if !errors.Is(compiler.err, lerrors.Unsupported) {
				t.Fatalf("expected explicit unsupported diagnostic, got %v", compiler.err)
			}
		})
	}
	compiler := coreSourceCompiler(distribution.Files(), "\"message\" is `no application`.\n")
	if compiler.process() != nil || !errors.Is(compiler.err, lerrors.Unsupported) {
		t.Fatalf("source without an App: %v", compiler.err)
	}
}

type coreResourceOverride struct {
	fs.FS
	core []byte
}

func (resources coreResourceOverride) Open(name string) (fs.File, error) {
	if name == "builtins/eng/core.l" {
		if resources.core == nil {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
		return fstest.MapFS{name: {Data: resources.core}}.Open(name)
	}
	return resources.FS.Open(name)
}

func coreSourceCompiler(resources fs.FS, source string) *compiler {
	options := Lyger.Options{Resources: resources}
	return &compiler{
		cli: &cliData{jobType: "build", mainPath: "standalone.l"}, options: options,
		lyger: Lyger.NewLygerService(options), log: Logiceme.NewLogicemeService(resources), mainBytes: []byte(source),
	}
}

func TestCoreHelloWorldUsesSelectedPrint(t *testing.T) {
	core, err := fs.ReadFile(distribution.Files(), "builtins/eng/core.l")
	if err != nil {
		t.Fatal(err)
	}
	mutated := bytes.Replace(core, []byte("println!"), []byte("eprintln!"), 1)
	if bytes.Equal(core, mutated) {
		t.Fatal("core Print has no selected native println call")
	}
	compiler := coreSourceCompiler(coreResourceOverride{FS: distribution.Files(), core: mutated}, "Create \"Hello\" as a New Basic App.\nThe App Prints `selected`.\n")
	generated := compiler.process()
	if compiler.err != nil || generated == nil {
		t.Fatalf("selected core compilation: %v", compiler.err)
	}
	if !bytes.Contains(generated.Sources.ByteArrays[0][0], []byte("eprintln!")) {
		t.Fatal("Print did not instantiate the selected core definition")
	}
	compiler = coreSourceCompiler(coreResourceOverride{FS: distribution.Files()}, "Create \"Hello\" as a New Basic App.\nThe App Prints `selected`.\n")
	if compiler.process() != nil || compiler.err == nil {
		t.Fatal("missing core definitions unexpectedly compiled")
	}
	if !strings.Contains(compiler.err.Error(), "builtins/eng/core.l") {
		t.Fatalf("missing selected core lost its resource diagnostic: %v", compiler.err)
	}
	compiler = coreSourceCompiler(distribution.Files(), "Create \"Hello\" as a New Basic App.\nThe App Logs `private`.\n")
	if compiler.process() != nil || compiler.err == nil {
		t.Fatal("private Print implementation leaked into the implicit vocabulary")
	}
}
