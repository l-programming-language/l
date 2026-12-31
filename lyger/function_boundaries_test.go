package Lyger

import (
	"strings"
	"testing"
)

func TestFunctionParameterCannotEscapeIntoAppBody(t *testing.T) {
	for _, parameterType := range []string{"Text", "Echo"} {
		t.Run(parameterType, func(t *testing.T) {
			source := distributionCorePrefix + "\n" + identityFunction + "    Publicly create \"Own|-s|-ed|-ing|-er\" as a New Function with Inputs of \"Argument\" as " + parameterType + " and No Outputs.\nCreate \"Child\" as a New Basic App.\nThe App Prints Argument.\nReturn.\n"
			c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
			if c.Error == nil || !strings.Contains(c.Error.Error(), "runtime value Argument cannot be captured by an App body") {
				t.Fatalf("dynamic Function parameter escaped child process: %v", c.Error)
			}
		})
	}
}

func TestFunctionSignatureMalformedSourceRejects(t *testing.T) {
	for _, source := range []string{
		"    Publicly create \"Break|-s|---oke|-ing|-er\" as a New Function with Inputs of \"Value\" as Text and \"Value\" as Text and No Outputs.\nReturn.\n",
		"    Publicly create \"Break|-s|---oke|-ing|-er\" as a New Function with Inputs of \"Value\" as UnknownType and No Outputs.\nReturn.\n",
		"    Publicly create \"Break|-s|---oke|-ing|-er\" as a New Function with Inputs of \"Value\" and Outputs of Text.\nReturn Value.\n",
		"Call `not a function` as \"Result\".\n",
		identityFunction + "Echo `value` as \"First\" and \"Second\".\n",
		identityFunction + "Show Value.\n",
	} {
		t.Run(source, func(t *testing.T) {
			c := compileMemberResolutionSource(t, memberResolutionSource{main: source})
			if c.Error == nil {
				t.Fatal("malformed Function source accepted")
			}
		})
	}
}

func TestUncalledFunctionCannotExtendApp(t *testing.T) {
	const app = "Create \"Demo\" as a New Basic App.\nDemo Prints `ok`.\n\n"
	for _, copy := range []string{`Use Demo as "Other".`, `Define "Other" as Demo.`, `Create "Other" as Demo.`, `"Other" is Demo.`} {
		service := NewLygerService(canonicalTestOptions())
		result, err := service.Compile([]byte(app+copy+"\nOther Prints `visible`.\n"), "copy.l")
		if err != nil || len(result.Compilation.Semantics.Apps) != 1 || result.Compilation.Semantics.Apps[0].ID != "Demo" {
			t.Errorf("%s changed canonical App identity: %v", copy, err)
		}
		for _, subject := range []string{"Other", "It", "The App"} {
			source := app + functionSource("Wrap|-s|-ped|-ping|-per", "", "", copy+"\n"+subject+" Prints `escaped`.")
			if _, err := service.Compile([]byte(source), "escape.l"); err == nil || !strings.Contains(err.Error(), "outer App") {
				t.Errorf("%s via %s: got %v", copy, subject, err)
			}
		}
	}
}

func TestFunctionOperandRead(t *testing.T) {
	const label = `"Reflect|-s|-ed|-ing|-or"`
	for _, decl := range []string{"Use No Read as " + label, "Define " + label + " as No Read", "Create " + label + " as Read with No Outputs"} {
		source := nativeFamilyFunction + decl + ".\n" + exerciseHeader + "Return a New Reflector.\n"
		c := NewLygerService(canonicalTestOptions()).NewCompilation([]byte(source), "copy.l")
		c.Make()
		if _, err := c.ComposeLibrary("Exercise", "copy"); err == nil {
			t.Errorf("ignored qualifier in %s", decl)
		}
	}
	prefix := identityFunction + functionSource("Apply|--ies|--ied|-ing|--ier", `"Replay|-s|-ed|-ing|-er" as Echo`, "", "Print a New Replayer of `ok`.")
	const app = "Create \"Demo\" as a New Basic App.\n"
	for _, expr := range []string{"Echoer from Demo's Output", "Echoer with No Outputs", "No Echo", "No Echoer"} {
		for _, body := range []string{
			app + "Demo Applies " + expr + ".\n",
			functionSource("Wrap|-s|-ped|-ping|-per", "", "", "Apply "+expr+".") + app + "Demo Wraps.\n",
			functionSource("Wrap|-s|-ped|-ping|-per", `"Replay|-s|-ed|-ing|-er" as Echo`, "Text", "Define \"Reflect|-s|-ed|-ing|-or\" as "+strings.Replace(expr, "Echo", "Replay", 1)+".\nReturn a New Reflector of `ok`.") + app + "Demo Wraps Echo as \"Textual\".\nDemo Prints Textual.\n",
		} {
			if _, err := NewLygerService(canonicalTestOptions()).Compile([]byte(prefix+body), "read.l"); err == nil {
				t.Errorf("ignored %s", body)
			}
		}
	}
}
