package Lyger

import (
	"fmt"
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// constructionNode is a bound instance of a source-described application
// component. Nominal remains the source-defined type; function structure is
// recognized from the bound definition when lowered.
type constructionNode struct {
	lifetime       string
	signature      *runtimeTypeRef // checked ordinary Function, independent of native syntax
	Nominal        string
	Name           string
	Definition     *record
	binding        *record // original selection, before alias resolution
	local          *record // lexical result of a named construction
	Source         *objectGram
	Children       []*constructionNode
	Wrappers       []*descriptorRule
	Parameters     []*objectGram
	Arguments      []*objectGram // Child and parameter operands in authored order.
	InputsDefined  bool
	OutputsDefined bool
	Dependencies   []DefinitionInstance
	InputTokens    []*token
	Inputs         []DefinitionProperty
	Outputs        []string
}

func (object *objectGram) signatureItem() bool {
	return object.noun.hasRole("noun", "functional.inflective") || object.noun.hasRole("noun", "functional.deflective")
}

// Both named and positional expansion require the selected binding's actor.
func (object *objectGram) requireActor() error {
	binding := object.noun.binding
	if binding == nil || !binding.Record.hasInvocationFamily() {
		return lerrors.Syntax.Errorf("Function invocation requires this binding's complete verb family")
	}
	if binding.Form != "objective" {
		return lerrors.Syntax.Errorf("Function construction requires the actor form of %s", binding.Root)
	}
	if object.signaturePhrase() != nil || slices.ContainsFunc(constructorOperands(object), (*objectGram).signatureItem) {
		return lerrors.Syntax.Errorf("a Function call cannot declare a signature")
	}
	return object.checkCall()
}

func (object *objectGram) checkCall() error {
	if object == nil {
		return nil
	}
	if object.article.hasRole("article", "none") {
		return lerrors.Unsupported.Errorf("No cannot qualify a call")
	}
	// Only a direct Using relation supplies operands. Other clauses must
	// never lose their verb or alias when projected onto an argument list.
	if call := object.clause; call != nil && (call.gType != "clause.associative.applicative" || (registrationSite{clause: call}).isAlias()) {
		return lerrors.Unsupported.Errorf("unsupported call operand clause")
	}
	for p := object.phrase; p != nil; p = p.phrase {
		if len(p.clauses) != 0 && p.gType != "phrase.directive" {
			return lerrors.Unsupported.Errorf("unsupported call operand clause")
		}
		if slices.ContainsFunc(p.prepositions, func(t *token) bool { return t.hasRole("preposition", "conjoinment.objective") }) {
			return lerrors.Unsupported.Errorf("unsupported call operand read")
		}
	}
	return nil
}

func (node *constructionNode) validateRole(dynamic map[*record]bool) error {
	if err := node.Source.checkCall(); err != nil {
		return err
	}
	if err := node.Source.constructionRole(); err != nil {
		rec := node.Definition
		if rec != nil && (dynamic[rec] || rec.Value != nil && rec.Value.Runtime != nil) {
			return lerrors.Unsupported.Errorf("runtime value %s cannot be captured by an App body", rec.ID)
		}
		// A selected descriptor can construct its canonical actor target from
		// a root reference. Unrelated modifiers and passive forms cannot.
		if binding := node.Source.noun.binding; binding != nil && binding.Form == "root" {
			for _, rule := range node.Wrappers {
				if rule.Target.definition == rec && rule.Object != nil && rule.Object.noun != nil && rule.Object.noun.getPOS(true) == "noun" {
					return nil
				}
			}
		}
		return err
	}
	return nil
}

type applicationConstruction struct {
	App    *App
	Root   *constructionNode
	Source *lStatement
	Body   []DefinitionInstance
}

func (c *Compilation) descriptorFor(tok *token) (*descriptorDefinition, error) {
	if tok == nil || tok.binding == nil {
		return nil, nil
	}
	rec, err := canonicalRecord(tok.binding.Record, c.Semantics.Aliases)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, lerrors.Internal.Errorf("descriptor reference has no record")
	}
	return c.Semantics.Descriptors[rec], nil
}

