package Lyger

import (
	"fmt"

	"github.com/l-programming-language/l/lerrors"
)

// sourceMember preserves the ordering of file wrappers and nested Classes.
// It has no relationship to lexical scope, runtime activation or value ownership.
type sourceMember struct {
	Object    *object
	Class     *class
	functions []*constructionNode
}

// amlSourceMember is the matching ordered content projection. The typed slices
// on chapter/text remain catalog projections; rendering traverses these members.
type amlSourceMember struct {
	Sentence *sentence
	Text     *text
}

func (c *Compilation) lowerSourceMembers(nodes []*constructionNode, body []DefinitionInstance, packageName, parent string, active map[*constructionNode]bool) ([]sourceMember, []amlSourceMember, error) {
	var members []sourceMember
	var contents []amlSourceMember
	for _, node := range nodes {
		if node == nil || node.Name == "" {
			return nil, nil, lerrors.InvalidInput.Errorf("source hierarchy requires a named Class or Object")
		}
		if active[node] {
			return nil, nil, lerrors.Cycle.Errorf("recursive source construction %q", node.Name)
		}
		active[node] = true
		switch node.Nominal {
		case "object":
			obj := newRootObject(node.Name)
			file := &sentence{Name: node.Name, Type: "Object"}
			var dependencies []DefinitionInstance
			for _, function := range node.Children {
				if function == nil {
					return nil, nil, lerrors.InvalidInput.Errorf("object %q has a nil function", node.Name)
				}
				instance, err := c.lowerFunction(function, body)
				if err != nil {
					return nil, nil, fmt.Errorf("lower object %q: %w", node.Name, err)
				}
				appendDefinitionWords(file, instance)
				dependencies = append(dependencies, instance.Dependencies...)
				obj.Attributes = append(obj.Attributes, &attribute{ID: function.Name, Definition: &def{ID: function.Name, Text: instance.Expression, Type: "Function", Compilation: []byte(instance.Expression)}})
			}
			selected, err := definitionClosure(dependencies...)
			if err != nil {
				return nil, nil, err
			}
			for _, dependency := range selected {
				appendDefinitionWords(file, dependency)
			}
			members = append(members, sourceMember{Object: obj, functions: node.Children})
			contents = append(contents, amlSourceMember{Sentence: file})
		case "class":
			group := &class{ID: node.Name, Meta: map[string]string{"Type": rootComponentType, "Package": packageName, "Location": rootServiceLocation, "Parent": parent}}
			content := &text{Name: node.Name, Type: "Class"}
			children, childContents, err := c.lowerSourceMembers(node.Children, body, packageName, node.Name, active)
			if err != nil {
				return nil, nil, fmt.Errorf("lower class %q: %w", node.Name, err)
			}
			group.members, content.members = children, childContents
			for i, child := range children {
				if child.Object != nil {
					group.Objects = append(group.Objects, child.Object)
					content.sentences = append(content.sentences, childContents[i].Sentence)
				} else {
					group.Children = append(group.Children, child.Class)
					content.children = append(content.children, childContents[i].Text)
				}
			}
			members = append(members, sourceMember{Class: group})
			contents = append(contents, amlSourceMember{Text: content})
		default:
			return nil, nil, lerrors.TypeMismatch.Errorf("source hierarchy child must be a Class or Object, got %s", node.Nominal)
		}
		delete(active, node)
	}
	return members, contents, nil
}

// Source-owned grouping is preserved for both selected declarations and their
// dependencies. No native body or alternative source wrapper is synthesized.
func appendDefinitionWords(file *sentence, definition DefinitionInstance) {
	words := definition.Words
	if len(words) == 0 {
		words = [][]string{{definition.Expression}}
	}
	for _, expressions := range words {
		word := &w{Type: "Word"}
		for _, expression := range expressions {
			word.Syllables = append(word.Syllables, &s{Type: "Syllable", CompiledBytes: []byte(expression)})
		}
		file.Words = append(file.Words, word)
	}
}

func orderedSourceMembers(objects []*object, classes []*class, members []sourceMember) ([]sourceMember, error) {
	return orderedMembers(objects, classes, members,
		func(file *object, group *class) sourceMember { return sourceMember{Object: file, Class: group} },
		func(member sourceMember) (*object, *class) { return member.Object, member.Class })
}

func orderedAMLSourceMembers(sentences []*sentence, texts []*text, members []amlSourceMember) ([]amlSourceMember, error) {
	return orderedMembers(sentences, texts, members,
		func(file *sentence, group *text) amlSourceMember { return amlSourceMember{Sentence: file, Text: group} },
		func(member amlSourceMember) (*sentence, *text) { return member.Sentence, member.Text })
}

// Both graph and AML preserve identity and interleaving. Only flat catalogs
// without an explicit order derive their member sequence from the two lists.
func orderedMembers[F, G, M any](files []*F, groups []*G, members []M, pair func(*F, *G) M, parts func(M) (*F, *G)) ([]M, error) {
	flat := members == nil
	fileSet, groupSet := make(map[*F]bool), make(map[*G]bool)
	for _, file := range files {
		if file == nil || fileSet[file] {
			return nil, lerrors.InvalidInput.Errorf("nil or duplicate %T membership", file)
		}
		fileSet[file] = true
		if flat {
			members = append(members, pair(file, nil))
		}
	}
	for _, group := range groups {
		if group == nil || groupSet[group] {
			return nil, lerrors.InvalidInput.Errorf("nil or duplicate %T membership", group)
		}
		groupSet[group] = true
		if flat {
			members = append(members, pair(nil, group))
		}
	}
	for _, member := range members {
		file, group := parts(member)
		if (file == nil) == (group == nil) || !fileSet[file] && !groupSet[group] {
			return nil, lerrors.InvalidInput.Errorf("%T order disagrees with membership", member)
		}
		delete(fileSet, file)
		delete(groupSet, group)
	}
	if len(fileSet)+len(groupSet) != 0 {
		return nil, lerrors.InvalidInput.Errorf("source order omits members")
	}
	return members, nil
}
