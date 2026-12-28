package Lyger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/l-programming-language/l/lerrors"
)

const definitionMarker = "<DEF>"

// Preserve native string data through logeme's markup and content processing.
var logemeTextEscaper = strings.NewReplacer(
	"|", `\x7c`,
	"~", `\x7e`,
	"  ", `\x20\x20`,
	"(/", `(\x2f`,
)

// definitionFrame separates source framing from the still-encoded body.
// Empty or nested bodies remain the semantic parser's responsibility.
type definitionFrame struct {
	Body   string
	Quoted bool
}

func splitDefinitionFrame(raw string) (definitionFrame, bool) {
	frame := definitionFrame{}
	body := raw
	if strings.HasPrefix(body, "`") {
		if len(body) < 2 || !strings.HasSuffix(body, "`") {
			return frame, false
		}
		frame.Quoted = true
		body = body[1 : len(body)-1]
	}
	width := len(definitionMarker)
	if len(body) < 2*width || !strings.HasPrefix(body, definitionMarker) || !strings.HasSuffix(body, definitionMarker) {
		return frame, false
	}
	frame.Body = body[width : len(body)-width]
	return frame, true
}

// DefinitionSlot describes a named argument in source order. An empty Type is
// a reference to an already instantiated definition, not an implicit Text.
type DefinitionSlot struct {
	Name string
	Type string
}

type DefinitionProperty struct {
	Key   string
	Type  string
	Value *DefinitionArgument
}

// DefinitionArgument separates source text from generated expressions and
// preserves collection cardinality. Text contains the unquoted scalar value.
// Syllables and Definition contain expressions that were already instantiated.
type DefinitionArgument struct {
	Kind         string
	Text         string
	Syllables    []string
	Props        []DefinitionProperty
	Texts        []string
	Definition   *DefinitionInstance
	reference    string
	callable     *callableReference
	pending      *callableReference // Staging a result does not consume it.
	tuple        bool
	lifetime     string
	atoms        *[]DefinitionArgument
	typeAtom     string
	formal       *definitionParameter // exact source declaration parameter, carried only by its invocation
	processType  *DefinitionArgument  // declared type of a structured Process input; never an executable operand
	sequence     []DefinitionInstance
	source       SourceSpan
	dependencies []DefinitionInstance
}

type DefinitionBinding struct {
	Slot    DefinitionSlot
	Kind    string
	Emitted string
	Sources []SourceSpan
}

// DefinitionInstance owns fresh output and an argument ledger. Expression is
// a glyph expression; Words preserves an explicit word/sentence grouping.
type DefinitionInstance struct {
	arms               *definitionArms // a supplied sequence of patterns and bodies
	pattern            string          // native Calculation in a keyed selection
	fixedCalls         []string        // bare host calls retained when a Process is passed to a pattern
	returns            bool            // selected Return on every path through this composition
	call               *callableReference
	inputs             []DefinitionArgument // lexical parameters awaiting a structured pattern/iteration owner
	result             *DefinitionArgument
	before             []DefinitionInstance
	Symbol             string  // source-defined spelling, retained for diagnostics
	definition         *record // canonical nominal identity, set by semantic instantiation
	Original           []byte
	Span               SourceSpan
	OriginalExpression string
	Expression         string
	Words              [][]string
	Bindings           []DefinitionBinding
	Dependencies       []DefinitionInstance
	sequence           []DefinitionInstance // retained children of a verified pure W sequence
}

type definitionPart struct {
	text string
	slot *DefinitionSlot
}

// DefinitionTemplate retains the raw source prototype. Instantiation uses its
// parsed private parts and never substitutes into or updates the prototype.
type DefinitionTemplate struct {
	call           *DefinitionTemplate
	exit           string
	scopedLabels   map[string]bool
	scopedIndex    string
	dynamicFrame   bool
	Original       []byte
	Span           SourceSpan
	Slots          []DefinitionSlot
	parts          []definitionPart
	shape          string // ungrouped single expression, before substitution
	words          [][][]definitionPart
	signatureSlots map[string]string
	metadataSlots  map[string]bool // present for metadata, true for an invocation target
	fixedCalls     []string        // named free calls without a Callable slot
	fixedLabels    []string        // native declarations outside the Label allocator
	bindingSlots   []string
	patterns       []string // potential native bindings in a pattern or iteration
	storedSlots    []string
	storedValue    string              // exact value transfer, without native expression text
	operand        string              // expression consumed by a named binding
	branches       [][]definitionChild // direct children of each keyed selection
	calculation    *definitionChild
	selection      bool // the root is a keyed selection
	paired         bool // this template supplies the patterns and bodies
	dependencies   []DefinitionInstance
}

// ParseDefinitionTemplate accepts a raw source literal or definitionMarker-framed content.
// Markerless content is accepted for the existing lexeme.Value representation.
func ParseDefinitionTemplate(raw []byte, span SourceSpan) (*DefinitionTemplate, error) {
	template := newDefinitionTemplate(raw, span)
	body := strings.TrimSpace(string(raw))
	frame, framed := splitDefinitionFrame(body)
	if strings.HasPrefix(body, "`") {
		if len(body) < 2 || !strings.HasSuffix(body, "`") {
			return nil, template.failure(lerrors.Syntax.Errorf("unterminated definition literal"))
		}
		body = body[1 : len(body)-1]
	}
	if strings.Contains(body, definitionMarker) {
		if !framed {
			return nil, template.failure(lerrors.Syntax.Errorf("definition requires paired %s markers", definitionMarker))
		}
		body = frame.Body
		if strings.Contains(body, definitionMarker) {
			return nil, template.failure(lerrors.Syntax.Errorf("nested %s markers", definitionMarker))
		}
	}
	return template.parseBody(body)
}

func newDefinitionTemplate(raw []byte, span SourceSpan) *DefinitionTemplate {
	return &DefinitionTemplate{Original: bytes.Clone(raw), Span: span, metadataSlots: make(map[string]bool), scopedLabels: make(map[string]bool)}
}