func (dst *constructionNode) mergeDescriptor(src *constructionNode) {
	if src.Name != "" {
		dst.Name = src.Name
	}
	if src.Definition != nil {
		dst.Definition, dst.binding = src.Definition, src.binding
	}
	dst.Children = append(dst.Children, src.Children...)
	dst.Wrappers = append(dst.Wrappers, src.Wrappers...)
	dst.Parameters = append(dst.Parameters, src.Parameters...)
	dst.Arguments = append(dst.Arguments, src.Arguments...)
	dst.InputsDefined = dst.InputsDefined || src.InputsDefined
	dst.OutputsDefined = dst.OutputsDefined || src.OutputsDefined
	dst.Dependencies = append(dst.Dependencies, src.Dependencies...)
	dst.InputTokens = append(dst.InputTokens, src.InputTokens...)
	dst.Inputs = append(dst.Inputs, src.Inputs...)
	dst.Outputs = append(dst.Outputs, src.Outputs...)
}

type constructionMode uint8

const (
	constructionConcrete constructionMode = iota
	constructionHeaderOnly
)

func (c *Compilation) constructObject(obj *objectGram, active map[*descriptorRule]bool) (*constructionNode, error) {
	return c.constructObjectMode(obj, active, constructionConcrete)
}

// Header-only construction prepares source signatures without expanding
// their component relations or emitting an App body.
func (c *Compilation) constructObjectMode(obj *objectGram, active map[*descriptorRule]bool, mode constructionMode) (*constructionNode, error) {
	if obj == nil || obj.noun == nil {
		return nil, lerrors.Internal.Errorf("cannot construct an object without a nominal type")
	}
	nominal, err := nominalType(obj.noun)
	if err != nil {
		return nil, err
	}
	node := &constructionNode{Nominal: nominal, Source: obj}
	if obj.noun.binding != nil {
		node.binding = obj.noun.binding.Record
		node.Definition, err = canonicalRecord(node.binding, c.Semantics.Aliases)
		if err != nil {
			return nil, err
		}
	}
	if obj.name != nil && obj.name.noun != nil {
		node.Name = unquoteImportWord(obj.name.noun.rawBytes)
	}
	for _, adjective := range valueModifiers(obj.adjectives) {
		descriptor, err := c.descriptorFor(adjective)
		if err != nil {
			return nil, err
		}
		if descriptor == nil {
			continue
		}
		target, err := c.resolver().nominalIdentity(obj.noun)
		if err != nil {
			return nil, err
		}
		if mode == constructionHeaderOnly {
			if err := c.descriptorGrammarReady(descriptor.Record, target); err != nil {
				return nil, err
			}
		}
		matched, err := c.applyDescriptor(node, descriptor, target, active, mode, adjective)
		if err != nil {
			return nil, err
		}
		if !matched {
			return nil, lerrors.Unsupported.Errorf("descriptor %s has no constructor for %s", descriptor.Record.ID, node.Nominal)
		}
	}
	if mode == constructionHeaderOnly {
		node.Arguments = append(node.Arguments, constructorOperands(obj)...)
		return node, nil
	}
	if err := c.constructRelations(node, obj.phrase, active); err != nil {
		return nil, err
	}
	// A direct Using relation supplies parameters, never a child component.
	params := obj.clause.orderedObjects()
	node.Parameters = append(node.Parameters, params...)
	node.Arguments = append(node.Arguments, params...)
	return node, nil
}

