package Lyger

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// Builtin lookup uses the selected source unit's lexical records. The program
// cannot replace a compiler composition by shadowing its word, and a missing
// resource definition has no compiler-owned fallback.
func (c *Compilation) builtinRecord(name string) (*record, error) {
	if c == nil || c.Semantics == nil {
		return nil, lerrors.Internal.Errorf("builtin binding requires an analyzed compilation")
	}
	path := strings.Split(name, ".")
	for _, unit := range c.SourceUnits {
		if unit == nil || unit.Kind != SourceBuiltin && (unit.Kind != SourceDictionary || !strings.EqualFold(path[0], unit.Dictionary)) {
			continue
		}
		if unit.root == nil {
			return nil, lerrors.Internal.Errorf("builtin source has no lexical environment")
		}
		rec, err := c.localDefinition(unit.root, path)
		if err != nil {
			return nil, err
		}
		if rec == nil {
			continue
		}
		declaration := c.Semantics.Declarations[rec]
		if declaration == nil || declaration.source.Unit != unit {
			return nil, lerrors.InvalidConfiguration.Errorf("builtin definition %s has no selected source declaration", name)
		}
		return rec, nil
	}
	return nil, lerrors.InvalidConfiguration.Errorf("builtin definition %s is absent", name)
}

func (c *Compilation) instantiateNamedObject(object *objectGram, arguments map[string]DefinitionArgument, used map[string]bool, active, dynamic map[*record]bool, values ...DefinitionArgument) (DefinitionInstance, error) {
	node, err := c.constructObject(object, make(map[*descriptorRule]bool))
	if err != nil {
		return DefinitionInstance{}, err
	}
	return c.instantiateNamedConstruction(node, arguments, used, active, dynamic, values...)
}

func (c *Compilation) prepareConstruction(node *constructionNode, dynamic map[*record]bool, inspect bool) (definitionHeader, []*DefinitionTemplate, int, error) {
	if err := node.validateRole(dynamic); err != nil {
		return definitionHeader{}, nil, 0, err
	}
	var signatures map[*record]bool
	if inspect || len(node.Wrappers) > 0 || node.Name != "" {
		signatures = make(map[*record]bool)
	}
	named := node.Source != nil && node.Source.name != nil
	header, wrappers, selected, err := c.constructionHeader(node, named, signatures)
	if err == nil && (named || node.local != nil) && (header.implicitName == nil || header.bindsResult()) {
		node.Name = c.definitionLabel(node.Name)
		// Reserve the result for allocation without shadowing its initializer.
		c.definitionUsed[strings.TrimPrefix(node.Name, "r#")] = false
	}
	return header, wrappers, selected, err
}

func (c *Compilation) instantiateNamedConstruction(node *constructionNode, local map[string]DefinitionArgument, localUsed map[string]bool, active, dynamic map[*record]bool, values ...DefinitionArgument) (DefinitionInstance, error) {
	header, wrappers, selected, err := c.prepareConstruction(node, dynamic, len(values) > 0 || len(node.Arguments) > 0)
	if err != nil {
		return DefinitionInstance{}, err
	}
	if len(node.Arguments) > 0 {
		if len(values) > 0 {
			return DefinitionInstance{}, lerrors.InvalidInput.Errorf("%s received %d unused arguments", node.Nominal, len(values))
		}
		values, _, err = c.composeOperands(header.template, node.Arguments, nil, local, localUsed, active, dynamic)
		if err != nil {
			return DefinitionInstance{}, err
		}
	}
	return c.instantiateConstruction(node, header, wrappers, selected, values, local, localUsed, active, dynamic)
}