func (template *DefinitionTemplate) parseBody(body string) (*DefinitionTemplate, error) {
	body = decodeDefinitionEscapes(body)
	if strings.TrimSpace(body) == "" {
		return nil, template.failure(lerrors.Syntax.Errorf("empty definition"))
	}
	var err error
	if strings.HasPrefix(strings.TrimSpace(body), "{") {
		var roles map[string]string
		if err := uniqueIndexKeys(json.NewDecoder(strings.NewReader(body))); err != nil || json.Unmarshal([]byte(body), &roles) != nil ||
			len(roles) != 3 || roles["declaration"] == "" || roles["call"] == "" || !validFamilySpelling(roles["exit"]) {
			return nil, template.failure(lerrors.Syntax.Errorf("expected unique declaration, call and exit roles"))
		}
		body, template.exit = roles["declaration"], roles["exit"]
		call := newDefinitionTemplate([]byte(roles["call"]), template.Span)
		call.parts, err = call.parseParts(roles["call"])
		if err != nil || len(call.Slots) != 2 || call.Slots[0].Type != "Callable" || call.Slots[1].Type != "Atoms" || !call.checkedCall() {
			return nil, template.failure(lerrors.Syntax.Errorf("call requires a Callable key and terminal Atoms inputs"))
		}
		template.call = call
	}
	if raw, array := strings.CutPrefix(strings.TrimSpace(body), "["); array {
		var words [][]string
		if strings.HasPrefix(strings.TrimSpace(raw), "[") {
			err = json.Unmarshal([]byte(body), &words)
		} else {
			var word []string
			err = json.Unmarshal([]byte(body), &word)
			if len(word) > 0 {
				words = [][]string{word}
			}
		}
		if err != nil {
			return nil, template.failure(lerrors.Syntax.Errorf("definition grouping: %w", err))
		}
		if len(words) == 0 {
			return nil, template.failure(lerrors.Syntax.Errorf("empty definition grouping"))
		}
		template.words = make([][][]definitionPart, 0, len(words))
		for _, word := range words {
			if len(word) == 0 {
				return nil, template.failure(lerrors.Syntax.Errorf("empty word in definition grouping"))
			}
			var parsedWord [][]definitionPart
			for _, syllable := range word {
				parts, err := template.parseParts(syllable)
				if err != nil {
					return nil, err
				}
				parsedWord = append(parsedWord, parts)
			}
			template.words = append(template.words, parsedWord)
		}
	} else {
		template.parts, err = template.parseParts(body)
		if err != nil {
			return nil, err
		}
	}
	if template.call != nil {
		if _, err := template.signatureArguments(&constructionNode{}); err != nil {
			return nil, template.failure(err)
		}
	}
	for _, slot := range template.Slots {
		if slot.Type == "Callable" {
			return nil, template.failure(lerrors.Syntax.Errorf("Callable is restricted to the call role"))
		}
	}
	return template, nil
}

// IsFunction identifies a root Func metadata structure, independent of the
// source-defined word's name or grammatical part of speech.
func (t *DefinitionTemplate) IsFunction() bool { return t.signatureSlots != nil }

// Signature values bind the source slots occupying Func fields. A second Text
// slot does not silently acquire the callable's name merely because its type fits.
func (t *DefinitionTemplate) signatureArguments(node *constructionNode) (map[string]DefinitionArgument, error) {
	if len(t.signatureSlots) != 3 {
		return nil, lerrors.Syntax.Errorf("callable declaration requires a signature and one body")
	}
	if node.signature != nil && (slices.Contains(node.Outputs, "") || slices.ContainsFunc(node.Inputs, func(input DefinitionProperty) bool { return input.Type == "" })) {
		return nil, lerrors.Unsupported.Errorf("Function %s requires runtime storage", node.Name)
	}
	values := map[string]DefinitionArgument{
		"Key": {Kind: "Text", Text: node.Name, lifetime: node.lifetime}, "Inputs": {Kind: "Props", Props: node.Inputs}, "Outputs": {Kind: "Texts", Texts: node.Outputs},
	}
	bindings := make(map[string]DefinitionArgument)
	for _, slot := range t.Slots[:len(t.Slots)-1] {
		field := t.signatureSlots[slot.Name]
		if field == "" && slot.Type == "Type" {
			continue
		}
		value, exists := values[field]
		if !exists || slot.Type != value.Kind {
			return nil, lerrors.Unsupported.Errorf("unsupported function slot %s: %s", slot.Name, slot.Type)
		}
		bindings[slot.Name] = value
		delete(values, field)
	}
	if len(values) != 0 {
		return nil, lerrors.Syntax.Errorf("incomplete callable signature")
	}
	return bindings, nil
}

func (t *DefinitionTemplate) failure(err error) error {
	if err == nil {
		return nil
	}
	err = fmt.Errorf("definition: %w", err)
	if t.Span.Path != "" {
		return t.Span.wrapError(err)
	}
	return err
}