func (c *Compilation) applyDescriptor(node *constructionNode, descriptor *descriptorDefinition, target nominalIdentity, active map[*descriptorRule]bool, mode constructionMode, adjective *token) (bool, error) {
	recording := adjective != nil && c.contractRecorder != nil && mode == constructionConcrete
	matched := false
	for _, rule := range descriptor.Rules {
		if rule.Target != target {
			continue
		}
		matched = true
		if recording {
			c.contractRecorder.descriptors = append(c.contractRecorder.descriptors, contractDescriptorUse{Token: adjective, Rule: rule, Target: node})
		}
		sourceWrapper, _, err := c.sourceDescriptorObject(rule)
		if err != nil {
			return false, err
		}
		if rule.Template != nil || sourceWrapper != nil {
			node.Wrappers = append(node.Wrappers, rule)
		} else {
			if active[rule] {
				return false, lerrors.Cycle.Errorf("recursive descriptor %s for %s", descriptor.Record.ID, node.Nominal)
			}
			active[rule] = true
			instance, err := c.constructObjectMode(rule.Object, active, mode)
			delete(active, rule)
			if err != nil {
				return false, err
			}
			node.mergeDescriptor(instance)
			if recording {
				c.contractRecorder.rebaseConstruction(instance, node)
			}
		}
	}
	return matched, nil
}

// Only inputs have labels. Keep the entire type expression until checked.
type signatureItem struct {
	name *token
	typ  *objectGram
}

func (p *phraseGram) signatureItems() ([]signatureItem, error) {
	if p == nil {
		return nil, nil
	}
	var items []signatureItem
	for _, input := range p.subjects {
		if input.phrase == nil || input.phrase.obj == nil {
			return nil, lerrors.InvalidInput.Errorf("Function input requires a type")
		}
		items = append(items, signatureItem{input.noun, input.phrase.obj})
	}
	for _, output := range p.orderedObjects() {
		items = append(items, signatureItem{nil, output})
	}
	return items, nil
}

func (c *Compilation) constructRelations(node *constructionNode, phrase *phraseGram, active map[*descriptorRule]bool) error {
	if phrase == nil {
		return nil
	}
	if phrase.gType == "phrase.signature" {
		for _, marker := range phrase.markers {
			node.InputsDefined = node.InputsDefined || marker.hasRole("noun", "functional.inflective")
			node.OutputsDefined = node.OutputsDefined || marker.hasRole("noun", "functional.deflective")
		}
		items, err := phrase.signatureItems()
		if err != nil {
			return err
		}
		for _, item := range items {
			if err := c.addNativeParameter(node, item.name, item.typ, true); err != nil {
				return err
			}
		}
		return c.constructRelations(node, phrase.phrase, active)
	}
	association := slices.ContainsFunc(phrase.prepositions, func(t *token) bool { return t.hasRole("preposition", "consignment.associative") })
	for _, obj := range phrase.orderedObjects() {
		if obj.noun == nil {
			return lerrors.Internal.Errorf("constructor relation has no object")
		}
		if obj.signatureItem() {
			if err := c.bindConstructorSignature(node, obj); err != nil {
				return err
			}
			continue
		}
		node.Arguments = append(node.Arguments, obj)
		if association {
			child, err := c.constructObject(obj, active)
			if err != nil {
				return err
			}
			node.Children = append(node.Children, child)
		} else {
			node.Parameters = append(node.Parameters, obj)
			// Nested operands belong to their own constructor. Existing topology
			// descriptors still expose their signature relations to this owner.
			count := len(node.Arguments)
			if err := c.constructRelations(node, obj.phrase, active); err != nil {
				return err
			}
			node.Arguments = node.Arguments[:count]
		}
	}
	return c.constructRelations(node, phrase.phrase, active)
}

func (c *Compilation) nativeSignatureType(tok *token) (string, *DefinitionInstance, error) {
	name, declaration, err := c.nativeTypeDefinition(tok)
	if err != nil || name != "" {
		return name, declaration, err
	}
	if tok != nil && strings.HasPrefix(tok.tType, "type.") {
		return "", nil, nil
	}
	argument, err := argumentFromToken(tok)
	if err != nil || argument.Kind != definitionArgText.String() {
		return "", nil, err
	}
	typed, err := argument.nativeType()
	return typed.typeAtom, nil, err
}