func (c *Compilation) instantiateConstruction(node *constructionNode, header definitionHeader, wrappers []*DefinitionTemplate, selected int, values []DefinitionArgument, local map[string]DefinitionArgument, used map[string]bool, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	var before []DefinitionInstance
	var err error
	positional := len(values) > 0
	if len(wrappers) > 0 {
		if err := c.wrapperValueRoles(node, &header, selected); err != nil {
			return DefinitionInstance{}, err
		}
		values, local, before, err = c.bindWrapperOperands(header, values, local)
		if err != nil {
			return DefinitionInstance{}, err
		}
	}
	arguments := values
	if !positional && used != nil {
		arguments = nil
	}
	var instance DefinitionInstance
	if selected == len(wrappers) {
		binding := cmp.Or(node.binding, node.Definition)
		instance, err = c.instantiateSourceCall(binding, node.Source, arguments, local, used, active, dynamic)
	} else if wrappers[selected] == nil {
		instance, err = c.instantiateSourceDescriptor(node.Wrappers[selected], DefinitionInstance{}, arguments, node.Name, local, used, active, dynamic)
	} else {
		bindings, bindErr := bindDefinitionArguments(header.template, arguments, local, used)
		if bindErr != nil {
			return DefinitionInstance{}, bindErr
		}
		instance, err = c.instantiateTemplate(header.template, bindings)
	}
	if err != nil {
		return DefinitionInstance{}, err
	}
	if node.Name != "" && (selected == len(wrappers) || wrappers[selected] != nil) && (header.implicitName == nil || header.bindsResult()) {
		result := definitionReferenceArgument(node.Name)
		if node.Source != nil {
			result.source = c.operandSource(node.Source.noun)
		}
		if header.implicitName == nil {
			instance, err = instance.bindResult(result)
			if err != nil {
				return DefinitionInstance{}, err
			}
		} else if instance.result == nil {
			instance.result = &result
		}
		instance.result.source = result.source
		if selected > 0 {
			local["Name"] = *instance.result
		}
	}
	if instance.result != nil && node.Name != "" {
		c.definitionUsed[strings.TrimPrefix(node.Name, "r#")] = true
	}
	if function := node.Definition.function; selected > 0 && function != nil && function.Native && len(values) > 0 {
		for index, input := range function.Constructor.Inputs {
			local[input.Key] = values[index]
		}
	}
	for index := selected - 1; index >= 0; index-- {
		if wrappers[index] == nil {
			instance, err = c.instantiateSourceDescriptor(node.Wrappers[index], instance, values, node.Name, local, used, active, dynamic)
		} else {
			instance, err = c.instantiateDescriptorWrapper(node.Wrappers[index], wrappers[index], instance, local, used)
		}
		if err != nil {
			return DefinitionInstance{}, err
		}
	}
	if node.local != nil && instance.result != nil {
		c.locals[node.local] = instance.result.selected(node.local)
		instance.call = nil // The source declaration consumes its result.
	}
	instance.before = append(before, instance.before...)
	instance.Symbol, instance.definition = node.Definition.ID, node.Definition
	return instance, nil
}

func (c *Compilation) constructionTemplates(node *constructionNode) ([]*DefinitionTemplate, int, error) {
	var err error
	wrappers := make([]*DefinitionTemplate, len(node.Wrappers))
	selected := -1
	for i, rule := range node.Wrappers {
		wraps := false
		if rule.Template == nil {
			_, wraps, err = c.sourceDescriptorObject(rule)
		} else {
			wrappers[i], err = ParseDefinitionTemplate(rule.Template.rawBytes, rule.Source.source.Span)
			if err == nil {
				var base string
				base, err = c.descriptorBaseSlot(rule, wrappers[i])
				wraps = base != ""
			}
		}
		if err != nil {
			return nil, -1, err
		}
		if !wraps {
			if selected >= 0 {
				return nil, -1, lerrors.InvalidInput.Errorf("constructor %s has competing descriptor definitions", node.Nominal)
			}
			selected = i
		}
	}
	return wrappers, selected, nil
}

// A wrapper refers to its base by a word from the target's canonical family.
// The rule's lexical environment owns aliases and inflections; a same-spelled
// foreign declaration is not the original target.
func (c *Compilation) descriptorBaseSlot(rule *descriptorRule, wrapper *DefinitionTemplate) (string, error) {
	base := ""
	for _, slot := range wrapper.Slots {
		if slot.Type != "" {
			continue
		}
		matches := false
		if rule.Target.definition == nil {
			matches = strings.EqualFold(slot.Name, rule.Target.String())
		} else if rule.Object != nil && rule.Object.noun != nil {
			query := &token{rawBytes: []byte(slot.Name), scope: rule.Object.noun.scope}
			binding, _, err := c.resolver().lookup(query)
			if err != nil {
				return "", err
			}
			if binding == nil {
				continue
			}
			record, err := canonicalRecord(binding.Record, c.Semantics.Aliases)
			if err != nil {
				return "", err
			}
			matches = record == rule.Target.definition
			if matches {
				if err := c.checkAssigned(binding.Record, nil); err != nil {
					return "", err
				}
			}
		}
		if matches {
			if base != "" {
				return "", lerrors.InvalidInput.Errorf("descriptor for %s has multiple base parameters", rule.Target)
			}
			base = slot.Name
		}
	}
	return base, nil
}

