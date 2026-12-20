package Lyger

import (
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// runtimeTypeRef refines the existing representation tag; source identity is
// canonical declaration identity, never a displayed name or Rust source text.
type runtimeTypeRef struct {
	Kind            valueType
	Element         *runtimeTypeRef
	Definition      *record
	Inputs, Outputs []runtimeTypeRef
}

func (a runtimeTypeRef) equal(b runtimeTypeRef) bool {
	return a.Kind == b.Kind && a.Definition == b.Definition && (a.Element == b.Element || a.Element != nil && b.Element != nil && a.Element.equal(*b.Element)) &&
		slices.EqualFunc(a.Inputs, b.Inputs, runtimeTypeRef.equal) && slices.EqualFunc(a.Outputs, b.Outputs, runtimeTypeRef.equal)
}

func canonicalRuntimeType(ref runtimeTypeRef, aliases map[*record]*record) (runtimeTypeRef, error) {
	var err error
	if ref.Definition != nil {
		ref.Definition, err = canonicalRecord(ref.Definition, aliases)
		if err != nil {
			return ref, err
		}
	}
	if ref.Element != nil {
		element, err := canonicalRuntimeType(*ref.Element, aliases)
		if err != nil {
			return ref, err
		}
		ref.Element = &element
	}
	for _, types := range []*[]runtimeTypeRef{&ref.Inputs, &ref.Outputs} {
		copy := append([]runtimeTypeRef(nil), (*types)...)
		for i := range copy {
			copy[i], err = canonicalRuntimeType(copy[i], aliases)
			if err != nil {
				return ref, err
			}
		}
		*types = copy
	}
	return ref, nil
}

func (a runtimeTypeRef) accepts(b runtimeTypeRef) bool {
	return a.Kind == valueThing || a.equal(b)
}

// These are semantic value categories. Their analysis does not prescribe a
// native representation or require a runtime implementation.
func runtimeValueKind(kind valueType) bool {
	switch kind {
	case valueText, valueNumber, valueTruth, valueBytes, valueNull, valueThing,
		valueList, valueMap, valuePointer, valueError, valueApp, valueFunction:
		return true
	default:
		return false
	}
}

func recordRuntimeType(rec *record) (runtimeTypeRef, error) {
	kind, err := instructionType(rec)
	if err != nil {
		return runtimeTypeRef{}, err
	}
	if rec.runtimeType != nil {
		if rec.runtimeType.Kind != kind {
			return runtimeTypeRef{}, lerrors.Internal.Errorf("record %s has inconsistent runtime type", rec.ID)
		}
		return *rec.runtimeType, nil
	}
	result := runtimeTypeRef{Kind: kind}
	if kind == valueList || kind == valueMap || kind == valuePointer {
		result.Element = &runtimeTypeRef{Kind: valueThing}
	}
	return result, nil
}

func (s *semanticProgram) sourceType(object *objectGram) (runtimeTypeRef, error) {
	typ, err := sourceTypeFromObject(object)
	if err != nil {
		return runtimeTypeRef{}, err
	}
	return canonicalRuntimeType(typ, s.Aliases)
}

// Only the element type may qualify a signature. Runtime reads also use
// sourceTypeFromObject, but their owner and key belong to the instruction.
func (t runtimeTypeRef) checkSignature(item *objectGram) error {
	p := item.phrase
	if t.Element == nil || p == nil {
		return item.checkScalar()
	}
	if err := item.checkReference(item.name != nil || item.clause != nil || p.phrase != nil || len(p.clauses) != 0 ||
		len(p.prepositions) != 1 || !p.prepositions[0].hasRole("preposition", "definement.definitive") || len(p.orderedObjects()) != 1); err != nil {
		return err
	}
	return t.Element.checkSignature(p.obj)
}

func sourceTypeFromObject(object *objectGram) (runtimeTypeRef, error) {
	if object == nil || object.noun == nil {
		return runtimeTypeRef{}, lerrors.TypeMismatch.Errorf("missing runtime type")
	}
	if object.noun.binding != nil {
		rec := object.noun.binding.Record
		if rec.isFunction() && rec.Value.Applicative.Function.Source != nil {
			return rec.Value.Applicative.Function.Source.signature(), nil
		}
		if rec != nil && rec.runtimeType != nil && rec.runtimeType.Kind == valueFunction {
			return *rec.runtimeType, nil
		}
	}
	name := string(object.noun.rawBytes)
	index := slices.IndexFunc(valueTypeNames[:], func(s string) bool { return strings.EqualFold(s, name) })
	if index <= 0 {
		return runtimeTypeRef{}, lerrors.TypeMismatch.Errorf("unknown runtime type %s", name)
	}
	kind := valueType(index)
	if !runtimeValueKind(kind) {
		return runtimeTypeRef{}, lerrors.TypeMismatch.Errorf("%s is a source structure, not a runtime type", kind)
	}
	result := runtimeTypeRef{Kind: kind}
	if kind == valueFunction && object.noun.binding != nil {
		result.Definition = object.noun.binding.Record
	}
	if kind == valueList || kind == valueMap || kind == valuePointer {
		result.Element = &runtimeTypeRef{Kind: valueThing}
		if object.phrase != nil && object.phrase.obj != nil && runtimeReadPhrase(object) != object.phrase {
			element, err := sourceTypeFromObject(object.phrase.obj)
			if err != nil {
				return result, err
			}
			result.Element = &element
		}
	}
	return result, nil
}

// Only closed scalar signatures can cross the standalone Function boundary.
// Other signatures retain their language types for semantic checking.
func (t runtimeTypeRef) nativeSignature(scope string) (inputs, outputs []string, lifetime string) {
	hasText := func(t runtimeTypeRef) bool { return t.Kind == valueText }
	text := "&str"
	if slices.ContainsFunc(t.Outputs, hasText) {
		if first := slices.IndexFunc(t.Inputs, hasText); first < 0 {
			text = "&'static str"
		} else if slices.ContainsFunc(t.Inputs[first+1:], hasText) {
			lifetime = scope
			text = "&" + scope + " str"
		}
	}
	typ := func(t runtimeTypeRef) string {
		switch t.Kind {
		case valueText:
			return text
		case valueNumber:
			return "f64"
		case valueTruth:
			return "bool"
		case valueFunction:
			in, out, lt := t.nativeSignature(scope + "a")
			if slices.Contains(in, "") || slices.Contains(out, "") {
				return ""
			}
			if lt != "" {
				lt = "for<" + lt + "> "
			}
			return lt + "fn(" + strings.Join(in, ", ") + ") -> (" + strings.Join(out, ", ") + ")"
		}
		return ""
	}
	for _, input := range t.Inputs {
		inputs = append(inputs, typ(input))
	}
	for _, output := range t.Outputs {
		outputs = append(outputs, typ(output))
	}
	return inputs, outputs, lifetime
}
