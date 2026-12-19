package Lyger

import (
	"slices"
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// Lexical fields are optional. Build their association set directly instead of
// sorting them into a temporary token slice and then constructing the same set.
func selectLexicalTokens(groups ...[]*token) tokenSelection {
	selected := selectTokens(groups...)
	delete(selected, nil)
	return selected
}

// grammeme is the base structure of any Grammar in L
type grammeme struct {
	ID        string            `json:"id,omitempty"`
	Structure string            `json:"structure,omitempty"`
	Cases     map[string]string `json:"cases,omitempty"`
	Category  string            `json:"category,omitempty"`
	Class     string            `json:"class,omitempty"`
}

// getCase returns either an error or a caseStr
func (g *grammeme) getCase(caseType string) (string, error) {
	if caseStr, ok := g.Cases[caseType]; ok {
		return caseStr, nil
	}
	return "", lerrors.InvalidConfiguration.Errorf("%s", "case missing for: "+caseType)
}

// getCasedStructure inputs a case type, then returns the structure string with case string sub
func (g *grammeme) getCasedStructure(caseType string) (string, error) {
	if caseType == "NONE" || caseType == "UNKNOWN" {
		return g.Structure, nil
	}
	caseStr, err := g.getCase(caseType)
	if err != nil {
		return g.Structure, err
	}
	return strings.Replace(g.Structure, "CASE", caseStr, -1), nil
}

// conditionGram holds data for the noun being acted in a statement
type conditionGram struct {
	sType        string
	gType        string
	cType        string
	rule         *grammeme
	tokens       []*token
	values       []*valueGram
	article      *token
	adverb       *token
	verb         *token
	prepositions []*token
	gram         *grammar
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *conditionGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens(sb.prepositions, []*token{sb.article, sb.adverb, sb.verb})
	for _, c := range sb.values {
		selected.add(c.tokens...)
	}
	return selected.remaining(sb.tokens)
}

// loadTyping parses sType into gType (grammar type) and cType (case type)
func (sb *conditionGram) loadTyping(sType string) error {
	return (grammarTyping{&sb.sType, &sb.gType, &sb.cType}).load(sType, familyCondition, grammarCaseInferred)
}

func (sb *conditionGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyValue:
		vGram, sErr := buildGrammarNode(initValueGram(term.Name, sb.getUnassociatedTokens(), sb.gram))
		if sErr != nil {
			return sErr
		}
		sb.values = append(sb.values, vGram)
	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled CONDITION Grammar Type: "+term.className())
	}
	return nil
}

// lexSwitch inits associates tokens to conditionGram fields based on the decoded term and token order
func (sb *conditionGram) lexSwitch(term grammarTerm) error {
	// VERB.COMPARATIVE.ACTIVE and VERB.APPROPRIATIVE.ACTIVE retain their cases.
	var destination **token
	switch {
	case term.Kind == termLexical && term.POS == posAdverb:
		destination = &sb.adverb
	case term.Kind == termLexical && term.POS == posVerb:
		destination = &sb.verb
	case term.Kind == termLexical && term.POS == posArticle:
		destination = &sb.article
	case term.Kind == termLexical && term.POS == posPreposition:
		prep, err := term.lexicalToken(sb.getUnassociatedTokens(), lexicalMatchQualified)
		if err != nil {
			return err
		}
		if prep != nil {
			sb.prepositions = append(sb.prepositions, prep)
		}
		return nil
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Condition Lex Type: "+term.className())
	}
	matched, err := term.lexicalToken(sb.getUnassociatedTokens(), lexicalMatchQualified)
	if err != nil {
		return err
	}
	*destination = matched
	return nil
}

func (sb *conditionGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (conditionGram).clone, (*conditionGram).gramSwitch, (*conditionGram).lexSwitch, nil)
}