func definitionArgumentKey(name string, arguments map[string]DefinitionArgument, used map[string]bool) (string, error) {
	key := ""
	for candidate := range arguments {
		if strings.EqualFold(candidate, name) {
			if key != "" {
				return "", lerrors.AmbiguousReference.Errorf("parameter %s matches multiple input bindings", name)
			}
			key = candidate
		}
	}
	if key != "" && used != nil {
		used[key] = true
	}
	return key, nil
}

func (c *Compilation) instantiateDescriptorWrapper(rule *descriptorRule, wrapper *DefinitionTemplate, base DefinitionInstance, local map[string]DefinitionArgument, used map[string]bool) (DefinitionInstance, error) {
	baseSlot, err := c.descriptorBaseSlot(rule, wrapper)
	if err != nil {
		return DefinitionInstance{}, err
	}
	call := base.call
	if base.result != nil {
		base.call = nil // The wrapper receives the declaration and references its bound result.
	}
	bindings := make(map[string]DefinitionArgument, len(wrapper.Slots))
	for _, slot := range wrapper.Slots {
		if slot.Name == baseSlot {
			bindings[slot.Name] = DefinitionArgument{Kind: definitionArgDefinition.String(), Definition: &base}
			continue
		}
		key, err := definitionArgumentKey(slot.Name, local, used)
		if err != nil {
			return DefinitionInstance{}, err
		}
		if key != "" {
			bindings[slot.Name] = local[key]
		}
	}
	instance, err := c.instantiateTemplate(wrapper, bindings)
	if err == nil && instance.result == nil {
		instance.result, instance.call = base.result, call
	}
	return instance, err
}

// Callable structure follows authored constructors. This borrows the selected
// leaf's signature; executable expansion still traverses the original words.
func (c *Compilation) callableTemplate(node *constructionNode, active map[*record]bool) (*DefinitionTemplate, []*DefinitionTemplate, int, error) {
	rec := node.Definition
	if active[rec] {
		return nil, nil, 0, lerrors.Cycle.Errorf("recursive constructor %s", rec.ID)
	}
	active[rec] = true
	shape, err := c.recordDefinition(rec)
	template := shape.template
	if shape.object != nil {
		base, err := c.constructObject(shape.object, make(map[*descriptorRule]bool))
		if err != nil {
			return nil, nil, 0, err
		}
		template, _, _, err = c.callableTemplate(base, active)
		if err != nil || template == nil {
			return nil, nil, 0, err
		}
		supplied := len(base.Arguments)
		template.Slots = slices.DeleteFunc(template.Slots, func(slot DefinitionSlot) bool {
			if slot.Type != "Type" || supplied == 0 {
				return false
			}
			supplied--
			return true
		})
	}
	if err != nil || template == nil || !template.IsFunction() {
		return nil, nil, 0, err
	}
	wrappers, selected, err := c.constructionTemplates(node)
	if selected < 0 {
		selected = len(wrappers)
	} else if replacement := wrappers[selected]; replacement != nil {
		template = replacement
	} else {
		return nil, nil, 0, err
	}
	// A declaration wrapper may forward the selected item, never enclose
	// it in another item or publish a second copy.
	for _, wrapper := range wrappers[:selected] {
		if !wrapper.forwardsDeclaration() {
			return nil, nil, 0, lerrors.TypeMismatch.Errorf("callable wrapper must preserve the declaration")
		}
	}
	return template, wrappers, selected, err
}

func (t *DefinitionTemplate) forwardsDeclaration() bool {
	if t == nil || len(t.words) != 1 {
		return t != nil && t.identitySlot() != nil
	}
	word := t.words[0]
	if len(word) == 2 && len(word[0]) == 1 && word[0][0].text == "A" {
		word = word[1:]
	}
	return len(word) == 1 && len(word[0]) == 3 && word[0][0].text == "" && word[0][2].text == ""
}

// Value-taking metadata receives a named result, never a nested executable
// composition. Compiler AML binding preserves its once-only evaluation.
func (c *Compilation) atomArgument(argument DefinitionArgument) (DefinitionArgument, error) {
	if argument.atoms != nil {
		atoms := append([]DefinitionArgument(nil), (*argument.atoms)...)
		for index, value := range atoms {
			var err error
			atoms[index], err = c.atomArgument(value)
			if err != nil {
				return DefinitionArgument{}, err
			}
		}
		values := definitionAtomListArgument(atoms...)
		return values, nil
	}
	if argument.Definition == nil || argument.Definition.result != nil {
		return argument, nil
	}
	bound, err := argument.Definition.bindResult(definitionReferenceArgument(c.definitionLabel("")))
	if err != nil {
		return DefinitionArgument{}, err
	}
	bound.result.source = argument.source
	argument.Definition = &bound
	return argument, nil
}