// Only the source's quote/backslash escapes are decoded here. Native expression
// escapes such as \n remain text in the template, and arguments are not decoded
// again when instantiated.
var decodeDefinitionEscapes = strings.NewReplacer(`\\`, `\`, `\"`, `"`, "\\`", "`").Replace

// Check the actual operands of a named KY, allowing a provider marker before
// the callable. A slot inside a comment cannot authorize another target.
func (t *DefinitionTemplate) checkedCall() bool {
	if len(t.parts) != 5 {
		return false
	}
	head, _, _ := strings.Cut(t.shape, "<@")
	prefix, rest, _ := strings.Cut(head, "{|")
	key, before, _ := strings.Cut(rest, ":")
	after, inputs, _ := strings.Cut(t.parts[2].text, "~")
	_, tail, _ := strings.Cut(t.shape, "<@"+t.Slots[1].Name+"|Atoms@>")
	if strings.TrimSpace(prefix) != "KY" || strings.TrimSpace(key) != "Key" || strings.Join(strings.Fields(inputs), "") != ",Inputs:~&[" || strings.TrimSpace(tail) != "]&~|}" {
		return false
	}
	before, ok := strings.CutPrefix(strings.TrimSpace(before), "~")
	return ok && callKey(before+"@"+after) == "@"
}

// Grouping and provider markers do not change which native name is called.
func callKey(key string) string {
	key = strings.TrimSpace(key)
	for {
		switch {
		case strings.HasPrefix(key, "(") && strings.HasSuffix(key, ")"):
			key = strings.TrimSpace(key[1 : len(key)-1])
		case strings.HasPrefix(key, "/*"):
			comment, tail, ok := strings.Cut(key[2:], "*/")
			if !ok || strings.Contains(comment, "/*") {
				return key
			}
			key = strings.TrimSpace(tail)
		default:
			return key
		}
	}
}

func (c *Compilation) fixedCall(key string, labels []string) bool {
	if strings.Contains(key, "::") {
		return !slices.ContainsFunc(strings.Split(strings.TrimPrefix(key, "::"), "::"), func(part string) bool {
			return part != "self" && part != "Self" && part != "super" && part != "crate" && !validDefinitionNativeName(part)
		})
	}
	if !validDefinitionNativeName(key) || key == "_" {
		return false
	}
	// Rust normalizes identifiers. Require qualification when non-ASCII
	// spellings in this scope cannot be distinguished by byte comparison.
	name := strings.TrimPrefix(key, "r#")
	ascii := utf8.RuneCountInString(name) == len(name)
	conflict := func(local string) bool {
		local = strings.TrimPrefix(local, "r#")
		plain := utf8.RuneCountInString(local) == len(local)
		return name == local || !ascii && !plain || ascii != plain && strings.EqualFold(name, local)
	}
	for local, visible := range c.definitionUsed {
		if visible && conflict(local) {
			return false
		}
	}
	return !slices.ContainsFunc(labels, conflict)
}

// A bare pattern can introduce a binding. In a constructor only the
// payload binds. Process labels already have a checked lexical owner.
func scopedPattern(value string) string {
	value = callKey(strings.Trim(value, " ~&[]"))
	if owner, payload, ok := strings.Cut(value, "("); ok && !strings.Contains(owner, "@") {
		value = callKey(strings.TrimSuffix(payload, ")"))
	}
	_, role := slotLabel(value)
	_, numericErr := strconv.ParseInt(value, 0, 64)
	_, quotedErr := strconv.Unquote(value)
	if role == "Label" || value == "_" || value == "true" || value == "false" || numericErr == nil || quotedErr == nil {
		return ""
	}
	return value
}

// A declaration takes a whole label, never a name assembled from data.
func (t *DefinitionTemplate) bindingPattern(value string) {
	for _, part := range strings.Split(strings.Trim(value, " ~&[]"), ",") {
		label := callKey(part)
		if label == "_" {
			continue
		}
		if name, role := slotLabel(label); name != "" && (role == "" || role == "Label") {
			t.bindingSlots = append(t.bindingSlots, name)
		} else {
			t.fixedLabels = append(t.fixedLabels, label)
		}
	}
}

func (t *DefinitionTemplate) parseParts(source string) ([]definitionPart, error) {
	// Classify the same glyphs that rendering sees. Keep original parts for
	// source fidelity and defer malformed-expression errors to instantiation.
	grouped, _, err := groupDefinition(source, false)
	if err != nil {
		grouped = source
	}
	children, err := t.readChildren(grouped, true, true)
	if err != nil {
		return nil, t.failure(err)
	}
	if t.words == nil {
		t.shape = strings.TrimSpace(grouped)
		t.selection = len(children) == 1 && strings.HasPrefix(t.shape, "BOG^GI{|") && len(t.branches) > 0
		if len(children) > 1 && children[0].calculation {
			t.branches = append(t.branches, children)
			t.paired = true
		}
	}
	var parts []definitionPart
	for {
		text, rest, found := strings.Cut(source, "<@")
		parts = append(parts, definitionPart{text: text})
		if !found {
			if strings.Contains(text, "@>") {
				return nil, t.failure(lerrors.Syntax.Errorf("slot closing marker has no opening marker"))
			}
			return parts, nil
		}
		label, remaining, ok := strings.Cut(rest, "@>")
		if !ok {
			return nil, t.failure(lerrors.Syntax.Errorf("unterminated parameter slot"))
		}
		source = remaining
		name, role, typed := strings.Cut(label, "|")
		if !definitionName(name) || typed && !definitionName(role) {
			return nil, t.failure(lerrors.Syntax.Errorf("invalid parameter slot %q", label))
		}
		slot := DefinitionSlot{Name: name, Type: role}
		if i := slices.IndexFunc(t.Slots, func(p DefinitionSlot) bool { return p.Name == name }); i < 0 {
			t.Slots = append(t.Slots, slot)
		} else if t.Slots[i].Type != role {
			return nil, t.failure(lerrors.TypeMismatch.Errorf("parameter %q has conflicting types", name))
		}
		parts = append(parts, definitionPart{slot: &slot})
	}
}

func slotLabel(text string) (string, string) {
	if len(text) < 4 || !strings.HasPrefix(text, "<@") || !strings.HasSuffix(text, "@>") || strings.Count(text, "@>") != 1 {
		return "", ""
	}
	name, role, _ := strings.Cut(text[2:len(text)-2], "|")
	return name, role
}

// A keyed GI pairs Calculations with Operations in category order. Keep
// inline children and supplied definitions in the same structural positions.
type definitionChild struct {
	slot, call, statement string
	calculation           bool
	children              []definitionChild
}

func (t *DefinitionTemplate) readChildren(group string, top, storage bool) ([]definitionChild, error) {
	parts, _, err := definitionFields(strings.TrimPrefix(group, "("), '*')
	if err != nil {
		return nil, err
	}
	children := make([]definitionChild, len(parts))
	for i, part := range parts {
		child := &children[i]
		chain, err := splitDefinitionFields(part, '^')
		if err != nil {
			return nil, err
		}
		glyph, metadata, hasFields := strings.Cut(strings.TrimSpace(chain[0]), "{|")
		metadata = strings.TrimSuffix(metadata, "|}")
		tail := strings.TrimSpace(strings.Join(chain[1:], "^"))
		glyph = strings.TrimSpace(glyph)
		child.slot, _ = slotLabel(glyph)
		if storage && !top && child.slot != "" {
			t.storedSlots = append(t.storedSlots, child.slot)
		}
		root := top && t.words == nil && len(parts) == 1
		child.calculation = glyph == "E" || glyph == "GE"
		if root && child.calculation {
			t.calculation = child
		}
		call := glyph == "KY" || glyph == "KYC"
		t.dynamicFrame = t.dynamicFrame || strings.Contains(glyph, "/*|") || hasFields && strings.Contains(glyph, "<@")
		fields, local, err := splitDefinitionFunction(strings.TrimSpace(metadata))
		signature := err == nil && fields != nil
		var signatureSlots map[string]string
		if !signature {
			fields, _, err = definitionFields(metadata, '~')
			if err != nil {
				return nil, err
			}
		} else {
			if root && !call {
				t.signatureSlots = make(map[string]string)
				if body, role := slotLabel(tail); glyph == "FW" && len(fields) == 3 && body != "" && role == "" && !strings.Contains(metadata, tail) {
					signatureSlots = t.signatureSlots
				}
			}
			fields = append(fields, local)
		}
		var key, callee string
		var receiver, keyed bool
		for i, field := range fields {
			name, value, _ := strings.Cut(field, ":")
			t.dynamicFrame = t.dynamicFrame || strings.Contains(name, "/*|")
			// The field boundary uses the untrimmed key, as in AML.
			if i == 0 || signature || strings.HasPrefix(value, " ~") && name != "" && !strings.ContainsAny(name, " ,{}\n~") {
				key = strings.TrimSpace(name)
				t.dynamicFrame = t.dynamicFrame || strings.Contains(key, "<@")
				atom := strings.Trim(value, " ~")
				switch {
				case signatureSlots != nil && i < 3:
					if slot, _ := slotLabel(strings.TrimSpace(value)); slot != "" {
						signatureSlots[slot] = key
					}
				case call && key == "Key":
					callee = atom
					if signature && strings.HasPrefix(callee, `"`) {
						callee, err = strconv.Unquote(callee)
						if err != nil {
							return nil, lerrors.Syntax.Errorf("invalid Func name: %w", err)
						}
					}
				case (strings.HasSuffix(glyph, "OB") || glyph == "BO") && (key == "Key" || key == "Keys"):
					t.bindingPattern(value)
					if root && (glyph == "MOB" || glyph == "DOB") && key == "Key" {
						if _, role := slotLabel(atom); role == "Label" || atom != "_" && validDefinitionNativeName(atom) {
							t.operand, _ = slotLabel(tail)
						}
					}
				case root && glyph == "OB" && key == "Value" && tail == "":
					t.storedValue, _ = slotLabel(atom)
				case glyph == "GI" && key == "Key":
					keyed = true
				case glyph == "E" && key == "Statement":
					child.statement = atom
				case (glyph == "X" || glyph == "CX" || glyph == "OG" || glyph == "DOG") && (key == "Key" || key == "Index" || key == "Keys"):
					t.patterns = append(t.patterns, scopedPattern(value))
				case key == "Receiver":
					receiver = true
				}
			}
			for _, text, more := strings.Cut(field, "<@"); more; _, text, more = strings.Cut(text, "<@") {
				slot, _, _ := strings.Cut(text, "@>")
				name, role, _ := strings.Cut(slot, "|")
				t.metadataSlots[name] = t.metadataSlots[name] || call && key == "Key"
				if (glyph == "O" || glyph == "OB") && (key == "Value" || key == "Values") ||
					storage && glyph == "E" && key == "Statement" {
					t.storedSlots = append(t.storedSlots, name)
				}
				if role == "Label" && (glyph == "E" || strings.HasSuffix(glyph, "X") && (key == "Key" || key == "Index")) {
					t.scopedLabels[name] = true
					if key == "Index" {
						t.scopedIndex = name
					}
				}
			}
		}
		if !receiver && callee != "" && !strings.Contains(callee, "<@") {
			child.call = callKey(callee)
			t.fixedCalls = append(t.fixedCalls, child.call)
		}
		if tail != "" {
			child.children, err = t.readChildren(tail, false, glyph == "DOB" || glyph == "DO" || storage && glyph == "GE")
			if err != nil {
				return nil, err
			}
			if keyed {
				t.branches = append(t.branches, child.children)
			}
		}
	}
	return children, nil
}

