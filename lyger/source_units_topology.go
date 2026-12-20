package Lyger

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/l-programming-language/l/lerrors"
)

// prepareSourceTopology connects the already resolved source graph. Classes are
// modules, Objects remain files, and neither creates a runtime activation.
// Compiler-owned roots contain only source structure or the entry call;
// the original Object bodies are never flattened, moved, or reparsed.
func (c *Compilation) prepareSourceTopology(app *App, book *book) error {
	if len(app.Services) == 1 && len(app.Services[0].Classes) == 0 && len(app.Services[0].Objects) == 1 {
		return nil // Preserve the established ordinary one-file bundle interface.
	}
	if len(app.Services) != len(book.Chapters) {
		return lerrors.Internal.Errorf("Rust source topology has inconsistent Services and Chapters")
	}
	used := map[string]bool{}
	var main DefinitionArgument
	var mainService *service
	var visit func([]sourceMember, string, *service) error
	visit = func(members []sourceMember, prefix string, service *service) error {
		for _, member := range members {
			if member.Object != nil {
				object := member.Object
				used[object.ID] = true
				object.Module = &sourceModule{Name: sourceModuleName(object.ID), Visibility: "crate"}
				for _, function := range member.functions {
					if function.Name == "main" {
						if main.callable != nil {
							return lerrors.InvalidInput.Errorf("Rust application %s has multiple main functions", app.buildName())
						}
						if len(function.Inputs) != 0 || len(function.Outputs) != 0 {
							return lerrors.InvalidInput.Errorf("main requires No Inputs and No Outputs")
						}
						mainService = service
						main = definitionReferenceArgument(prefix + object.Module.Name + "::" + function.Name)
						main.callable = &callableReference{entry: object}
					}
				}
			} else if member.Class != nil {
				group := member.Class
				used[group.ID] = true
				group.Module = &sourceModule{Name: sourceModuleName(group.ID), Visibility: "crate"}
				if err := visit(group.members, prefix+group.Module.Name+"::", service); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, service := range app.Services {
		if err := visit(service.members, "", service); err != nil {
			return err
		}
	}
	if main.callable == nil {
		return lerrors.InvalidInput.Errorf("Rust application %s requires one main function", app.buildName())
	}
	var rootClasses func([]sourceMember, []amlSourceMember) error
	rootClasses = func(members []sourceMember, contents []amlSourceMember) error {
		if len(members) != len(contents) {
			return lerrors.Internal.Errorf("Rust Class topology lost source order")
		}
		for index, member := range members {
			if member.Class == nil {
				continue
			}
			group, text := member.Class, contents[index].Text
			if text == nil || text.Name != group.ID {
				return lerrors.Internal.Errorf("Rust Class topology and content disagree")
			}
			if err := rootClasses(group.members, text.members); err != nil {
				return err
			}
			name := allocateName(used, "__l_class_"+sourceModuleName(group.ID))
			root, content, err := c.sourceTopologyRoot(name, nil)
			if err != nil {
				return err
			}
			group.Root = name
			group.Objects = append(group.Objects, root)
			group.members = append(group.members, sourceMember{Object: root})
			text.sentences = append(text.sentences, content)
			text.members = append(text.members, amlSourceMember{Sentence: content})
		}
		return nil
	}
	for index, service := range app.Services {
		chapter := book.Chapters[index]
		if chapter.Name != service.ID {
			return lerrors.Internal.Errorf("Rust Service topology and content disagree")
		}
		if err := rootClasses(service.members, chapter.members); err != nil {
			return err
		}
		var root *object
		var entryCall *DefinitionArgument
		kind, name := "lib", sourceModuleName(service.ID)
		if service == mainService {
			kind, name = "bin", app.buildName()
			if slices.Contains(service.Objects, main.callable.entry) {
				root = main.callable.entry
			} else {
				entryCall = &main
			}
		}
		if root == nil {
			id := allocateName(used, "__l_service_"+sourceModuleName(service.ID))
			var content *sentence
			var err error
			root, content, err = c.sourceTopologyRoot(id, entryCall)
			if err != nil {
				return err
			}
			service.Objects = append(service.Objects, root)
			service.members = append(service.members, sourceMember{Object: root})
			chapter.sentences = append(chapter.sentences, content)
			chapter.members = append(chapter.members, amlSourceMember{Sentence: content})
		}
		service.Target = &sourceTarget{Kind: kind, Name: name, Root: root.ID, Primary: service == mainService}
	}
	app.Meta["StructureVersion"] = "2"
	return nil
}

func (c *Compilation) sourceTopologyRoot(name string, entryCall *DefinitionArgument) (*object, *sentence, error) {
	root := newRootObject(name)
	content := &sentence{Name: name, Type: "Object", Words: []*w{{Type: "Word", Syllables: []*s{{Type: "Syllable", CompiledBytes: []byte("A")}}}}}
	if entryCall != nil {
		call, err := c.applyCallable(*entryCall, nil, make(map[*record]bool), nil)
		if err != nil {
			return nil, nil, err
		}
		body, err := c.instantiateBuiltin("Process", map[string]DefinitionArgument{"Definitions": {Kind: "Syllables", Syllables: []string{"BOM^" + call.Expression}}})
		if err != nil {
			return nil, nil, err
		}
		entry, err := c.instantiateBuiltin("Function", map[string]DefinitionArgument{
			"Name": {Kind: "Text", Text: "main"}, "Inputs": {Kind: "Props"}, "Outputs": {Kind: "Texts"},
			"Process": {Kind: "Definition", Definition: &body},
		})
		if err != nil {
			return nil, nil, err
		}
		expression := entry.Expression
		content.Words[0].Syllables = append(content.Words[0].Syllables, &s{Type: "Syllable", CompiledBytes: []byte(expression)})
		root.Attributes = []*attribute{{ID: "main", Definition: &def{ID: "main", Type: "Function", Text: expression, Compilation: []byte(expression)}}}
	}
	return root, content, nil
}

func allocateName(used map[string]bool, base string) string {
	name := base
	for suffix := 1; used[name]; suffix++ {
		name = fmt.Sprintf("%s_%d", base, suffix)
	}
	used[name] = true
	return name
}

// Rust module names are a compiler namespace. Preserve ordinary source names;
// reserve the encoding prefix too, so a native-looking source name cannot
// collide with the encoding of a keyword or another non-identifier spelling.
func sourceModuleName(name string) string {
	if name != "_" && !strings.HasPrefix(name, "__l_name_") && !strings.HasPrefix(name, "r#") &&
		utf8.RuneCountInString(name) == len(name) && validDefinitionNativeName(name) {
		return name
	}
	return fmt.Sprintf("__l_name_%x", []byte(name))
}
