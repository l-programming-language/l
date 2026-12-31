package Lyger

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/l-programming-language/l/lerrors"
)

func TestAliasVisibility(t *testing.T) {
	const alias = "Use Echo as \"Relay|-s|-ed|-ing|-er\".\n"
	const demo = "Create \"Demo\" as a New Basic App.\n"
	const app = demo + "Demo Uses Echo as \"Relay|-s|-ed|-ing|-er\".\n"
	for _, test := range []struct {
		source string
		cause  error
	}{
		{"If false, " + alias, lerrors.InvalidInput},
		{app, lerrors.UnresolvedReference},
		{"Create \"Tools\" as a Dictionary.\nCreate Tools's \"Demo\" as a New Basic App.\nTools's Demo Uses Echo as \"Relay|-s|-ed|-ing|-er\".\n", lerrors.UnresolvedReference},
		{alias, nil},
	} {
		c := compileDefinitionSource(t, identityFunction+test.source, "alias.l")
		_, err := c.ComposeDefinition("Relay")
		_, libErr := c.ComposeLibrary("Relay", "alias")
		for _, got := range []error{err, libErr} {
			if !errors.Is(got, test.cause) || got != nil && !strings.Contains(got.Error(), "Relay") {
				t.Errorf("export %s: want %v, got %v", test.source, test.cause, got)
			}
		}
	}
	for _, body := range []string{
		"Relay Message as \"Reply\".\nReturn Reply.",
		"Return a New Relayer of Message.",
		"Use Relay as \"Assist|-s|-ed|-ing|-er\".\nReturn a New Assister of Message.",
	} {
		wrap := functionSource("Wrap|-s|-ped|-ping|-per", `"Message" as Text`, "Text", body)
		for _, header := range []string{wrap, strings.NewReplacer("a New Function", "a Generic `wrapper` Function", "Text", "`&str`").Replace(wrap)} {
			distributionNegative(t, identityFunction+"If false, "+alias+"\n"+header, "Relay is not definitely assigned", lerrors.InvalidInput)
			distributionNegative(t, identityFunction+app+"\n"+header, "Relay", lerrors.UnresolvedReference)
		}
	}
	distributionNegative(t, identityFunction+app+`Use it as "Assist|-s|-ed|-ing|-er".`, "Relay", lerrors.UnresolvedReference)
	distributionNegative(t, identityFunction+app+"Create \"Other\" as a New Basic App.\nOther Prints a New Relayer of `bad`.", "Relayer", lerrors.UnresolvedReference)
	distributionNegative(t, identityFunction+demo+"Demo Relays `early` as \"Reply\" and then Uses Echo as \"Relay|-s|-ed|-ing|-er\".", "Relays", lerrors.UnresolvedReference)
	distributionNegative(t, selectFunction+demo+"Demo Uses Stored as \"Relay|-s|-ed|-ing|-er\".\nDemo Selects as \"Stored\".", "Stored is not definitely assigned", lerrors.InvalidInput)
	requireDistributionFrontend(t, identityFunction+strings.ReplaceAll(app, "Demo", "Relay")+"Relay Prints a New Relayer of `owner`.", nil)
}

func TestDictionaryLibraryOwnsDeclarationDependencies(t *testing.T) {
	source := "Create \"Words\" as a Dictionary.\n\n" +
		"    Publicly create \"Echo|-es|-ed|-ing|-er\" as a Generic Function with Inputs of \"value\" as `f64` and Outputs of `f64`.\nReturn Value.\n\n" +
		"    Publicly create Words's \"Supply|--ies|--ied|-ing|--ier\" as a Generic Function with No Inputs and Outputs of `f64`.\nCreate \"Result\" as a New Echoer of 2.\nReturn Result.\n\n" +
		"    Publicly create \"Ignore|-s|-d|--ing|-r\" as a Generic `unused` Function with No Inputs and Outputs of `f64`.\nReturn 3.\n"
	bad := compileDefinitionSource(t, strings.Replace(source, "Return 3.", "If true, Return 3.", 1), "unused.l")
	if aml, err := bad.ComposeLibrary("Words", "runtime"); err == nil || !strings.Contains(err.Error(), "does not return") || aml != nil {
		t.Fatalf("partial return in unused Function: %v, %s", err, aml)
	}
	c := compileDefinitionSource(t, source, "library.l")
	aml, bundle := generateTestLibrary(t, c, "Words", "runtime")
	if !bytes.Contains(aml, []byte(`"Kind":"lib"`)) || strings.Count(string(aml), "Key: ~echo~") != 1 || bytes.Contains(aml, []byte("unused")) {
		t.Fatalf("library lost selected declaration closure: %s", aml)
	}
	var generated []byte
	for i, paths := range bundle.MapArrays {
		for j, path := range paths {
			if path == "/src/runtime.rs" {
				generated = bundle.ByteArrays[i][j]
			}
		}
	}
	if len(generated) == 0 || !bytes.Contains(generated, []byte("fn echo(")) || bytes.Contains(generated, []byte("fn unused(")) {
		t.Fatalf("normal AML library did not render selected declarations: %s", generated)
	}
}

func TestDeclarationClosureRejectsConflictingExpansions(t *testing.T) {
	rec := &record{ID: "selected"}
	first := DefinitionInstance{Symbol: rec.ID, definition: rec, Expression: "W"}
	second := first
	second.Expression = "W^E"
	if _, err := definitionClosure(first, second); err == nil {
		t.Fatal("conflicting expansions of one canonical declaration were accepted")
	}
	result, err := definitionClosure(first, first)
	if err != nil || len(result) != 1 {
		t.Fatalf("identical repeated dependency: %v, %v", result, err)
	}
}