func (child definitionChild) resolve(bindings map[string]DefinitionArgument) (string, []string) {
	if d := bindings[child.slot].Definition; d != nil {
		return d.pattern, d.fixedCalls
	}
	var calls []string
	if child.call != "" {
		calls = append(calls, child.call)
	}
	text := child.statement
	for _, part := range child.children {
		statement, nested := part.resolve(bindings)
		if child.calculation && (!strings.HasPrefix(statement, "/*") || callKey(statement) != "") {
			text += " " + statement
		}
		calls = append(calls, nested...)
	}
	return strings.TrimSpace(text), calls
}

func definitionName(name string) bool {
	return !slices.ContainsFunc(strings.Split(name, "."), func(part string) bool { return !grammarName(part) })
}

// O with a final B declares a named definition. A callable's Key is an
// operand, even when it happens to occupy the first metadata slot.
func (t *DefinitionTemplate) hasDeclarationName() bool {
	head, _, found := strings.Cut(t.shape, "<@")
	form, metadata, _ := strings.Cut(head, "{|")
	key, value, _ := strings.Cut(metadata, ":")
	key, value = strings.TrimSpace(key), strings.TrimSpace(value)
	return found && strings.HasSuffix(strings.TrimSpace(form), "OB") && !strings.ContainsAny(form, "^*(") && (key == "Key" && value == "~" || key == "Keys" && value == "~&[")
}

func (t *DefinitionTemplate) valueSlot(slot DefinitionSlot) bool {
	_, metadata := t.metadataSlots[slot.Name]
	kind, _ := parseDefinitionArgKindFolded(slot.Type)
	return metadata && (slot.Type == "" || slot.Type == "Atoms" || slot.Type == "Callable" || strings.ToLower(slot.Type) == "thing" || kind.scalar())
}

func (t *DefinitionTemplate) wraps(form string) bool {
	return len(t.parts) == 3 && strings.HasPrefix(t.shape, form+"<@") && strings.HasSuffix(t.shape, "@>")
}

func (t *DefinitionTemplate) identitySlot() *DefinitionSlot {
	if t.wraps("") && (t.parts[1].slot.Type == "" || strings.EqualFold(t.parts[1].slot.Type, "Syllable")) {
		return t.parts[1].slot
	}
	return nil
}

// Instantiate binds every slot by name. Values are emitted only at parsed slot
// locations, so a replacement never reinterprets argument text as another slot.
func (t *DefinitionTemplate) Instantiate(bindings map[string]DefinitionArgument) (DefinitionInstance, error) {
	instance := DefinitionInstance{fixedCalls: slices.Clone(t.fixedCalls), Original: bytes.Clone(t.Original), Span: t.Span, Dependencies: append([]DefinitionInstance(nil), t.dependencies...)}
	if t.calculation != nil {
		instance.pattern, _ = t.calculation.resolve(bindings)
	}
	if t.dynamicFrame {
		return DefinitionInstance{}, t.failure(lerrors.TypeMismatch.Errorf("definition slots require fixed glyph and field names"))
	}
	if len(t.Slots) == 2 && t.Slots[0].Type == "Callable" {
		target, _ := bindings[t.Slots[0].Name].boundResult()
		arguments := bindings[t.Slots[1].Name]
		if arguments.atoms == nil {
			return DefinitionInstance{}, t.failure(lerrors.TypeMismatch.Errorf("Atoms requires an ordered metadata atom list"))
		}
		if err := target.validateCallable(*arguments.atoms); err != nil {
			return DefinitionInstance{}, t.failure(err)
		}
		instance.call = target.callable
	}
	values := make(map[string]string, len(t.Slots))
	var lifetime string
	identity, word := t.identitySlot() != nil, t.wraps("W^")
	if t.hasDeclarationName() && len(t.Slots) > 0 {
		if name := bindings[t.Slots[0].Name]; name.reference != "" {
			instance.result = &name
		}
	}
	for _, slot := range t.Slots {
		argument, ok := bindings[slot.Name]
		if !ok {
			return DefinitionInstance{}, t.failure(lerrors.InvalidInput.Errorf("missing parameter %q", slot.Name))
		}
		if t.signatureSlots[slot.Name] == "Key" {
			lifetime = argument.lifetime
		}
		target, metadata := t.metadataSlots[slot.Name]
		if target && slot.Type != "Callable" {
			return DefinitionInstance{}, t.failure(lerrors.TypeMismatch.Errorf("Function call target requires a checked Callable slot"))
		}
		if slot.Type == "Type" {
			if !metadata {
				return DefinitionInstance{}, t.failure(lerrors.TypeMismatch.Errorf("Type slots require native metadata"))
			}
			var err error
			argument, err = argument.nativeType()
			if err != nil {
				return DefinitionInstance{}, t.failure(fmt.Errorf("parameter %q: %w", slot.Name, err))
			}
		} else if metadata || identity && argument.Definition != nil && argument.Definition.result != nil {
			var before []DefinitionInstance
			argument, before = argument.boundResult()
			instance.before = append(instance.before, before...)
			for _, prior := range before {
				instance.fixedCalls = append(instance.fixedCalls, prior.fixedCalls...)
			}
		} else if argument.Definition != nil {
			instance.before = append(instance.before, argument.Definition.before...)
		}
		rendered := argument
		stored := slot.Name == t.operand || slices.Contains(t.storedSlots, slot.Name)
		if word && slot.Type == "Syllables" {
			rendered, instance.sequence = argument.orderedSequence()
			instance.returns = slices.ContainsFunc(instance.sequence, func(step DefinitionInstance) bool { return step.returns })
		} else if child := argument.Definition; child != nil && !identity && !metadata {
			var err error
			if slot.Name == t.operand || stored && child.pattern != "" {
				argument.pending = child.call
				err = child.checkOperand()
				if err == nil && child.result != nil {
					err = lerrors.TypeMismatch.Errorf("call binding requires an expression, got a bound value")
				}
			} else if word || t.words != nil || child.call != nil {
				err = child.checkStatement()
			}
			if err != nil {
				return DefinitionInstance{}, t.failure(err)
			}
		}
		value, err := rendered.renderFor(slot)
		if err != nil {
			return DefinitionInstance{}, t.failure(fmt.Errorf("parameter %q: %w", slot.Name, err))
		}
		// Only exact identity rendering preserves the operand's structural proof.
		if child := argument.Definition; identity && child != nil && value == child.Expression {
			instance.pattern, instance.returns, instance.arms = child.pattern, child.returns, child.arms
			instance.sequence, instance.result, instance.call = child.sequence, child.result, child.call
		}
		if identity && argument.reference != "" {
			instance.result, instance.call = &argument, argument.pending
		}
		// A sibling without a result cannot discharge another child's output.
		if stored && argument.pending != nil {
			instance.call = argument.pending
		}
		if instance.result != nil && (slot.Name == t.storedValue || slot.Name == t.operand) {
			instance.result.inheritType(argument)
		}
		values[slot.Name] = value
		instance.Dependencies = append(instance.Dependencies, argument.dependencies...)
		binding := DefinitionBinding{Slot: slot, Kind: argument.Kind, Emitted: value}
		if argument.source.Path != "" {
			binding.Sources = append(binding.Sources, argument.source)
		}
		if argument.atoms != nil {
			for _, atom := range *argument.atoms {
				if atom.source.Path != "" {
					binding.Sources = append(binding.Sources, atom.source)
				}
			}
		}
		if argument.Definition != nil {
			instance.fixedCalls = append(instance.fixedCalls, argument.Definition.fixedCalls...)
			instance.Dependencies = append(instance.Dependencies, argument.Definition.Dependencies...)
			binding.Sources = append(binding.Sources, argument.Definition.Span)
		}
		for _, child := range argument.sequence {
			if slot.Type == "Syllables" {
				if err := child.checkStatement(); err != nil {
					return DefinitionInstance{}, t.failure(err)
				}
			}
			instance.fixedCalls = append(instance.fixedCalls, child.fixedCalls...)
			instance.Dependencies = append(instance.Dependencies, child.Dependencies...)
			binding.Sources = append(binding.Sources, child.Span)
		}
		instance.Bindings = append(instance.Bindings, binding)
	}
	if identity && instance.result != nil {
		return instance, nil
	}
	render := func(parts []definitionPart) (string, string, error) {
		var result strings.Builder
		for _, part := range parts {
			if part.slot == nil {
				result.WriteString(part.text)
			} else {
				result.WriteString(values[part.slot.Name])
			}
		}
		original := result.String()
		normalized, _, err := normalizeDefinitionGroups(original, lifetime)
		return original, normalized, err
	}
	if t.words != nil {
		for _, word := range t.words {
			var rendered []string
			for _, parts := range word {
				_, expression, err := render(parts)
				if err != nil {
					return DefinitionInstance{}, t.failure(err)
				}
				rendered = append(rendered, expression)
			}
			instance.Words = append(instance.Words, rendered)
		}
	} else {
		original, expression, err := render(t.parts)
		if err != nil {
			return DefinitionInstance{}, t.failure(err)
		}
		instance.OriginalExpression, instance.Expression = original, expression
	}
	return instance, nil
}