func (sb *conditionGram) caseBuild() error {
	return selectGrammarCase(sb, sb.rule.Cases, (conditionGram).clone, (*conditionGram).buildProcess, (*conditionGram).getUnassociatedTokens, func(s *conditionGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *conditionGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

func initConditionGram(sType string, tokens []*token, gram *grammar) (*conditionGram, error) {
	r := &conditionGram{tokens: tokens, gram: gram}
	if len(tokens) == 0 {
		return r, lerrors.Syntax.Errorf("error: condition initialized with empty slice of tokens")
	}
	if err := r.loadTyping(sType); err != nil {
		return r, err
	}
	var err error
	r.rule, err = gram.getGrammeme(r.gType)
	if err != nil {
		r.tokens = nil
	}
	return r, err
}

// conditionalGram holds data for the noun being acted in a statement
type conditionalGram struct {
	sType        string
	gType        string
	cType        string
	rule         *grammeme
	tokens       []*token
	evaluations  []*token // i.e. if / else / else, if / while / otherwise
	conditions   []*conditionGram
	conjunctions []*token // and / or
	adverb       *token   // i.e. "then"
	gram         *grammar
	clauses      []*clauseGram
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *conditionalGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens(sb.evaluations, sb.conjunctions, []*token{sb.adverb})
	for _, c := range sb.conditions {
		selected.add(c.tokens...)
	}
	for _, clause := range sb.clauses {
		selected.add(clause.tokens...)
	}
	return selected.remaining(sb.tokens)
}

// subTypeSwitch checks for a conditionalGram subType if one isn't provided in the sType
func (sb *conditionalGram) subTypeSwitch() string {
	if len(sb.tokens) > 0 && sb.tokens[0].getPOS(true) == "evaluations" {
		switch sb.tokens[0].tType {
		case "evaluations.conditional.root":
			return "if"
		case "evaluations.exceptional.root":
			return "else.else"
		case "evaluations.alternative.root":
			return "other"
		case "evaluations.iterative.root":
			return "while"
		}
	}
	return ""
}

// loadTyping parses sType into gType (grammar type) and cType (case type)
func (sb *conditionalGram) loadTyping(sType string) error {
	typing := grammarTyping{&sb.sType, &sb.gType, &sb.cType}
	if err := typing.decode(sType); err != nil {
		return err
	}
	if !strings.Contains(sb.sType, ".") {
		subType := sb.subTypeSwitch()
		if subType == "" {
			return lerrors.Syntax.Errorf("conditional typing error: first token of a conditional must be a conjunctive")
		}
		sb.sType += "." + subType
	}
	typing.decompose(familyConditional, grammarCaseInferred)
	return nil
}

func (sb *conditionalGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyClause:
		return buildGrammarChildren(&sb.clauses, &sb.conjunctions, buildGrammarClauses, term, sb.getUnassociatedTokens(), sb.gram)

	case term.Kind == termGrammar && term.Family == familyCondition:
		return buildGrammarChildren(&sb.conditions, &sb.conjunctions, buildGrammarConditions, term, sb.getUnassociatedTokens(), sb.gram)

	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled CONDITIONAL Grammar Type: "+term.className())
	}
	return nil
}

// lexSwitch inits associates tokens to conditionalGram fields based on the decoded term and token order
func (sb *conditionalGram) lexSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termLexical && term.POS == posEvaluation:
		return term.associateLexicalTokens(sb.getUnassociatedTokens(), &sb.evaluations, lexicalMatchClass)
	case term.Kind == termLexical && term.POS == posConjunction:
		return term.associateLexicalTokens(sb.getUnassociatedTokens(), &sb.conjunctions, lexicalMatchClass)
	case term.Kind == termLexical && term.POS == posAdverb:
		return term.associateLexicalToken(sb.getUnassociatedTokens(), &sb.adverb, lexicalMatchClass)
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled CONDITIONAL Lex Type: "+term.className())
	}
}

func (sb *conditionalGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (conditionalGram).clone, (*conditionalGram).gramSwitch, (*conditionalGram).lexSwitch, nil)
}

