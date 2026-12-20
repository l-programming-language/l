package Lyger

import (
	"slices"
	"strconv"
	"strings"
)

// definitionArgKind classifies the built-in argument forms at interpretation
// boundaries. Public argument kinds and source slot types retain their strings.
type definitionArgKind uint8

const (
	definitionArgInvalid definitionArgKind = iota
	definitionArgText
	definitionArgNumber
	definitionArgTruth
	definitionArgNull
	definitionArgSyllable
	definitionArgSyllables
	definitionArgProps
	definitionArgTexts
	definitionArgDefinition
	definitionArgKindCount
)

var definitionArgKinds = [definitionArgKindCount]string{
	definitionArgText: "Text", definitionArgNumber: "Number", definitionArgTruth: "Truth",
	definitionArgNull: "Null", definitionArgSyllable: "Syllable", definitionArgSyllables: "Syllables",
	definitionArgProps: "Props", definitionArgTexts: "Texts", definitionArgDefinition: "Definition",
}

func (kind definitionArgKind) Valid() bool {
	return kind > definitionArgInvalid && kind < definitionArgKindCount
}

func (kind definitionArgKind) String() string {
	if kind >= definitionArgKindCount {
		return "definitionArgKind(" + strconv.Itoa(int(kind)) + ")"
	}
	return definitionArgKinds[kind]
}

// Constructor binding recognizes canonical spelling without broadening source
// function and variadic slot acceptance.
func parseDefinitionArgKindExact(raw string) (definitionArgKind, bool) {
	i := slices.Index(definitionArgKinds[1:], raw) + 1
	return definitionArgKind(i), i != 0
}

// Rendering historically compares strings.ToLower results. EqualFold accepts
// additional Unicode equivalents and would change reference-slot behavior.
func parseDefinitionArgKindFolded(raw string) (definitionArgKind, bool) {
	folded := strings.ToLower(raw)
	i := slices.IndexFunc(definitionArgKinds[1:], func(name string) bool { return strings.ToLower(name) == folded }) + 1
	return definitionArgKind(i), i != 0
}

func (kind definitionArgKind) scalar() bool {
	return kind >= definitionArgText && kind <= definitionArgNull
}

// Only stored scalars can supply literal source-call arguments.
func (k valueType) DefinitionArgKind() (definitionArgKind, bool) {
	if kind, _ := parseDefinitionArgKindExact(k.String()); kind.scalar() {
		return kind, true
	}
	return definitionArgInvalid, false
}
