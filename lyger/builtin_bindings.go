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

func (c *Compilation) instantiateBuiltin(name string, arguments map[string]DefinitionArgument) (DefinitionInstance, error) {
	rec, err := c.builtinRecord(name)
	if err != nil {
		return DefinitionInstance{}, err
	}
	return c.instantiateDefinition(rec, arguments)
}

func (c *Compilation) instantiateDefinition(rec *record, arguments map[string]DefinitionArgument) (DefinitionInstance, error) {
	return c.bindDefinition(rec, arguments, make(map[*record]bool), nil)
}

// Named builtin expansion uses the same selected source as a positional call.
// Nested applications keep the caller's expansion and capture guards.
func (c *Compilation) bindDefinition(rec *record, arguments map[string]DefinitionArgument, active, dynamic map[*record]bool) (DefinitionInstance, error) {
	if c.locals == nil {
		defer c.definitionScope()()
	}
	used := make(map[string]bool)
	result, err := c.instantiateSourceCall(rec, nil, nil, arguments, used, active, dynamic)
	if err != nil {
		return DefinitionInstance{}, err
	}
	for name := range arguments {
		if !used[name] {
			return DefinitionInstance{}, lerrors.InvalidInput.Errorf("definition %s received unused argument %s", rec.ID, name)
		}
	}
	return result, nil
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
			record, err := (semanticResolver{scopes: c.Scope, semantics: c.Semantics}).reference(query)
			if err != nil {
				return "", err
			}
			matches = record == rule.Target.definition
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
func (c *Compilation) callableTemplate(rec *record, active map[*record]bool) (*DefinitionTemplate, error) {
	rec, err := canonicalRecord(rec, c.Semantics.Aliases)
	if err != nil {
		return nil, err
	}
	if active[rec] {
		return nil, lerrors.Cycle.Errorf("recursive constructor %s", rec.ID)
	}
	active[rec] = true
	defer delete(active, rec)
	shape, err := c.recordDefinition(rec)
	if err != nil || shape.template != nil || shape.object == nil {
		return shape.template, err
	}
	node, err := c.constructObject(shape.object, make(map[*descriptorRule]bool))
	if err != nil {
		return nil, err
	}
	template, err := c.callableTemplate(node.Definition, active)
	if err != nil || template == nil || !template.IsFunction() {
		return nil, err
	}
	wrappers, selected, err := c.constructionTemplates(node)
	if err != nil {
		return nil, err
	}
	if selected >= 0 {
		template = wrappers[selected]
	}
	if template == nil {
		return nil, nil
	}
	bound := *template
	bound.Slots = nil
	supplied := 0
	for _, slot := range template.Slots {
		if slot.Type == "Type" && supplied < len(node.Arguments) {
			supplied++
			continue
		}
		bound.Slots = append(bound.Slots, slot)
	}
	return &bound, nil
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
		values.tuple = argument.tuple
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

func (c *Compilation) instantiateTemplate(template *DefinitionTemplate, arguments map[string]DefinitionArgument) (DefinitionInstance, error) {
	if c.locals == nil {
		defer c.definitionScope()()
	}
	bindings := maps.Clone(arguments)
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
	patterns := slices.Clip(template.patterns)
	var bodies []string
	for _, part := range template.branches {
		expression := part
		if child := bindings[part].Definition; child != nil {
			expression = ungroupPattern(child.Expression)
		}
		// GI pairs Calculations and Operations in their respective orders.
		head, metadata, _ := strings.Cut(expression, "{|")
		if strings.TrimSpace(head) == "E" && strings.HasSuffix(metadata, "|}") && strings.Count(metadata, "|}") == 1 {
			_, value, _ := strings.Cut(metadata, ":")
			patterns = append(patterns, scopedPattern(strings.TrimSuffix(value, "|}")))
		} else {
			bodies = append(bodies, part)
		}
	}
	for i, name := range patterns {
		if name == "" {
			continue
		}
		calls := instance.fixedCalls
		// Enclosing loop bindings apply to every arm.
		if arm := i - len(template.patterns); arm >= 0 && len(bodies) == len(patterns)-len(template.patterns) && len(template.fixedCalls) == 0 {
			if body := bindings[bodies[arm]].Definition; body != nil {
				calls = body.fixedCalls
			}
		}
		if !c.fixedCall(name, nil) || slices.ContainsFunc(calls, func(key string) bool { return !c.fixedCall(key, []string{name}) }) {
			return DefinitionInstance{}, template.failure(lerrors.TypeMismatch.Errorf("pattern %q can shadow a Callable or local value, use a checked Label", name))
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
	instance.returns = template.returns(bindings, instance.sequence, bodies)
	return instance, nil
}