// bindConstructorSignature reads native signature atoms authored in a compile-time
// constructor. Ordinary source Functions continue through sourceTypeFromObject.
func (c *Compilation) bindConstructorSignature(node *constructionNode, object *objectGram) error {
	input := object.noun.hasRole("noun", "functional.inflective")
	defined := &node.OutputsDefined
	if input {
		defined = &node.InputsDefined
	}
	if *defined {
		return lerrors.InvalidInput.Errorf("function signature is supplied more than once")
	}
	*defined = true
	if object.article.hasRole("article", "none") {
		if object.phrase != nil {
			return lerrors.InvalidInput.Errorf("absent function signature has values")
		}
		return nil
	}
	if object.phrase == nil {
		return lerrors.InvalidInput.Errorf("function signature has no values")
	}
	for _, item := range object.phrase.orderedObjects() {
		// Coordinated Outputs is retained under the Inputs relation by the
		// ordinary object grammar. It is another signature, not a parameter.
		if item.signatureItem() {
			if err := c.bindConstructorSignature(node, item); err != nil {
				return err
			}
			continue
		}
		var name *token
		if input {
			if item.cType != "declarative" || item.phrase == nil || len(item.phrase.orderedObjects()) != 1 {
				return lerrors.Unsupported.Errorf("nonempty function input signature requires explicit property values")
			}
			name, item = item.noun, item.phrase.orderedObjects()[0]
		}
		if err := c.addNativeParameter(node, name, item, false); err != nil {
			return err
		}
	}
	return nil
}

// Both signature grammars share the same native types and dependency order.
// Inputs carry a binding, outputs only their type.
func (c *Compilation) addNativeParameter(node *constructionNode, name *token, item *objectGram, direct bool) error {
	if err := item.checkScalar(); err != nil {
		return err
	}
	typ, dependency, err := c.nativeSignatureType(item.noun)
	if err != nil {
		return err
	}
	if typ == "" {
		if direct {
			return lerrors.TypeMismatch.Errorf("native Function requires native type atoms")
		}
		kind := "output"
		if name != nil {
			kind = "input"
		}
		return lerrors.Unsupported.Errorf("nonempty function %s signature requires explicit property values", kind)
	}
	if name == nil {
		node.Outputs = append(node.Outputs, typ)
	} else {
		key := unquoteImportWord(name.rawBytes)
		if !validDefinitionNativeName(key) {
			return lerrors.InvalidInput.Errorf("invalid function input name %q", key)
		}
		if slices.ContainsFunc(node.Inputs, func(prior DefinitionProperty) bool { return prior.Key == key }) {
			return lerrors.DuplicateDeclaration.Errorf("duplicate function input %s", key)
		}
		node.Inputs = append(node.Inputs, DefinitionProperty{Key: key, Type: typ})
		node.InputTokens = append(node.InputTokens, name)
	}
	if dependency != nil {
		node.Dependencies = append(node.Dependencies, *dependency)
	}
	return nil
}

func (c *Compilation) constructApplications() error {
	// Registration can retry forward references; emission follows declarations.
	var constructions []*applicationConstruction
	var apps []*App
	rootApps := make(map[*App]bool)
	for _, scoped := range c.Scope.Ordered {
		source := scoped.Statement
		for _, tok := range source.tokens {
			rec := c.Semantics.Subjects[tok]
			if rec == nil || rec.Value.Applicative == nil {
				continue
			}
			app := rec.Value.Applicative.App
			if c.Semantics.appOwners[app] != rec {
				continue
			}
			site := c.Semantics.definitionSite(rec)
			if site == nil {
				return lerrors.Internal.Errorf("application %s has no source declaration", app.ID)
			}
			node, err := c.constructObject(site.valueObject(), make(map[*descriptorRule]bool))
			if err != nil {
				return fmt.Errorf("construct %s: %w", app.ID, err)
			}
			node.Name = app.ID
			rootApps[app] = rec.storageScope == c.Scope.Root
			apps = append(apps, app)
			constructions = append(constructions, &applicationConstruction{App: app, Root: node, Source: source})
		}
	}
	if len(apps) != len(c.Semantics.appOwners) {
		return lerrors.Internal.Errorf("application has no source declaration")
	}
	// Reserve source names before allocating suffixes, including names that
	// already look generated. Case folding also avoids native filesystem clashes.
	counts := make(map[string]int)
	used := make(map[string]bool)
	for _, app := range apps {
		key := strings.ToLower(app.ID)
		counts[key]++
		used[key] = true
	}
	for _, app := range apps {
		app.buildID = ""
		if rootApps[app] || counts[strings.ToLower(app.ID)] == 1 {
			continue
		}
		base := strings.ToLower(app.ID)
		app.buildID = app.ID + strings.TrimPrefix(allocateName(used, base), base)
	}
	c.Semantics.Apps, c.Semantics.Constructions = apps, constructions
	return nil
}

