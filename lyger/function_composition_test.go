package Lyger

import (
	"bytes"
	Logiceme "github.com/l-programming-language/l/logiceme"
	"strings"
	"testing"
)

func TestCanonicalFunctionDefinitionsOwnEmission(t *testing.T) {
	const core = "builtins/eng/core.l"
	const marker = "'selected_function"
	files := dictionaryIndexFilesystem(t)
	original := bytes.ReplaceAll(files[core].Data, []byte("Return"), []byte("Finish"))
	from := []byte("}Func|}")
	if bytes.Count(original, from) != 1 {
		t.Fatal("mutation must select exactly the core Function composition")
	}
	selected := bytes.Replace(original, from, []byte("}Func, Lifetimes: ~"+marker+"~|}"), 1)
	files[core].Data = bytes.Clone(selected)
	result, err := NewLygerService(Options{Resources: files}).Compile([]byte("Create \"Child\" as a New Basic App.\nThe App Prints `selected`.\n"), "selected-function.l")
	requireFrontendSuccess(t, err)
	units, err := result.ApplicationUnits()
	if err != nil || len(units) != 1 {
		t.Fatalf("standalone App units: %v, %v", units, err)
	}
	bundle, err := Logiceme.NewLogicemeService(files).Evaluate(units[0].BackendAML)
	requireFrontendSuccess(t, err)
	if !bytes.Contains(units[0].BackendAML, []byte(marker)) || !strings.Contains(generatedRustSource(bundle), marker) {
		t.Fatal("selected Function definition did not control App AML and Rust")
	}
	if !bytes.Equal(files[core].Data, selected) {
		t.Fatal("generation mutated selected source")
	}
}