// A pure sequence has no scope, metadata or operation of its own. Preserve its
// selected children so an enclosing sequence can compose them without a nested W.
// Strings supplied without matching structural children never acquire this proof.
func (argument DefinitionArgument) orderedSequence() (DefinitionArgument, []DefinitionInstance) {
	if len(argument.sequence) == 0 || len(argument.sequence) != len(argument.Syllables) {
		return argument, nil
	}
	var children []DefinitionInstance
	for i, child := range argument.sequence {
		if child.Expression != argument.Syllables[i] {
			return argument, nil
		}
		children = appendDefinitionSequence(children, child)
	}
	argument.Syllables = make([]string, len(children))
	for i, child := range children {
		argument.Syllables[i] = child.Expression
	}
	return argument, children
}

func appendDefinitionSequence(children []DefinitionInstance, child DefinitionInstance) []DefinitionInstance {
	if child.sequence == nil {
		return append(children, child)
	}
	for _, step := range child.sequence {
		children = appendDefinitionSequence(children, step)
	}
	return children
}

func (argument DefinitionArgument) renderFor(slot DefinitionSlot) (string, error) {
	if slot.Type == "Callable" {
		return argument.referenceAtom()
	}
	expected, actual := strings.ToLower(slot.Type), strings.ToLower(argument.Kind)
	kind, _ := parseDefinitionArgKindFolded(argument.Kind)
	if slot.Type == "Label" {
		name, err := argument.referenceAtom()
		if err != nil {
			return "", err
		}
		if !validDefinitionNativeName(name) || name == "_" {
			return "", lerrors.TypeMismatch.Errorf("Label requires one checked declaration name")
		}
		return name, nil
	}
	if slot.Type == "Type" && argument.typeAtom != "" {
		return argument.metadataAtom()
	}
	if expected == "" || expected == "syllable" || slot.Type == "Atoms" {
		if argument.atoms != nil {
			if argument.Text != "" || argument.reference != "" || argument.typeAtom != "" || argument.Definition != nil || len(argument.sequence) != 0 || len(argument.Syllables) != 0 || len(argument.Props) != 0 || len(argument.Texts) != 0 {
				return "", lerrors.TypeMismatch.Errorf("atom list cannot contain a definition or another value")
			}
			values := make([]string, len(*argument.atoms))
			for index, atom := range *argument.atoms {
				var err error
				values[index], err = atom.metadataAtom()
				if err != nil {
					return "", err
				}
			}
			if argument.tuple {
				return "(" + strings.Join(values, ", ") + ")", nil
			}
			return strings.Join(values, ", "), nil
		}
		if slot.Type == "Atoms" {
			return "", lerrors.TypeMismatch.Errorf("Atoms requires an ordered metadata atom list")
		}
		if argument.typeAtom != "" {
			return argument.metadataAtom()
		}
		if argument.reference != "" {
			return argument.referenceAtom()
		}
		if len(argument.sequence) != 0 {
			var expressions []string
			for _, child := range argument.sequence {
				if child.Expression == "" {
					return "", lerrors.TypeMismatch.Errorf("composition sequence requires instantiated syllables")
				}
				expressions = append(expressions, child.Expression)
			}
			return strings.Join(expressions, "*"), nil
		}
		if argument.Definition != nil && argument.Definition.Expression != "" {
			return argument.Definition.Expression, nil
		}
		if kind == definitionArgSyllable && argument.Text != "" {
			return argument.Text, nil
		}
		return "", lerrors.TypeMismatch.Errorf("requires an instantiated syllable definition")
	}
	if expected == "thing" {
		if !kind.scalar() {
			return "", lerrors.TypeMismatch.Errorf("Thing requires a primitive value, got %q", argument.Kind)
		}
		expected = actual
	}
	// Preserve distinct unknown-name errors before enum dispatch: two unrelated
	// source types must not compare equal merely because both are unrecognized.
	if expected != actual {
		return "", lerrors.TypeMismatch.Errorf("requires %s, got %s", slot.Type, argument.Kind)
	}
	if argument.reference != "" {
		return argument.referenceAtom()
	}
	switch kind {
	case definitionArgText:
		return definitionTextLiteral(argument.Text), nil
	case definitionArgNumber:
		number, err := strconv.ParseFloat(argument.Text, 64)
		if err != nil {
			return "", lerrors.Syntax.Wrap(err, fmt.Sprintf("invalid number %q", argument.Text))
		}
		literal, finite := nativeNumberLiteral(number)
		if !finite {
			return "", lerrors.Syntax.Errorf("invalid number %q", argument.Text)
		}
		return literal, nil
	case definitionArgTruth:
		if argument.Text != "true" && argument.Text != "false" {
			return "", lerrors.Syntax.Errorf("invalid truth value %q", argument.Text)
		}
		return argument.Text, nil
	case definitionArgNull:
		return "()", nil
	case definitionArgSyllables:
		if len(argument.Syllables) == 0 {
			return "", lerrors.InvalidInput.Errorf("requires at least one syllable")
		}
		for _, expression := range argument.Syllables {
			if _, _, err := normalizeDefinitionGroups(expression); err != nil {
				return "", err
			}
		}
		return "(" + strings.Join(argument.Syllables, "*") + ")", nil
	case definitionArgProps:
		var props []string
		for _, property := range argument.Props {
			if !validDefinitionNativeName(property.Key) || property.Type != "" && !validDefinitionNativeType(property.Type) || property.Type == "" && property.Value == nil {
				return "", lerrors.Syntax.Errorf("invalid property %q of type %q", property.Key, property.Type)
			}
			fields := []string{"Key: " + property.Key}
			if property.Type != "" {
				fields = append(fields, "Type: "+property.Type)
			}
			if property.Value != nil {
				value, err := property.Value.propertyAtom()
				if err != nil {
					return "", fmt.Errorf("property %s: %w", property.Key, err)
				}
				fields = append(fields, "Value: "+value)
			}
			props = append(props, "Prop{"+strings.Join(fields, ", ")+"}Prop")
		}
		return "&[" + strings.Join(props, ", ") + "]&", nil
	case definitionArgTexts:
		// Text lists are retained as JSON strings until a consuming structure
		// supplies their role (for example result types in Func metadata).
		values := append([]string{}, argument.Texts...)
		encoded, err := json.Marshal(values)
		return string(encoded), lerrors.Internal.Wrap(err, "")
	default:
		return "", lerrors.Unsupported.Errorf("unsupported parameter type %q", slot.Type)
	}
}