func (sb *conditionalGram) caseBuild() error {
	return selectGrammarCase(sb, sb.rule.Cases, (conditionalGram).clone, (*conditionalGram).buildProcess, (*conditionalGram).getUnassociatedTokens, func(s *conditionalGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *conditionalGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

func initConditionalGram(sType string, tokens []*token, gram *grammar) (*conditionalGram, error) {
	r := &conditionalGram{tokens: tokens, gram: gram}
	if len(tokens) == 0 {
		return r, lerrors.Syntax.Errorf("error: conditional initialized with empty slice of tokens")
	}
	// An If owns only the prefix before Else.
	if tokens[0].tType == "evaluations.conditional.root" {
		if end := slices.IndexFunc(tokens, func(t *token) bool { return t.tType == "evaluations.exceptional.root" }); end >= 0 {
			r.tokens = tokens[:end:end]
		}
	}
	err := r.loadTyping(sType)
	if err == nil {
		r.rule, err = gram.getGrammeme(r.gType)
	}
	if err != nil {
		r.tokens = nil
	}
	return r, err
}

// Nominal nodes share lexical associations and selected forms. Their enclosing
// value, subject or object retains its own grammar cases and child relations.
type nominalGram struct {
	sType          string
	gType          string
	cType          string // case type if case
	rule           *grammeme
	tokens         []*token
	article        *token
	adjectives     []*token
	noun           *token
	nounForm       *tokenForm
	adjectiveForms []selectedTokenForm
	gram           *grammar
}

func initNominalGram(sType string, tokens []*token, gram *grammar, family grammarFamily) (nominalGram, error) {
	var r nominalGram
	if len(tokens) == 0 {
		return r, lerrors.Syntax.Errorf("error: %s initialized with empty slice of tokens", family)
	}
	if err := (grammarTyping{&r.sType, &r.gType, &r.cType}).load(sType, family, grammarCaseInferred); err != nil {
		return r, err
	}
	r.gram = gram
	g, err := gram.getGrammeme(r.gType)
	if err != nil {
		return r, err
	}
	r.rule, r.tokens = g, tokens
	return r, nil
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *nominalGram) getUnassociatedTokens() []*token {
	return selectLexicalTokens(sb.adjectives, []*token{sb.article, sb.noun}).remaining(sb.tokens)
}

// typeSwitch associates the nominal field with a typed token.
func (sb *nominalGram) typeSwitch(term grammarTerm) error {
	noun, err := term.typeToken(sb.getUnassociatedTokens())
	if err == nil && noun != nil {
		sb.noun = noun
	}
	return err
}

func (sb *nominalGram) associate(term grammarTerm, available []*token, kind string) error {
	switch {
	case term.Kind == termLexical && term.POS == posAdjective:
		return associateNominalAdjectives(term, available, &sb.adjectives, &sb.adjectiveForms)
	case term.Kind == termLexical && term.POS == posArticle:
		return term.associateLexicalToken(available, &sb.article, lexicalMatchClass)
	case term.Kind == termIdentifier:
		if err := term.associateLexicalToken(available, &sb.noun, lexicalMatchClass); err != nil {
			return err
		}
		if sb.noun != nil && nominalContext(sb.article, sb.adjectives) {
			sb.nounForm = sb.noun.nominalForm()
		}
		return nil
	default:
		return lerrors.InvalidConfiguration.Errorf("Unhandled %s Lex Type: %s", kind, term.className())
	}
}

// valueGram holds data for the primitive noun being acted in a statement.
type valueGram struct{ nominalGram }

func (sb *valueGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled VALUE Grammar Type: "+term.className())
	}
	return nil
}

func (sb *valueGram) lexSwitch(term grammarTerm) error {
	return sb.associate(term, sb.getUnassociatedTokens(), "VALUE")
}

func (sb *valueGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (valueGram).clone, (*valueGram).gramSwitch, (*valueGram).lexSwitch, (*valueGram).typeSwitch)
}

func (sb *valueGram) caseBuild() error {
	return selectGrammarCase(sb, sb.rule.Cases, (valueGram).clone, (*valueGram).buildProcess, (*valueGram).getUnassociatedTokens, func(s *valueGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *valueGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

func initValueGram(gType string, tokens []*token, gram *grammar) (*valueGram, error) {
	nominal, err := initNominalGram(gType, tokens, gram, familyValue)
	return &valueGram{nominalGram: nominal}, err
}

// subjectGram holds data for the noun being acted in a statement
type subjectGram struct {
	nominalGram
	phrase *phraseGram
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *subjectGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens(sb.adjectives, []*token{sb.article, sb.noun})
	if sb.phrase != nil {
		selected.add(sb.phrase.tokens...)
	}
	return selected.remaining(sb.tokens)
}

func (sb *subjectGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyPhrase:
		phrase, err := buildConstructorPhrase(term, sb.nounForm.projected(sb.noun), sb.adjectives, false, sb.getUnassociatedTokens(), sb.gram)
		if err != nil {
			return err
		}
		sb.phrase = phrase
	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Subject Grammar Type: "+term.className())
	}
	return nil
}

// lexSwitch inits associates tokens to subjectGram fields based on the decoded term and token order
func (sb *subjectGram) lexSwitch(term grammarTerm) error {
	available := sb.getUnassociatedTokens()
	if term.Kind == termLexical && term.POS == posAdjective {
		// A definitive subject names a value. A bound descriptor immediately
		// before the following phrase (or the end) is that reference, not a
		// modifier with a missing noun. Keep its lexical identity on the token.
		if sb.cType == "definitive" {
			for i, tok := range available {
				if tok.isPossessive() {
					continue
				}
				if tok.getPOS(true) != "adjective" {
					break
				}
				if tok.binding != nil && (i+1 == len(available) || available[i+1].getPOS(true) == "preposition" || available[i+1].getPOS(true) == "conjunction") {
					available = available[:i]
					break
				}
			}
		}
	}
	return sb.associate(term, available, "Subject")
}

// typeSwitch associates a native type used as a definite subject reference.
func (sb *subjectGram) typeSwitch(term grammarTerm) error {
	if term.Pattern != patternType {
		return lerrors.InvalidConfiguration.Errorf("unsupported subject type %s", term.Pattern.TokenType())
	}
	if sb.article == nil || sb.article.tType != "articles.definite.root" {
		return lerrors.Syntax.Errorf("a native type subject reference requires a definite article")
	}
	noun, err := term.typeToken(sb.getUnassociatedTokens())
	if err != nil {
		return err
	}
	sb.noun = noun
	return nil
}

func (sb *subjectGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (subjectGram).clone, (*subjectGram).gramSwitch, (*subjectGram).lexSwitch, (*subjectGram).typeSwitch)
}

func (sb *subjectGram) caseBuild() error {
	return selectGrammarCase(sb, inferredSignatureCases(sb.rule.Cases), (subjectGram).clone, (*subjectGram).buildProcess, (*subjectGram).getUnassociatedTokens, func(s *subjectGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *subjectGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

func initSubjectGram(gType string, tokens []*token, gram *grammar) (*subjectGram, error) {
	nominal, err := initNominalGram(gType, tokens, gram, familySubject)
	return &subjectGram{nominalGram: nominal}, err
}

// objectGram holds data for a non-subject noun in a statement
type objectGram struct {
	nominalGram
	clause *clauseGram
	phrase *phraseGram
	name   *valueGram
}

// Constructor arguments, signatures and directive bodies retain their authored
// order through the existing relation chain. Each relation owns its own fields.
func (sb *objectGram) signaturePhrase() *phraseGram {
	return sb.relationPhrase("phrase.signature")
}

func (sb *objectGram) directivePhrase() *phraseGram {
	return sb.relationPhrase("phrase.directive")
}

func (sb *objectGram) relationPhrase(kind string) *phraseGram {
	if sb != nil {
		for phrase := sb.phrase; phrase != nil; phrase = phrase.phrase {
			if phrase.gType == kind {
				return phrase
			}
		}
	}
	return nil
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *objectGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens(sb.adjectives, []*token{sb.article, sb.noun})
	if sb.clause != nil {
		selected.add(sb.clause.tokens...)
	}
	if sb.phrase != nil {
		selected.add(sb.phrase.tokens...)
	}
	if sb.name != nil {
		selected.add(sb.name.tokens...)
	}
	return selected.remaining(sb.tokens)
}

func (sb *objectGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyValue:
		return buildGrammarChild(&sb.name, initValueGram, term.Name, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familyClause:
		return buildGrammarChild(&sb.clause, initClauseGram, term.Name, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familyPhrase:
		phrase, err := buildConstructorPhrase(term, sb.nounForm.projected(sb.noun), sb.adjectives, sb.name != nil, sb.getUnassociatedTokens(), sb.gram)
		if err != nil {
			return err
		}
		sb.phrase = phrase
		return nil
	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Object Grammar Type: "+term.className())
	}
	return nil
}

// lexSwitch inits associates tokens to objectGram fields based on the decoded term and token order
func (sb *objectGram) lexSwitch(term grammarTerm) error {
	if term.Kind == termIdentifier {
		// A callable keeps the same optional pre-nominal name as other named
		// objects, while its enclosing rule still owns the explicit signature.
		available := sb.getUnassociatedTokens()
		if sb.cType == "callable" && len(available) > 0 && isText(available[0].rawBytes) {
			if err := buildGrammarChild(&sb.name, initValueGram, "value.text", available, sb.gram); err != nil {
				return err
			}
		}
	}
	return sb.associate(term, sb.getUnassociatedTokens(), "Object")
}

// typeSwitch inits associates tokens to objectGram fields based on the decoded type pattern and token order
func (sb *objectGram) typeSwitch(term grammarTerm) error {
	noun, err := term.typeToken(sb.getUnassociatedTokens())
	if err != nil || noun == nil {
		return err
	}
	if (term.Pattern == patternList || term.Pattern == patternDictionary) && noun.isRawType() {
		if !term.Optional {
			return lerrors.Syntax.Errorf("%s", "invalid instantiated iterative name: "+string(noun.rawBytes))
		}
		return nil
	}
	sb.noun = noun
	return nil
}

func (sb *objectGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (objectGram).clone, (*objectGram).gramSwitch, (*objectGram).lexSwitch, (*objectGram).typeSwitch)
}

func (sb *objectGram) caseBuild() error {
	return selectGrammarCase(sb, withoutGrammarCase(sb.rule.Cases, "callable", "argument", "type_argument"), (objectGram).clone, (*objectGram).buildProcess, (*objectGram).getUnassociatedTokens, func(s *objectGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *objectGram) build() error {
	if err := buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens); err != nil {
		return err
	}
	if sb.cType == "callable" && sb.signaturePhrase() == nil {
		return lerrors.Syntax.Errorf("callable constructor requires an explicit signature")
	}
	return nil
}

func initObjectGram(gType string, tokens []*token, gram *grammar) (*objectGram, error) {
	nominal, err := initNominalGram(gType, tokens, gram, familyObject)
	return &objectGram{nominalGram: nominal}, err
}

// phraseGram holds data for the noun being acted in a statement
type phraseGram struct {
	sType        string
	gType        string
	cType        string
	rule         *grammeme
	tokens       []*token
	prepositions []*token
	subject      *subjectGram
	obj          *objectGram
	phrase       *phraseGram
	clauses      []*clauseGram
	gram         *grammar
	conjunctions []*token

	objects     []*objectGram
	values      []*valueGram
	subjects    []*subjectGram
	markers     []*token
	objectLimit grammarArity
}

func (phrase *phraseGram) orderedObjects() []*objectGram {
	if phrase == nil {
		return nil
	}
	if len(phrase.objects) > 0 {
		return phrase.objects
	}
	if phrase.obj != nil {
		return []*objectGram{phrase.obj}
	}
	return nil
}

// subTypeSwitch checks for a phraseGram subType if one isn't provided in the sType
func (sb *phraseGram) subTypeSwitch() string {
	if len(sb.tokens) > 0 && sb.tokens[0].getPOS(true) == "preposition" {
		if sb.tokens[0].hasRole("preposition", "consignment.associative") && len(sb.tokens) > 1 {
			at := 1
			if sb.tokens[at].hasRole("article", "none") && len(sb.tokens) > at+1 {
				at++
			}
			if sb.tokens[at].hasRole("noun", "functional.inflective") && (at == 2 || len(sb.tokens) > at+2 && sb.tokens[at+2].isDeclare()) {
				return "signature"
			}
		}
		switch {
		case sb.tokens[0].hasRole("preposition", "conjoinment.objective"):
			return "objective"
		case sb.tokens[0].hasRole("preposition", "definement.declarative"):
			return "declarative"
		case sb.tokens[0].hasRole("preposition", "conjoinment.directive"):
			return "directive"
		default:
			return "generic"
		}
	}
	return ""
}

// loadTyping parses sType into gType (grammar type) and cType (case type)
func (sb *phraseGram) loadTyping(sType string) error {
	typing := grammarTyping{&sb.sType, &sb.gType, &sb.cType}
	if err := typing.decode(sType); err != nil {
		return err
	}
	if !strings.Contains(sb.sType, ".") {
		subType := sb.subTypeSwitch()
		if subType == "" {
			return lerrors.Syntax.Errorf("phrase typing error: first token of a phrase must be a preposition")
		}
		sb.sType += "." + subType
	}
	typing.decompose(familyPhrase, grammarCaseInferred)
	return nil
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *phraseGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens(sb.prepositions, sb.conjunctions)
	if sb.subject != nil {
		selected.add(sb.subject.tokens...)
	}
	if sb.phrase != nil {
		selected.add(sb.phrase.tokens...)
	}
	for _, c := range sb.clauses {
		selected.add(c.tokens...)
	}
	for _, object := range sb.orderedObjects() {
		selected.add(object.tokens...)
	}
	for _, subject := range sb.subjects {
		selected.add(subject.tokens...)
	}
	for _, value := range sb.values {
		selected.add(value.tokens...)
	}
	selected.add(sb.markers...)
	return selected.remaining(sb.tokens)
}

func (sb *phraseGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyValue:
		return buildGrammarChildren(&sb.values, &sb.conjunctions, buildGrammarValues, term, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familySubject:
		subjects, separators, err := grammarSequence(sb.getUnassociatedTokens(), term.Multiple, func(input []*token) (*subjectGram, []*token, error) {
			if sb.gType == "phrase.signature" {
				input = signatureTypePrefix(input)
			}
			subject, err := buildGrammarNode(initSubjectGram(term.Name, input, sb.gram))
			if err != nil {
				return nil, nil, err
			}
			return subject, subject.tokens, nil
		})
		if err != nil {
			return err
		}
		sb.subjects = append(sb.subjects, subjects...)
		if len(subjects) > 0 && sb.subject == nil {
			sb.subject = subjects[0]
		}
		sb.conjunctions = append(sb.conjunctions, separators...)

	case term.Kind == termGrammar && term.Family == familyObject:
		var objects []*objectGram
		var conjunctions []*token
		var err error
		if sb.gType == "phrase.signature" {
			objects, conjunctions, err = grammarSequence(sb.getUnassociatedTokens(), term.Multiple, func(input []*token) (*objectGram, []*token, error) {
				object, err := buildGrammarNode(initObjectGram(term.Name, signatureTypePrefix(input), sb.gram))
				if err != nil {
					return nil, nil, err
				}
				return object, object.tokens, nil
			})
		} else {
			objects, conjunctions, err = buildBoundedGrammarObjects(term, sb.getUnassociatedTokens(), sb.gram, sb.objectLimit)
		}
		if err != nil {
			return err
		}
		sb.objects = append(sb.objects, objects...)
		if len(objects) > 0 && sb.obj == nil {
			sb.obj = objects[0]
		}
		sb.conjunctions = append(sb.conjunctions, conjunctions...)

	case term.Kind == termGrammar && term.Family == familyPhrase:
		return buildGrammarChild(&sb.phrase, initPhraseGram, term.Name, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familyClause:
		return buildGrammarChildren(&sb.clauses, &sb.conjunctions, buildGrammarClauses, term, sb.getUnassociatedTokens(), sb.gram)

	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Type: "+term.className())
	}
	return nil
}

// lexSwitch inits associates tokens to phraseGram fields based on the decoded term and token order
func (sb *phraseGram) lexSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termLexical && (term.POS == posNoun || term.POS == posArticle || term.POS == posConjunction):
		available := sb.getUnassociatedTokens()
		if len(available) == 0 || !available[0].hasRole(term.POS.String(), term.Qualifier) {
			return lerrors.Syntax.Errorf("expected %s", term.Name)
		}
		sb.markers = append(sb.markers, available[0])
		return nil
	case term.Kind == termLexical && term.POS == posPreposition:
		return term.associateLexicalTokens(sb.getUnassociatedTokens(), &sb.prepositions, lexicalMatchQualified)
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Type: "+term.className())
	}
}

func (sb *phraseGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (phraseGram).clone, (*phraseGram).gramSwitch, (*phraseGram).lexSwitch, nil)
}

func (sb *phraseGram) caseBuild() error {
	return selectGrammarCase(sb, inferredSignatureCases(sb.rule.Cases), (phraseGram).clone, (*phraseGram).buildProcess, (*phraseGram).getUnassociatedTokens, func(s *phraseGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *phraseGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

func initPhraseGram(sType string, tokens []*token, gram *grammar) (*phraseGram, error) {
	r := &phraseGram{tokens: tokens, gram: gram}
	if len(tokens) == 0 {
		return r, lerrors.Syntax.Errorf("error: phrase initialized with empty slice of tokens")
	}
	err := r.loadTyping(sType)
	if err == nil {
		r.rule, err = gram.getGrammeme(r.gType)
	}
	return r, err
}

// clauseGram holds data for the noun being acted in a statement
// HINT: ALL CLAUSES START WITH [ADVERB]* | VERB ...
type clauseGram struct {
	sType        string
	gType        string
	cType        string
	rule         *grammeme
	tokens       []*token
	adverbs      []*token
	prepositions []*token // i.e. in clause.receptive.active
	verb         *token
	verbForm     *tokenForm
	obj          *objectGram  // i.e. in clause.declarative.active
	subject      *subjectGram // i.e. in clause.definitive.applicative
	predicate    *predicateGram
	phrase       *phraseGram
	clauses      []*clauseGram
	gram         *grammar
	conjunctions []*token

	objects []*objectGram
	values  []*valueGram
	phrases []*phraseGram
}

func (clause *clauseGram) orderedObjects() []*objectGram {
	if clause == nil {
		return nil
	}
	if len(clause.objects) > 0 {
		return clause.objects
	}
	if clause.obj != nil {
		return []*objectGram{clause.obj}
	}
	return nil
}

// loadTyping validates a contextual form against the selected lexical identity.
// The view is committed only after the complete statement succeeds.
func (sb *clauseGram) loadTyping(sType string) error {
	typing := grammarTyping{&sb.sType, &sb.gType, &sb.cType}
	if err := typing.decode(sType); err != nil {
		return err
	}
	parts := strings.Split(sb.sType, ".")
	form := ""
	if len(parts) > 1 {
		form = parts[1]
		if len(parts) > 2 {
			form = parts[2]
		}
	}
	head := clauseHead(sb.tokens, form)
	if head != nil && form != "" {
		sb.verbForm = head.grammaticalForm(form)
		// The configured executive root also serves as a passive.
		if sb.verbForm == nil && form == "passive" && head.binding == nil && head.hasRole("verb", roleExecute.String()) {
			sb.verbForm = head.grammaticalForm("root")
		}
		if len(parts) > 2 && sb.verbForm == nil {
			return lerrors.Syntax.Errorf("%q has no declared %s form", head.rawBytes, form)
		}
	}
	if len(parts) < 3 {
		if head == nil {
			return lerrors.Syntax.Errorf("clause typing error: first tokens of a clause must be an adverb or verb")
		}
		sb.verb = head
		lexicalType := head.tType
		if sb.verbForm != nil {
			lexicalType = sb.verbForm.lexicalType
		}
		subType := strings.TrimPrefix(lexicalType, "verbs.")
		category, form, _ := strings.Cut(subType, ".")
		if len(parts) == 2 {
			if parts[1] == "imperative" && strings.ToLower(form) == "root" {
				subType = category + ".imperative"
			} else if parts[1] != strings.ToLower(category) && parts[1] != strings.ToLower(form) {
				return lerrors.Syntax.Errorf("clause typing error: expected %s to be of type %s", subType, parts[1])
			}
		}
		sb.sType = parts[0] + "." + subType
	}
	if typing.decompose(familyClause, grammarCaseInferred) {
		return nil
	}
	return lerrors.Syntax.Errorf("clause typing error: verb type incorrect")
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *clauseGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens(sb.adverbs, sb.prepositions, []*token{sb.verb}, sb.conjunctions)
	if sb.subject != nil {
		selected.add(sb.subject.tokens...)
	}
	if sb.predicate != nil {
		selected.add(sb.predicate.tokens...)
	}
	if sb.phrase != nil {
		selected.add(sb.phrase.tokens...)
	}
	for _, c := range sb.clauses {
		selected.add(c.tokens...)
	}
	for _, object := range sb.orderedObjects() {
		selected.add(object.tokens...)
	}
	for _, value := range sb.values {
		selected.add(value.tokens...)
	}
	for _, phrase := range sb.phrases {
		selected.add(phrase.tokens...)
	}
	return selected.remaining(sb.tokens)
}

func (sb *clauseGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyValue:
		// A constructed argument owns its prepositions. Leave the caller's
		// result labels for PHRASE.RESULTS.
		input := sb.getUnassociatedTokens()
		for i, tok := range input {
			if tok.hasRole("preposition", "definement.declarative") && i+1 < len(input) && input[i+1].isDeclare() {
				input = input[:i]
				break
			}
		}
		if !slices.ContainsFunc(input, func(tok *token) bool { return tok.hasRole("adjective", "initialization") }) {
			return buildGrammarChildren(&sb.values, &sb.conjunctions, buildGrammarValues, term, input, sb.gram)
		}
		term.Name = familyObject.String()
		objects, conjunctions, err := buildBoundedGrammarObjects(term, input, sb.gram, grammarArity{})
		sb.objects, sb.conjunctions = objects, append(sb.conjunctions, conjunctions...)
		return err
	case term.Kind == termGrammar && term.Family == familyPredicate:
		return buildGrammarChild(&sb.predicate, initPredicateGram, term.Name, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familySubject:
		return buildGrammarChild(&sb.subject, initSubjectGram, term.Name, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familyObject:
		// Unary native roots accept coordinated targets. The configured OBJECT
		// still names the operand grammar; each coordinated member is parsed as
		// that same object and kept in source order for instruction lowering.
		if sb.verb != nil {
			role, _ := sb.verb.nativeRole()
			kind, _ := role.InstructionKind()
			switch kind {
			case instructionBuild, instructionRun, instructionAwait, instructionStop, instructionShow:
				term.Multiple = true
			}
		}
		limit := grammarArity{}
		if strings.Contains(sb.gType, ".applicative") {
			var err error
			limit, err = definitionGrammarSignature(sb.verb, false, false)
			if err != nil {
				return err
			}
		}
		objects, conjunctions, err := buildBoundedGrammarObjects(term, sb.getUnassociatedTokens(), sb.gram, limit)
		if err != nil {
			return err
		}
		sb.objects = append(sb.objects, objects...)
		if len(objects) > 0 && sb.obj == nil {
			sb.obj = objects[0]
		}
		sb.conjunctions = append(sb.conjunctions, conjunctions...)

	case term.Kind == termGrammar && term.Family == familyPhrase:
		phrase, err := buildGrammarNode(initPhraseGram(term.Name, sb.getUnassociatedTokens(), sb.gram))
		if err != nil {
			return err
		}
		if sb.phrase == nil {
			sb.phrase = phrase
		}
		sb.phrases = append(sb.phrases, phrase)
	case term.Kind == termGrammar && term.Family == familyClause:
		return buildGrammarChildren(&sb.clauses, &sb.conjunctions, buildGrammarClauses, term, sb.getUnassociatedTokens(), sb.gram)

	case term.Kind == termCase:
		if sb.cType == "UNKNOWN" {
			return sb.caseBuild()
		}
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled CLAUSE Type: "+term.className())
	}
	return nil
}

// lexSwitch inits associates tokens to clauseGram fields based on the decoded term and token order
func (sb *clauseGram) lexSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termLexical && term.POS == posAdverb:
		// A discovered verb may already be associated by loadTyping. Only
		// tokens preceding it are clause adverbs; post-verb possessives
		// belong to the operand ("Showing it's Output").
		available := sb.getUnassociatedTokens()
		if sb.verb != nil {
			prefix := sb.tokens
			if i := slices.Index(prefix, sb.verb); i >= 0 {
				prefix = prefix[:i]
			}
			end := 0
			for end < len(available) && slices.Contains(prefix, available[end]) {
				end++
			}
			available = available[:end]
		}
		return term.associateLexicalTokens(available, &sb.adverbs, lexicalMatchClass)
	case term.Kind == termLexical && term.POS == posPreposition:
		return term.associateLexicalTokens(sb.getUnassociatedTokens(), &sb.prepositions, lexicalMatchClass)
	case term.Kind == termLexical && term.POS == posVerb:
		if sb.verb != nil {
			return nil
		}
		available := sb.getUnassociatedTokens()
		if sb.verbForm != nil && len(available) > 0 && term.matchesLexical(sb.verbForm.projected(available[0]), lexicalMatchClass) {
			// Validate the speculative role, but retain the source occurrence.
			sb.verb = available[0]
			return nil
		}
		return term.associateLexicalToken(available, &sb.verb, lexicalMatchClass)
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Type: "+term.className())
	}
}

func (sb *clauseGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (clauseGram).clone, (*clauseGram).gramSwitch, (*clauseGram).lexSwitch, nil)
}

func (sb *clauseGram) caseBuild() error {
	cases := sb.rule.Cases
	if strings.HasPrefix(sb.gType, "clause.generic.") && sb.gType != "clause.generic.passive" {
		callable := false
		if verb := sb.verb; verb != nil && verb.binding != nil {
			rec, rest := verb.binding.Record, sb.getUnassociatedTokens()
			owner := verb.scope.enclosingFunction(nil)
			callable = rec.isFunction() || owner != nil && !owner.Native && owner.bindsReturn(verb) ||
				len(rest) == 0 && rec.bindingWord() != nil && len(rec.bindingWord().Inputs) == 0
			if rec.function != nil && rec.function.Native && rec.function.Constructor != nil {
				callable = len(rec.function.Constructor.Inputs) == 0 || slices.ContainsFunc(rest, func(tok *token) bool { return tok.hasRole("preposition", "definement.declarative") })
			}
		}
		if callable {
			cases = map[string]string{"callable": cases["callable"]}
		} else {
			cases = withoutGrammarCase(cases, "callable")
		}
	}
	return selectGrammarCase(sb, cases, (clauseGram).clone, (*clauseGram).buildProcess, (*clauseGram).getUnassociatedTokens, func(s *clauseGram, name string) { s.cType = name }, sb.tokens)
}

func (sb *clauseGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

func initClauseGram(sType string, tokens []*token, gram *grammar) (*clauseGram, error) {
	r := &clauseGram{tokens: tokens, gram: gram}
	if len(tokens) == 0 {
		return r, lerrors.Syntax.Errorf("error: clause initialized with empty slice of tokens")
	}
	err := r.loadTyping(sType)
	if err == nil {
		r.rule, err = gram.getGrammeme(r.gType)
	}
	if err != nil {
		r.tokens = nil
	}
	return r, err
}

// predicateGram holds data for the verb and objects acting on the subject
type predicateGram struct {
	sType        string // raw type in lower case strings
	gType        string // grammeme type
	cType        string // case type
	rule         *grammeme
	tokens       []*token
	verb         *token        // i.e. in predicate.passive, "is"
	adverb       *token        // i.e. in predicate.conditional.iteration, "then"
	obj          *objectGram   // i.e. in passive.assign
	clauses      []*clauseGram // subsequent clauses
	conditionals []*conditionalGram
	conjunction  *token
	gram         *grammar
	conjunctions []*token
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sb *predicateGram) getUnassociatedTokens() []*token {
	selected := selectLexicalTokens([]*token{sb.conjunction, sb.verb, sb.adverb}, sb.conjunctions)
	if sb.obj != nil {
		selected.add(sb.obj.tokens...)
	}
	for _, c := range sb.clauses {
		selected.add(c.tokens...)
	}
	for _, c := range sb.conditionals {
		selected.add(c.tokens...)
	}
	return selected.remaining(sb.tokens)
}

func (sb *predicateGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyObject:
		return buildGrammarChild(&sb.obj, initObjectGram, term.Name, sb.getUnassociatedTokens(), sb.gram)
	case term.Kind == termGrammar && term.Family == familyClause:
		return buildGrammarChildren(&sb.clauses, &sb.conjunctions, buildGrammarClauses, term, sb.getUnassociatedTokens(), sb.gram)

	case term.Kind == termGrammar && term.Family == familyConditional:
		return buildGrammarChildren(&sb.conditionals, &sb.conjunctions, buildGrammarConditionals, term, sb.getUnassociatedTokens(), sb.gram)
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Type: "+term.className())
	}
}

// lexSwitch inits associates tokens to clauseGram fields based on the decoded term and token order
func (sb *predicateGram) lexSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termLexical && term.POS == posConjunction:
		return term.associateLexicalToken(sb.getUnassociatedTokens(), &sb.conjunction, lexicalMatchClass)
	case term.Kind == termLexical && term.POS == posAdverb:
		return term.associateLexicalToken(sb.getUnassociatedTokens(), &sb.adverb, lexicalMatchClass)
	case term.Kind == termLexical && term.POS == posVerb:
		return term.associateLexicalToken(sb.getUnassociatedTokens(), &sb.verb, lexicalMatchClass)
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled PREDICATE LEX Type: "+term.className())
	}
}

func (sb *predicateGram) buildProcess(casedStr string) error {
	return applyGrammarRule(sb, casedStr, (predicateGram).clone, (*predicateGram).gramSwitch, (*predicateGram).lexSwitch, nil)
}

func (sb *predicateGram) build() error {
	return buildGrammarPrefix(sb.rule, sb.cType, &sb.tokens, sb.buildProcess, sb.getUnassociatedTokens)
}

// loadTyping parses sType into gType (grammar type) and cType (case type)
func (sb *predicateGram) loadTyping(sType string) error {
	return (grammarTyping{&sb.sType, &sb.gType, &sb.cType}).load(sType, familyPredicate, grammarCaseNone)
}

func initPredicateGram(sType string, tokens []*token, gram *grammar) (*predicateGram, error) {
	var r predicateGram
	if err := r.loadTyping(sType); err != nil {
		return &r, err
	}
	r.gram = gram
	g, err := r.gram.getGrammeme(r.gType)
	if err != nil {
		return &r, err
	}
	r.rule = g
	if r.cType != "NONE" {
		_, cErr := r.rule.getCase(r.cType)
		if cErr != nil {
			return &r, cErr
		}
	}
	r.tokens = tokens
	return &r, nil
}

// statementGram holds data for the noun being acted in a statement
type statementGram struct {
	sType        string
	gType        string
	rule         *grammeme
	tokens       []*token
	subject      *subjectGram
	predicate    *predicateGram // because statement case is always a predicateGram
	clauses      []*clauseGram
	conjunctions []*token
	gram         *grammar
}

// After the copula a Function root or actor first denotes a value.
// Only the same selected word's declared passive can supply a retry.
func (sg *statementGram) statementCases() (string, string) {
	_, role, _ := strings.Cut(sg.sType, ".")
	category, _, _ := strings.Cut(role, ".")
	if category != "passive" {
		return category, category
	}
	for i, tok := range sg.tokens {
		if !tok.hasRole("verb", "action.passive") {
			continue
		}
		head := clauseHead(sg.tokens[i+1:], "")
		if head == nil {
			return "assign", "assign"
		}
		if b := head.binding; b != nil && b.Record.isFunction() && (b.Form == "root" || b.Form == "objective") {
			if head.grammaticalForm("passive") != nil {
				return "assign", "generic"
			}
			return "assign", "assign"
		}
		category, _, _ = strings.Cut(head.getCase(), ".")
		break
	}
	return category, category
}

// getUnassociatedTokens recursively returns a slice of ordered token currently unassigned to sub-grammar
func (sg *statementGram) getUnassociatedTokens() []*token {
	selected := selectTokens()
	if sg.subject != nil {
		selected.add(sg.subject.tokens...)
	}
	if sg.predicate != nil {
		selected.add(sg.predicate.tokens...)
	}
	for _, clause := range sg.clauses {
		selected.add(clause.tokens...)
	}
	selected.add(sg.conjunctions...)
	return selected.remaining(sg.tokens)
}

func (sg *statementGram) gramSwitch(term grammarTerm) error {
	switch {
	case term.Kind == termGrammar && term.Family == familyClause:
		return buildGrammarChildren(&sg.clauses, &sg.conjunctions, buildGrammarClauses, term, sg.getUnassociatedTokens(), sg.gram)
	case term.Kind == termGrammar && term.Family == familyPredicate:
		return buildGrammarChild(&sg.predicate, initPredicateGram, term.Name, sg.getUnassociatedTokens(), sg.gram)
	case term.Kind == termGrammar && term.Family == familySubject:
		available := sg.getUnassociatedTokens()
		if sg.gType == "statement.subjective.active" {
			index, _ := firstVerb(available)
			available = available[:index] // The selected action belongs to the predicate, even when its root is also a Function value.
		}
		return buildGrammarChild(&sg.subject, initSubjectGram, term.Name, available, sg.gram)
	default:
		return lerrors.InvalidConfiguration.Errorf("%s", "Unhandled Type: "+term.className())
	}
}

// build identifies and inits & builds pointers to subjectGram and predicateGram for subject and predicate
func (sg *statementGram) build() error {
	primary, fallback := sg.statementCases()
	var active *tokenForm
	if index, tok := firstVerb(sg.tokens); sg.gType == "statement.objective.imperative" && index > 0 && tok != nil && tok.binding != nil {
		active = tok.grammaticalForm("active")
	}
	if active == nil && fallback == primary {
		return sg.buildCase(primary)
	}
	// A complete imperative or Function-value assignment wins. Only failure
	// retries the selected identity's declared form, without committing it.
	candidate := sg.clone()
	signatureError := sg.gram.signatureError
	if err := candidate.buildCase(primary); err == nil {
		*sg = candidate
		return nil
	}
	sg.gram.signatureError = signatureError
	candidate = sg.clone()
	if active != nil {
		parsed, err := initStatementGram(active.lexicalType, sg.tokens, sg.gram)
		if err != nil {
			return err
		}
		candidate = *parsed
	}
	if err := candidate.buildCase(fallback); err != nil {
		return err
	}
	*sg = candidate
	return nil
}

func (sg *statementGram) buildCase(primary string) error {
	casedStr, err := sg.rule.getCasedStructure(primary)
	if err != nil {
		return err
	}
	if err = applyGrammarRule(sg, casedStr, (statementGram).clone, (*statementGram).gramSwitch, nil, nil); err != nil {
		return err
	}
	if remaining := sg.getUnassociatedTokens(); len(remaining) != 0 {
		return lerrors.Syntax.Errorf("statement has %d unassociated tokens, beginning with %q", len(remaining), remaining[0].rawBytes)
	}
	_, err = sg.declarationVisibilities()
	return err
}

func initStatementGram(lsType string, tokens []*token, gram *grammar) (*statementGram, error) {
	var rGram statementGram
	rGram.sType = lsType
	rGram.gram = gram
	rGram.tokens = tokens
	gType, err := statementTypeMap(rGram.sType)
	if err != nil {
		return &rGram, err
	}
	rGram.gType = gType
	g, err := rGram.gram.getGrammeme(rGram.gType)
	if err != nil {
		return &rGram, err
	}
	rGram.rule = g
	return &rGram, nil
}
