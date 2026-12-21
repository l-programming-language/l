package Lyger

import (
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// registrationSite borrows the grammar's declaration and value nodes. Sibling
// clauses are independent sites; clauses inside values remain definition bodies.
type registrationSite struct {
	subject   *subjectGram
	predicate *predicateGram
	clause    *clauseGram
	parameter bool
	resultOf  *clauseGram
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

func (s registrationSite) target() (*token, error) {
	if s.isAlias() {
		_, target, err := s.aliasOperands()
		return target, err
	}
	sb := s.subject
	if sb == nil || sb.noun == nil {
		return nil, nil
	}
	if !sb.noun.isDeclare() {
		return sb.noun, nil
	}
	return sb.noun, sb.checkLabel(sb.phrase != nil && (s.predicate != nil || s.resultOf != nil))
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

// Clauses nested in a value or directive own their modifiers. Visit each
// operand once, even when a singular field also aliases the first object.
func (s registrationSite) nestedClauses() []*clauseGram {
	var clauses []*clauseGram
	var visitPhrase func(*phraseGram)
	visitObject := func(object *objectGram) {
		if object == nil {
			return
		}
		if object.clause != nil {
			clauses = append(clauses, object.clause)
		}
		visitPhrase(object.phrase)
	}
	visitPhrase = func(phrase *phraseGram) {
		for ; phrase != nil; phrase = phrase.phrase {
			clauses = append(clauses, phrase.clauses...)
			if phrase.subject != nil {
				visitPhrase(phrase.subject.phrase)
			}
			for _, object := range phrase.orderedObjects() {
				visitObject(object)
			}
		}
	}
	for _, object := range s.clause.orderedObjects() {
		visitObject(object)
	}
	if s.clause != nil {
		visitPhrase(s.clause.phrase)
	}
	if s.subject != nil {
		visitPhrase(s.subject.phrase)
	}
	if s.predicate != nil {
		visitObject(s.predicate.obj)
	}
	return clauses
}

// walkRegistration visits ownership once, including definition bodies for
// visibility validation. Only executable grammar positions may register values.
func (sg *statementGram) walkRegistration(visit func(registrationSite, []*token, bool) error) error {
	if sg == nil {
		return lerrors.Internal.Errorf("registration requires statement grammar")
	}
	var walk func(registrationSite, []*token, []*clauseGram, []*conditionalGram, bool) error
	walk = func(site registrationSite, tokens []*token, clauses []*clauseGram, conditions []*conditionalGram, register bool) error {
		direct := append([]*clauseGram(nil), clauses...)
		nested := site.nestedClauses()
		if site.clause != nil {
			direct = append(direct, site.clause.clauses...)
		}
		if site.predicate != nil {
			direct = append(direct, site.predicate.clauses...)
			conditions = append(conditions, site.predicate.conditionals...)
		}
		var supplemental []registrationSite
		parameters := make(map[*subjectGram]bool)
		var signatures func(*objectGram)
		signatures = func(object *objectGram) {
			if object == nil {
				return
			}
			for phrase := object.phrase; phrase != nil; phrase = phrase.phrase {
				if phrase.gType == "phrase.signature" {
					for _, parameter := range phrase.subjects {
						if !parameters[parameter] {
							supplemental = append(supplemental, registrationSite{subject: parameter, parameter: true})
							parameters[parameter] = true
						}
					}
				}
				for _, child := range phrase.orderedObjects() {
					signatures(child)
				}
			}
		}
		signatures(site.valueObject())
		if site.clause != nil {
			for _, object := range site.clause.orderedObjects() {
				signatures(object)
			}
			for _, result := range site.clause.resultLabels() {
				supplemental = append(supplemental, registrationSite{subject: result, resultOf: site.clause})
			}
		}
		own := tokens
		for _, child := range supplemental {
			own = selectTokens(child.subject.tokens).remaining(own)
		}
		for _, child := range append(append([]*clauseGram(nil), direct...), nested...) {
			own = selectTokens(child.tokens).remaining(own)
		}
		for _, conditional := range conditions {
			own = selectTokens(conditional.tokens).remaining(own)
		}
		if err := visit(site, own, register); err != nil {
			return err
		}
		for _, child := range supplemental {
			if err := visit(child, child.subject.tokens, register); err != nil {
				return err
			}
		}
		seen := make(map[*clauseGram]bool)
		for _, group := range []struct {
			clauses  []*clauseGram
			register bool
		}{{direct, register}, {nested, false}} {
			for _, child := range group.clauses {
				if seen[child] {
					continue
				}
				seen[child] = true
				if err := walk(registrationSite{subject: child.subject, predicate: child.predicate, clause: child}, child.tokens, nil, nil, group.register); err != nil {
					return err
				}
			}
		}
		for _, conditional := range conditions {
			if err := walk(registrationSite{}, conditional.tokens, conditional.clauses, nil, register); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(registrationSite{subject: sg.subject, predicate: sg.predicate}, sg.tokens, sg.clauses, nil, true)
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
		if !site.isDescriptor() {
			for _, tok := range own {
				if tok.hasRole("conjunction", "exclusive") {
					return lerrors.Unsupported.Errorf("alternative actions or operands are unsupported")
				}
			}
		}
		target, err := site.target()
		if err != nil {
			return err
		}
		// A qualifier may bury the label inside an operand. Even a deferred
		// clause must own its declaration before it can be used as an alias.
		for _, tok := range own {
			if tok.isDeclare() && tok != target {
				if !register {
					return lerrors.Unsupported.Errorf("unsupported qualifier before declaration %q", tok.rawBytes)
				}
				return lerrors.Internal.Errorf("declaration token %q has no owning grammar site", tok.rawBytes)
			}
		}
		if register && target != nil && (target.isDeclare() || site.isDescriptor()) {
			sites = append(sites, site)
		}
		return nil
	})
	return sites, err
}