// A reference names a previously bound value. Calls and value construction must
// be supplied by the selected definition, never manufactured in an argument.
// The selected definition controls child grouping; this argument retains the
// ordered, already-instantiated children and their source spans in the ledger.
func definitionSequenceArgument(children []DefinitionInstance) DefinitionArgument {
	return DefinitionArgument{Kind: "Definition", sequence: append([]DefinitionInstance(nil), children...)}
}

func definitionReferenceArgument(name string) DefinitionArgument {
	return DefinitionArgument{Kind: definitionArgSyllable.String(), reference: name}
}

// Metadata consumes the checked reference produced by an authored operation.
// Preserve its ordered prerequisites separately, including in variadic atoms.
func (argument DefinitionArgument) boundResult() (DefinitionArgument, []DefinitionInstance) {
	if child := argument.Definition; child != nil && child.result != nil {
		result := *child.result
		result.pending = child.call
		result.dependencies = append(append([]DefinitionInstance(nil), result.dependencies...), child.Dependencies...)
		consumed := *child
		consumed.call = nil
		return result, definitionSteps(consumed)
	}
	var before []DefinitionInstance
	if argument.atoms != nil {
		atoms := append([]DefinitionArgument(nil), (*argument.atoms)...)
		for index, atom := range atoms {
			var steps []DefinitionInstance
			atoms[index], steps = atom.boundResult()
			before = append(before, steps...)
		}
		values := definitionAtomListArgument(atoms...)
		values.tuple = argument.tuple
		argument = values
	}
	return argument, before
}

func definitionAtomListArgument(values ...DefinitionArgument) DefinitionArgument {
	atoms := append([]DefinitionArgument{}, values...)
	argument := DefinitionArgument{Kind: definitionArgSyllable.String(), atoms: &atoms}
	for _, value := range values {
		if value.pending != nil {
			argument.pending = value.pending
		}
		argument.dependencies = append(argument.dependencies, value.dependencies...)
	}
	return argument
}

// Type is a frontend metadata role, not an L runtime value kind or AML field.
// Only explicit authored type text or a selected native declaration can supply
// it; ordinary Text arguments remain quoted literal data everywhere else.
func (argument DefinitionArgument) nativeType() (DefinitionArgument, error) {
	if argument.typeAtom != "" {
		if _, err := argument.metadataAtom(); err != nil {
			return DefinitionArgument{}, err
		}
		return argument, nil
	}
	name := ""
	dependencies := argument.dependencies
	if argument.Definition != nil {
		var err error
		name, err = nativeDeclarationName(argument.Definition.Expression)
		if err != nil {
			return DefinitionArgument{}, err
		}
		dependencies = append(dependencies, *argument.Definition)
		if argument.source.Path == "" {
			argument.source = argument.Definition.Span
		}
	} else if argument.Kind == "Text" && argument.reference == "" && argument.atoms == nil && len(argument.sequence) == 0 && len(argument.Syllables) == 0 && len(argument.Props) == 0 && len(argument.Texts) == 0 {
		name = argument.Text
	}
	if !validDefinitionNativeType(name) {
		return DefinitionArgument{}, lerrors.TypeMismatch.Errorf("Type requires authored native type text or a selected native declaration")
	}
	result := definitionTypeArgument(name)
	result.source, result.dependencies = argument.source, dependencies
	return result, nil
}

// This constructor accepts a resolved type spelling, never an expression. Type
// syntax remains native metadata and retains the existing framing validation.
func definitionTypeArgument(name string) DefinitionArgument {
	return DefinitionArgument{Kind: definitionArgSyllable.String(), typeAtom: name}
}

func (argument DefinitionArgument) metadataAtom() (string, error) {
	if argument.typeAtom != "" {
		if !validDefinitionNativeType(argument.typeAtom) || argument.reference != "" || argument.Text != "" || argument.Definition != nil || len(argument.sequence) != 0 || argument.atoms != nil || len(argument.Syllables) != 0 || len(argument.Props) != 0 || len(argument.Texts) != 0 {
			return "", lerrors.TypeMismatch.Errorf("type atom requires one resolved type")
		}
		return argument.typeAtom, nil
	}
	return argument.propertyAtom()
}

func (argument DefinitionArgument) referenceAtom() (string, error) {
	kind, _ := parseDefinitionArgKindFolded(argument.Kind)
	if kind != definitionArgSyllable && !kind.scalar() || argument.reference == "" || argument.Text != "" || argument.Definition != nil || len(argument.sequence) != 0 || argument.atoms != nil || argument.typeAtom != "" || len(argument.Syllables) != 0 || len(argument.Props) != 0 || len(argument.Texts) != 0 {
		return "", lerrors.TypeMismatch.Errorf("reference cannot contain a value or definition")
	}
	reference := argument.reference
	if argument.callable != nil {
		reference = strings.TrimPrefix(reference, "self::")
	}
	for _, path := range strings.Split(reference, "::") {
		for index, member := range strings.Split(path, ".") {
			if validDefinitionNativeName(member) {
				continue
			}
			if index > 0 && member != "" {
				if _, err := strconv.ParseUint(member, 10, 32); err == nil {
					continue
				}
			}
			return "", lerrors.Syntax.Errorf("invalid value reference %q", argument.reference)
		}
	}
	return argument.reference, nil
}