// GI pairs patterns and operations in their respective category order.
// A supplied arm contributes to both lists at the point of substitution.
type definitionArms struct {
	patterns   []string
	operations [][]string
}

func (c *Compilation) instantiateTemplate(template *DefinitionTemplate, arguments map[string]DefinitionArgument) (DefinitionInstance, error) {
	if c.locals == nil {
		defer c.definitionScope()()
	}
	bindings := maps.Clone(arguments)
	if template.transfersResults() {
		fn, values := c.definitionReturn.function, bindings[template.Slots[0].Name].atoms
		if fn == nil || values == nil {
			return DefinitionInstance{}, lerrors.InvalidInput.Errorf("Results requires a callable body and its ordered values")
		}
		if len(*values) != len(fn.Constructor.Outputs) {
			return DefinitionInstance{}, lerrors.TypeMismatch.Errorf("Return requires %d values, got %d", len(fn.Constructor.Outputs), len(*values))
		}
		if !fn.Native {
			if err := checkArguments("Return value", fn.Constructor.signature.Outputs, *values); err != nil {
				return DefinitionInstance{}, err
			}
		}
	}
	for _, slot := range template.Slots {
		if _, ok := bindings[slot.Name]; ok && template.valueSlot(slot) {
			argument, err := c.atomArgument(bindings[slot.Name])
			if err != nil {
				return DefinitionInstance{}, err
			}
			bindings[slot.Name] = argument
		}
	}
	for _, slot := range template.bindingSlots {
		name := bindings[slot].reference
		if !validDefinitionNativeName(name) || name == "_" {
			return DefinitionInstance{}, template.failure(lerrors.TypeMismatch.Errorf("declaration requires a checked result label"))
		}
		for _, local := range c.locals {
			if strings.TrimPrefix(local.reference, "r#") == strings.TrimPrefix(name, "r#") {
				return DefinitionInstance{}, template.failure(lerrors.TypeMismatch.Errorf("declaration shadows local %q", name))
			}
		}
	}
	for _, name := range template.fixedLabels {
		if strings.Contains(name, "::") || !c.fixedCall(name, nil) {
			return DefinitionInstance{}, template.failure(lerrors.TypeMismatch.Errorf("binding %q can shadow a Callable or local value, use a checked Label", name))
		}
	}
	instance, err := template.Instantiate(bindings)
	if err != nil {
		return DefinitionInstance{}, err
	}
	// A Process operand was composed before its pattern was selected. Check
	// nested calls where that pattern introduces new names.
	checkPattern := func(name string, calls []string) error {
		if name != "" && (!c.fixedCall(name, nil) || slices.ContainsFunc(calls, func(key string) bool { return !c.fixedCall(key, []string{name}) })) {
			return template.failure(lerrors.TypeMismatch.Errorf("pattern %q can shadow a Callable or local value, use a checked Label", name))
		}
		return nil
	}
	for _, name := range template.patterns {
		if err := checkPattern(name, instance.fixedCalls); err != nil {
			return DefinitionInstance{}, err
		}
	}
	returns := template.transfersResults() || template.selection || template.paired
	for _, group := range template.branches {
		var arms definitionArms
		for _, child := range group {
			body := bindings[child.slot].Definition
			if pattern, calls := child.resolve(bindings); pattern != "" {
				arms.patterns = append(arms.patterns, scopedPattern(pattern))
				continue
			} else if body != nil && body.arms != nil {
				arms.patterns = append(arms.patterns, body.arms.patterns...)
				arms.operations = append(arms.operations, body.arms.operations...)
			} else {
				arms.operations = append(arms.operations, calls)
			}
			returns = returns && body != nil && body.returns
		}
		if template.paired {
			instance.arms = &arms
		}
		if len(arms.operations) != len(arms.patterns) {
			return DefinitionInstance{}, template.failure(lerrors.TypeMismatch.Errorf("keyed selection requires one operation for each pattern"))
		}
		for i, name := range arms.patterns {
			if err := checkPattern(name, arms.operations[i]); err != nil {
				return DefinitionInstance{}, err
			}
		}
	}
	for _, key := range template.fixedCalls {
		if !c.fixedCall(key, template.fixedLabels) {
			return DefinitionInstance{}, template.failure(lerrors.TypeMismatch.Errorf("call target %q requires a qualified native path or checked Callable", key))
		}
	}
	for _, name := range template.fixedLabels {
		c.definitionUsed[strings.TrimPrefix(name, "r#")] = true
	}
	instance.returns = instance.returns || returns
	return instance, nil
}