func (c *Compilation) validateConstructionParameters(node *constructionNode, body []DefinitionInstance) error {
	for _, parameter := range node.Parameters {
		if parameter.noun == nil || parameter.noun.binding == nil {
			return lerrors.UnresolvedReference.Errorf("constructor %s has an unbound parameter", node.Nominal)
		}
		rec, err := canonicalRecord(parameter.noun.binding.Record, c.Semantics.Aliases)
		if err != nil {
			return err
		}
		if rec == nil {
			return lerrors.UnresolvedReference.Errorf("constructor %s has an unbound parameter", node.Nominal)
		}
		expected := rec.ID
		if len(body) == 0 {
			return lerrors.InvalidInput.Errorf("constructor %s is missing its %s argument", node.Nominal, expected)
		}
		for _, instance := range body {
			if instance.definition != rec || !strings.EqualFold(instance.Symbol, expected) {
				return lerrors.TypeMismatch.Errorf("constructor %s requires %s, received %s", node.Nominal, expected, instance.Symbol)
			}
		}
	}
	for _, child := range node.Children {
		if err := c.validateConstructionParameters(child, body); err != nil {
			return err
		}
	}
	return nil
}

// An App with no actions supplies a zero-element sequence to its constructor,
// rather than omitting the constructor argument. A source-defined variadic
// child container (for example W^<@Steps|Syllables@>) retains its parent glyph
// with no children. Other required parameters still have no implicit value.
func (c *Compilation) emptyConstructionSequence(node *constructionNode) (*DefinitionInstance, error) {
	if len(node.Parameters) > 0 {
		parameter := node.Parameters[0]
		if parameter.noun == nil || parameter.noun.binding == nil {
			return nil, nil // Ordinary parameter validation reports the missing binding.
		}
		rec, err := canonicalRecord(parameter.noun.binding.Record, c.Semantics.Aliases)
		if err != nil || rec == nil {
			return nil, err
		}
		template, err := c.recordTemplate(rec)
		if err != nil || template == nil {
			return nil, err
		}
		if len(template.Slots) != 1 || template.Slots[0].Type != definitionArgSyllables.String() || len(template.parts) != 3 ||
			template.parts[1].slot == nil || strings.TrimSpace(template.parts[2].text) != "" {
			return nil, nil
		}
		parent := strings.TrimSpace(template.parts[0].text)
		if !strings.HasSuffix(parent, "^") {
			return nil, nil
		}
		parent = strings.TrimSpace(strings.TrimSuffix(parent, "^"))
		empty := *template
		empty.Slots = nil
		empty.parts = []definitionPart{{text: parent}}
		instance, err := empty.Instantiate(nil)
		if err != nil {
			return nil, err
		}
		instance.Symbol, instance.definition = rec.ID, rec
		instance.Bindings = []DefinitionBinding{{Slot: template.Slots[0], Kind: definitionArgSyllables.String()}}
		return &instance, nil
	}
	for _, child := range node.Children {
		instance, err := c.emptyConstructionSequence(child)
		if err != nil || instance != nil {
			return instance, err
		}
	}
	return nil, nil
}