func (argument DefinitionArgument) propertyAtom() (string, error) {
	if argument.reference != "" {
		return argument.referenceAtom()
	}
	if argument.Definition != nil || len(argument.sequence) != 0 || argument.atoms != nil || argument.typeAtom != "" || len(argument.Syllables) != 0 || len(argument.Props) != 0 || len(argument.Texts) != 0 {
		return "", lerrors.TypeMismatch.Errorf("property value cannot contain a definition or collection")
	}
	kind, _ := parseDefinitionArgKindFolded(argument.Kind)
	if !kind.scalar() {
		return "", lerrors.TypeMismatch.Errorf("property value requires a literal or bound reference")
	}
	return argument.renderFor(DefinitionSlot{Type: argument.Kind})
}

func nativeNameRune(r rune, first bool) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.In(r, unicode.Nl, unicode.Other_ID_Start) ||
		!first && (unicode.IsDigit(r) || unicode.IsMark(r) || unicode.In(r, unicode.Pc, unicode.Other_ID_Continue))
}

func validDefinitionNativeName(value string) bool {
	raw := strings.HasPrefix(value, "r#")
	name := strings.TrimPrefix(value, "r#")
	if name == "" || raw && name == "_" {
		return false
	}
	for index, r := range name {
		if !nativeNameRune(r, index == 0) {
			return false
		}
	}
	if raw {
		return name != "crate" && name != "self" && name != "Self" && name != "super"
	}
	// Rust 2024 strict/reserved keywords are not native function/property names.
	// Weak keywords remain contextual; rustc owns final native legality.
	switch name {
	case "as", "break", "const", "continue", "crate", "else", "enum", "extern", "false", "fn", "for", "if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self", "Self", "static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where", "while", "async", "await", "dyn", "abstract", "become", "box", "do", "final", "gen", "macro", "override", "priv", "typeof", "unsized", "virtual", "yield", "try":
		return false
	}
	return true
}

// Native type interiors remain opaque. The frontend validates the typed slot
// and framing; rustc owns native syntax, type resolution and ownership legality.
func validDefinitionNativeType(value string) bool {
	return strings.TrimSpace(value) != "" && !strings.ContainsAny(value, "\x00\r\n") && !strings.Contains(value, "|}") && !strings.Contains(value, "~, ")
}

// definitionMetadataEnd preserves Rust lifetimes while skipping native literals.
func definitionMetadataEnd(source string, start int) (int, error) {
	for i := start + 2; i < len(source); i++ {
		end, literal, err := definitionNativeLiteralEnd(source, i)
		if err != nil {
			return 0, err
		}
		if literal {
			i = end - 1
			continue
		}
		if strings.HasPrefix(source[i:], "|}") {
			return i, nil
		}
	}
	return 0, lerrors.Syntax.Errorf("unterminated glyph metadata")
}

// The source Func shorthand owns only signature fields. Approved generic and
// lifetime String inputs remain local to the enclosing glyph after normalization.
func splitDefinitionFunction(metadata string) ([]string, string, error) {
	body, ok := strings.CutPrefix(metadata, "Func{")
	if !ok {
		return nil, "", nil
	}
	fields, tail, err := definitionFields(body, ',')
	if err != nil {
		return nil, "", err
	}
	remaining, ok := strings.CutPrefix(tail, "}Func")
	if !ok {
		return nil, "", lerrors.Syntax.Errorf("unterminated Func metadata")
	}
	remaining = strings.TrimSpace(remaining)
	local := remaining
	seen := make(map[string]bool)
	for remaining != "" {
		if remaining[0] != ',' {
			return nil, "", lerrors.Syntax.Errorf("local Func inputs require a field separator")
		}
		key, value, found := strings.Cut(remaining[1:], ":")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !found || key != "Lifetimes" && key != "GenericTypes" || seen[key] || !strings.HasPrefix(value, "~") {
			return nil, "", lerrors.InvalidInput.Errorf("invalid local Func input %q", key)
		}
		end := strings.IndexByte(value[1:], '~')
		if end < 0 || strings.TrimSpace(value[1:end+1]) == "" {
			return nil, "", lerrors.InvalidInput.Errorf("local Func input %s requires a nonempty String", key)
		}
		seen[key] = true
		remaining = strings.TrimSpace(value[end+2:])
	}
	return fields, local, nil
}

func normalizeDefinitionSignature(fields []string) (string, error) {
	values := make(map[string]string)
	for _, field := range fields {
		key, value, ok := strings.Cut(field, ":")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !ok || (key != "Key" && key != "Inputs" && key != "Outputs" && key != "Receiver") {
			return "", lerrors.Syntax.Errorf("invalid Func field %q", field)
		}
		if _, exists := values[key]; exists {
			return "", lerrors.Syntax.Errorf("duplicate Func field %q", key)
		}
		values[key] = value
	}
	name := values["Key"]
	if strings.HasPrefix(name, "\"") {
		var err error
		name, err = strconv.Unquote(name)
		if err != nil {
			return "", lerrors.Syntax.Errorf("invalid Func name: %w", err)
		}
	}
	if !validDefinitionNativeName(name) || name == "_" {
		return "", lerrors.Syntax.Errorf("Func requires a valid name, got %q", name)
	}
	parts := []string{"Key: ~" + name + "~"}
	if inputs := values["Inputs"]; inputs != "" && inputs != "[]" && inputs != "&[]&" {
		if !strings.HasPrefix(inputs, "&[") || !strings.HasSuffix(inputs, "]&") {
			return "", lerrors.TypeMismatch.Errorf("Func Inputs require a Props value")
		}
		props, err := splitDefinitionFields(inputs[2:len(inputs)-2], ',')
		if err != nil {
			return "", err
		}
		for _, prop := range props {
			prop = strings.TrimSpace(prop)
			if !strings.HasPrefix(prop, "Prop{") || !strings.HasSuffix(prop, "}Prop") {
				return "", lerrors.TypeMismatch.Errorf("Func Inputs require Prop records")
			}
			fields, err := splitDefinitionFields(prop[5:len(prop)-5], ',')
			if err != nil {
				return "", err
			}
			for _, field := range fields {
				key, _, _ := strings.Cut(field, ":")
				if strings.TrimSpace(key) == "Value" {
					return "", lerrors.TypeMismatch.Errorf("Func input properties cannot have values")
				}
			}
		}
		parts = append(parts, "Inputs: ~"+inputs+"~")
	}
	if outputs := values["Outputs"]; outputs != "" {
		var types []string
		if err := json.Unmarshal([]byte(outputs), &types); err != nil {
			return "", lerrors.TypeMismatch.Errorf("Func Outputs require a Texts value: %w", err)
		}
		if len(types) > 0 {
			// Protect this list from the backend's comma-separated Func fields.
			// Parenthesized types also keep leading/trailing type brackets
			// distinct from the backend's array delimiters.
			for i, output := range types {
				if !validDefinitionNativeType(output) {
					return "", lerrors.Syntax.Errorf("invalid Func output type %q", output)
				}
				types[i] = "(" + output + ")"
			}
			parts = append(parts, "Outputs: ~&["+strings.Join(types, ", ")+"]&~")
		}
	}
	if receiver := values["Receiver"]; receiver != "" {
		if !strings.HasPrefix(receiver, "#[Prop{") || !strings.HasSuffix(receiver, "}Prop]#") {
			return "", lerrors.TypeMismatch.Errorf("Func Receiver requires a Prop value")
		}
		parts = append(parts, "Receiver: ~"+receiver+"~")
	}
	return strings.Join(parts, ", "), nil
}

