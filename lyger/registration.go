package Lyger

import (
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// registrationSite borrows the grammar's declaration and value nodes. Sibling
// clauses are independent sites; clauses inside values remain definition bodies.
type registrationSite struct {
	label      *token
	subject    *subjectGram
	predicate  *predicateGram
	clause     *clauseGram
	parameter  bool
	resultOf   *clauseGram
	directives []*objectGram
}

func (s registrationSite) isAlias() bool {
	c := s.clause
	return c != nil && strings.HasPrefix(c.sType, "clause.associative.") &&
		(c.obj == nil || c.phrase != nil || c.obj.phrase != nil && c.obj.phrase.cType == "alias")
}

// Visibility belongs to the declaration. Only ownership may qualify its name.
func (sb *subjectGram) checkLabel(qualified bool) error {
	label := sb.nominalGram
	label.adjectives = valueModifiers(label.adjectives)
	return label.checkReference(qualified)
}

func (s registrationSite) aliasOperands() (*token, *token, error) {
	clause := s.clause
	phrase := clause.phrase
	if phrase == nil && clause.obj != nil {
		// In an applicative clause the operand can own the alias phrase.
		phrase = clause.obj.phrase
	}
	if phrase == nil || phrase.cType != "alias" {
		return nil, nil, lerrors.Syntax.Errorf("associative declaration requires an alias phrase")
	}
	target := phrase.subject
	if target == nil || target.noun == nil || !target.noun.isDeclare() {
		return nil, nil, lerrors.Syntax.Errorf("alias requires a quoted label")
	}
	if err := target.checkLabel(target.phrase != nil); err != nil {
		return nil, nil, err
	}
	if source := clause.subject; source != nil && source.noun != nil {
		return source.noun, target.noun, source.checkLabel(source.phrase != nil)
	}
	if source := clause.obj; source != nil && source.noun != nil {
		return source.noun, target.noun, source.checkReference(source.name != nil || source.clause != nil || source.phrase != nil && source.phrase != phrase)
	}
	return nil, nil, lerrors.Syntax.Errorf("alias requires a source")
}

func (s registrationSite) operands() (*token, *token, error) {
	if s.isAlias() {
		return s.aliasOperands()
	}
	sb := s.subject
	if sb == nil || sb.noun == nil {
		return nil, nil, nil
	}
	var err error
	if sb.noun.isDeclare() {
		err = sb.checkLabel(sb.phrase != nil && (s.predicate != nil || s.resultOf != nil))
	}
	return nil, sb.noun, err
}

func (s registrationSite) valueObject() *objectGram {
	if s.predicate != nil {
		if s.predicate.obj != nil {
			return s.predicate.obj
		}
		if s.predicate.cType == "descriptive" && len(s.predicate.clauses) > 0 {
			return s.predicate.clauses[0].obj
		}
	}
	if s.subject != nil && s.subject.phrase != nil {
		return s.subject.phrase.obj
	}
	return nil
}

func (s registrationSite) isDescriptor() bool {
	if (s.predicate != nil && s.predicate.cType == "descriptive") || (s.clause != nil && strings.HasPrefix(s.clause.sType, "clause.descriptive.")) {
		return true
	}
	obj := s.valueObject()
	return obj != nil && obj.noun != nil && obj.noun.tType == "type.lexeme.adjective"
}

func (s registrationSite) literal() (*token, error) {
	if obj := s.valueObject(); obj != nil {
		return definitionLiteral(obj.tokens)
	}
	return nil, nil
}

func (s registrationSite) declaration() (extractedDeclaration, error) {
	sb := s.subject
	if sb == nil || sb.noun == nil || !sb.noun.isDeclare() {
		return extractedDeclaration{}, lerrors.Internal.Errorf("declaration requires its original declaring subject")
	}
	value, kind, err := s.declarationValue()
	if err != nil {
		return extractedDeclaration{}, err
	}
	if value == nil || kind == "" {
		return extractedDeclaration{}, lerrors.Internal.Errorf("cannot extract declaration %q", sb.referenceID())
	}
	if s.predicate == nil && sb.isLexical() && value.Type == storageLexeme && s.clause != nil {
		value.Lexeme.POS = s.clause.cType
	}
	rec := &record{ID: sb.referenceID(), Type: kind, Value: value}
	if err := sb.finishDeclaration(rec); err != nil {
		return extractedDeclaration{}, err
	}
	return extractedDeclaration{Token: sb.noun, Record: rec}, nil
}

// The same operands own their nested clauses, Process bodies and signature
// labels. Traverse them together so registration and scope preparation agree.
func (s *registrationSite) children() (nested []*clauseGram, labels []registrationSite) {
	var phrase func(*phraseGram)
	object := func(o *objectGram) {
		if o == nil {
			return
		}
		if o.clause != nil {
			nested = append(nested, o.clause)
		}
		if o.directivePhrase() != nil {
			s.directives = append(s.directives, o)
		}
		phrase(o.phrase)
	}
	phrase = func(p *phraseGram) {
		for ; p != nil; p = p.phrase {
			nested = append(nested, p.clauses...)
			if p.subject != nil {
				phrase(p.subject.phrase)
			}
			if p.gType == "phrase.signature" {
				for _, param := range p.subjects {
					labels = append(labels, registrationSite{subject: param, parameter: true})
				}
			}
			for _, child := range p.orderedObjects() {
				object(child)
			}
		}
	}
	if s.subject != nil {
		phrase(s.subject.phrase)
	}
	if s.predicate != nil {
		object(s.predicate.obj)
	}
	if s.clause != nil {
		phrase(s.clause.phrase)
		for _, child := range s.clause.orderedObjects() {
			object(child)
		}
		for _, result := range s.clause.resultLabels() {
			labels = append(labels, registrationSite{subject: result, resultOf: s.clause})
		}
	}
	return nested, labels
}

// Only executable grammar positions may register values. Nested clauses
// still own their modifiers and visibility.
func (sg *statementGram) walkRegistration(visit func(registrationSite, []*token, bool) error) error {
	if sg == nil {
		return lerrors.Internal.Errorf("registration requires statement grammar")
	}
	var walk func(registrationSite, []*token, []*clauseGram, bool) error
	walk = func(site registrationSite, tokens []*token, clauses []*clauseGram, register bool) error {
		var conditions []*conditionalGram
		direct := clauses[:len(clauses):len(clauses)]
		nested, supplemental := site.children()
		if site.clause != nil {
			direct = append(direct, site.clause.clauses...)
		}
		if site.predicate != nil {
			direct = append(direct, site.predicate.clauses...)
			conditions = site.predicate.conditionals
		}
		excluded := selectTokens()
		for _, child := range supplemental {
			excluded.add(child.subject.tokens...)
		}
		children := append(direct, nested...)
		addGrammarTokens(excluded, children...)
		addGrammarTokens(excluded, conditions...)
		if err := visit(site, excluded.remaining(tokens), register); err != nil {
			return err
		}
		for _, child := range supplemental {
			if err := visit(child, child.subject.tokens, register); err != nil {
				return err
			}
		}
		seen := make(map[*clauseGram]bool)
		for i, child := range children {
			if seen[child] {
				continue
			}
			seen[child] = true
			next := registrationSite{subject: child.subject, predicate: child.predicate, clause: child}
			if err := walk(next, child.tokens, nil, register && i < len(direct)); err != nil {
				return err
			}
		}
		for _, conditional := range conditions {
			if err := walk(registrationSite{}, conditional.tokens, conditional.clauses, register); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(registrationSite{subject: sg.subject, predicate: sg.predicate}, sg.tokens, sg.clauses, true)
}

func (sg *statementGram) registrationSites() ([]registrationSite, error) {
	var sites []registrationSite
	err := sg.walkRegistration(func(site registrationSite, own []*token, register bool) error {
		// A directive owns its modifiers even when expansion is deferred.
		// Conditions and descriptor alternatives have separate semantics.
		if clause := site.clause; clause != nil {
			for _, adverb := range clause.adverbs {
				if adverb.getPOS(true) == "adverb" && adverb.tType != "adverbs.progression.root" && !adverb.hasRole("adverb", publicVisibilityRole) {
					return lerrors.Unsupported.Errorf("unsupported action modifier %q", adverb.rawBytes)
				}
			}
		}
		_, target, err := site.operands()
		if err != nil {
			return err
		}
		// A qualifier may bury the label inside an operand. Even a deferred
		// clause must own its declaration before it can be used as an alias.
		descriptor := site.isDescriptor()
		for _, tok := range own {
			if !descriptor && tok.hasRole("conjunction", "exclusive") {
				return lerrors.Unsupported.Errorf("alternative actions or operands are unsupported")
			}
			if tok.isDeclare() && tok != target {
				if !register {
					return lerrors.Unsupported.Errorf("unsupported qualifier before declaration %q", tok.rawBytes)
				}
				return lerrors.Internal.Errorf("declaration token %q has no owning grammar site", tok.rawBytes)
			}
		}
		if register && target != nil && (target.isDeclare() || descriptor) {
			site.label = target
			site.directives = nil
			sites = append(sites, site)
		}
		return nil
	})
	return sites, err
}