func splitDefinitionFields(source string, separator byte) ([]string, error) {
	parts, tail, err := definitionFields(source, separator)
	if tail != "" {
		return nil, lerrors.Syntax.Errorf("unbalanced Func metadata")
	}
	return parts, err
}

// Split only at the outer level, preserving nested metadata and literals.
func definitionFields(source string, separator byte) ([]string, string, error) {
	var parts []string
	var stack []byte
	start := 0
	for i := 0; i < len(source); i++ {
		b := source[i]
		end, literal, err := definitionNativeLiteralEnd(source, i)
		if separator != ',' && separator != '~' && strings.HasPrefix(source[i:], "{|") {
			end, err = definitionMetadataEnd(source, i)
			end, literal = end+2, true
		}
		if err != nil {
			return nil, "", err
		}
		if literal {
			i = end - 1
			continue
		}
		switch b {
		case '{', '[', '(':
			stack = append(stack, b)
		case '}', ']', ')':
			if len(stack) == 0 {
				return append(parts, source[start:i]), source[i:], nil
			}
			if !definitionBracketsMatch(stack[len(stack)-1], b) {
				return nil, "", lerrors.Syntax.Errorf("unbalanced Func metadata")
			}
			stack = stack[:len(stack)-1]
		case separator:
			if len(stack) != 0 || separator == '~' && !strings.HasPrefix(source[i:], "~, ") {
				continue
			}
			parts = append(parts, source[start:i])
			if separator == '~' {
				i += 2
			}
			start = i + 1
		}
	}
	if len(stack) != 0 {
		return nil, "", lerrors.Syntax.Errorf("unbalanced Func metadata")
	}
	return append(parts, source[start:]), "", nil
}

// This is a framing scanner, not a native expression/type parser. In
// particular, an apostrophe starts a character literal only when one scalar or
// escape has a closing apostrophe; lifetime/label tokens are otherwise opaque.
func definitionNativeLiteralEnd(source string, position int) (int, bool, error) {
	if strings.HasPrefix(source[position:], "/*") {
		if rest, aml := strings.CutPrefix(source[position:], "/*|"); aml {
			if end := strings.Index(rest, "|*\\"); end >= 0 {
				return position + end + 6, true, nil
			}
		}
		if end := strings.Index(source[position+2:], "*/"); end >= 0 {
			return position + end + 4, true, nil
		}
	}
	if source[position] == 'r' {
		quote := position + 1
		for quote < len(source) && source[quote] == '#' {
			quote++
		}
		if quote < len(source) && source[quote] == '"' {
			closingDelimiter := `"` + source[position+1:quote]
			if offset := strings.Index(source[quote+1:], closingDelimiter); offset >= 0 {
				return quote + 1 + offset + len(closingDelimiter), true, nil
			}
			return 0, false, lerrors.Syntax.Errorf("unterminated Rust raw string at byte %d", position)
		}
	}
	if source[position] == '"' || source[position] == '`' {
		end, err := quotedEnd([]byte(source), position)
		return end, true, err
	}
	if source[position] != '\'' || position+1 >= len(source) {
		return position, false, nil
	}
	end := position + 1
	if source[end] == '\\' {
		end++
		if end >= len(source) {
			return position, false, nil
		}
		switch source[end] {
		case 'u':
			if end+1 >= len(source) || source[end+1] != '{' {
				return position, false, nil
			}
			offset := strings.IndexByte(source[end+2:], '}')
			if offset < 0 {
				return position, false, nil
			}
			end += offset + 3
		case 'x':
			end += 3
		default:
			end++
		}
	} else {
		_, size := utf8.DecodeRuneInString(source[end:])
		end += size
	}
	if end < len(source) && source[end] == '\'' {
		return end + 1, true, nil
	}
	return position, false, nil
}

func definitionBracketsMatch(open, closing byte) bool {
	return open == '{' && closing == '}' || open == '[' && closing == ']' || open == '(' && closing == ')'
}

// Parentheses group sibling expressions separated by *. A single chained
// expression needs no extra group; removing it also avoids nested placeholder
// groups in the backend while preserving the source expression separately.
func normalizeDefinitionGroups(source string, lifetime ...string) (string, bool, error) {
	return groupDefinition(source, true, lifetime...)
}

func groupDefinition(source string, render bool, lifetime ...string) (string, bool, error) {
	position := 0
	var group func(bool) (string, bool, error)
	group = func(nested bool) (string, bool, error) {
		var output strings.Builder
		siblings, expectsOperand := false, true
		for position < len(source) {
			if strings.HasPrefix(source[position:], "{|") {
				end, err := definitionMetadataEnd(source, position)
				if err != nil {
					return "", false, err
				}
				// Normalize the source Func shorthand while preserving all other
				// metadata, including raw native literals, byte for byte.
				meta := strings.TrimSpace(source[position+2 : end])
				if render && strings.HasPrefix(meta, "Func{") {
					signature, local, err := splitDefinitionFunction(meta)
					if err != nil {
						return "", false, err
					}
					fields, err := normalizeDefinitionSignature(signature)
					if err != nil {
						return "", false, err
					}
					if len(lifetime) > 0 && lifetime[0] != "" {
						local += ", Lifetimes: ~" + lifetime[0] + "~"
						lifetime = nil
					}
					output.WriteString("{|" + fields + local + "|}")
				} else {
					output.WriteString(source[position : end+2])
				}
				position = end + 2
				continue
			}
			current := source[position]
			position++
			switch current {
			case '(':
				// A sibling's transparent grouping does not introduce a child
				// level. Groups after ^ still own their complete child sequence.
				prefix := strings.TrimSpace(output.String())
				sameLevel := prefix == "" || strings.HasSuffix(prefix, "*")
				inner, many, err := group(true)
				if err != nil {
					return "", false, err
				}
				if many && !sameLevel {
					inner = "(" + inner + ")"
				}
				output.WriteString(inner)
				siblings, expectsOperand = siblings || many && sameLevel, false
			case ')':
				if !nested {
					return "", false, lerrors.Syntax.Errorf("unbalanced glyph expression")
				}
				if expectsOperand {
					return "", false, lerrors.Syntax.Errorf("empty glyph group")
				}
				return output.String(), siblings, nil
			case '*', '^':
				if expectsOperand {
					return "", false, lerrors.Syntax.Errorf("glyph operator has no preceding expression")
				}
				siblings, expectsOperand = siblings || current == '*', true
				output.WriteByte(current)
			default:
				if !unicode.IsSpace(rune(current)) {
					expectsOperand = false
				}
				output.WriteByte(current)
			}
		}
		if expectsOperand {
			return "", false, lerrors.Syntax.Errorf("incomplete glyph expression")
		}
		if nested {
			return "", false, lerrors.Syntax.Errorf("unbalanced glyph expression")
		}
		return output.String(), siblings, nil
	}
	return group(false)
}
