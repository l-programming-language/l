package Lyger

import (
	"strings"

	"github.com/l-programming-language/l/lerrors"
)

// tokenBinding keeps lexical identity separate from the category used to store
// the value. In particular a noun's active form may serve as a verb, while the
// underlying definition remains a noun.
type tokenBinding struct {
	Record     *record
	Root       string
	POS        string
	Form       string
	Possessive bool
	qualified  bool // An explicit owner pins the selected operation across expansion.
}

// cloneUse isolates mutable invocation arguments from the stored definition.
func (l *lexeme) cloneUse() *lexeme {
	if l == nil {
		return nil
	}
	out := *l
	out.Forms = append([]lexemeForm(nil), l.Forms...)
	out.Inputs, out.Outputs = append([]string(nil), l.Inputs...), append([]string(nil), l.Outputs...)
	if l.Arguments != nil {
		out.Arguments = append([]string{}, l.Arguments...)
	}
	out.Adjectives, out.Adverbs = append([]*token(nil), l.Adjectives...), append([]*token(nil), l.Adverbs...)
	out.Actions = make([]*lexeme, len(l.Actions))
	for i, action := range l.Actions {
		out.Actions[i] = action.cloneUse()
	}
	return &out
}

// bindFrom copies storage wrappers. Applicative/iterative payload pointers keep
// their identity so that a member reference addresses the original instance.
func (e *entry) bindFrom(source *entry) {
	*e = *source
	if source.Primitive != nil {
		p := *source.Primitive
		p.Bytes = append([]byte(nil), p.Bytes...)
		e.Primitive = &p
	}
	e.Lexeme = source.Lexeme.cloneUse()
	if source.Applicative != nil {
		a := *source.Applicative
		e.Applicative = &a
	}
	if source.Iterative != nil {
		i := *source.Iterative
		e.Iterative = &i
	}
}

type bindingQuery struct {
	word       string
	possessive bool
}

func newBindingQuery(contents []byte) bindingQuery {
	word, possessive := possessiveOwner(string(contents))
	return bindingQuery{word: strings.ToLower(word), possessive: possessive}
}

// A Function's invocation word and value share one record. Lexical morphology
// does not change the value's Function storage or its complete signature.
func (r *record) bindingWord() *lexeme {
	if r == nil || r.Value == nil {
		return nil
	}
	if r.Value.Type == storageLexeme {
		return r.Value.Lexeme
	}
	return r.word
}

func (r *record) isFunction() bool {
	return r != nil && r.Value != nil && r.Value.Type == storageApplicative && r.Value.Applicative != nil && r.Value.Applicative.Function != nil
}

func (r *record) binding(query bindingQuery) (*tokenBinding, bool) {
	if r == nil || r.Value == nil {
		return nil, false
	}
	word := query.word
	lexical := r.bindingWord()
	if lexical != nil {
		// A member is visible through its qualified name until an import creates
		// an unqualified alias. Suffix matching must not leak dictionary members.
		prefix := ""
		if dot := strings.LastIndex(r.ID, "."); dot >= 0 {
			prefix = strings.ToLower(r.ID[:dot+1])
		}
		if !strings.HasPrefix(word, prefix) {
			return nil, false
		}
		matched, form := lexical.match([]byte(strings.TrimPrefix(word, prefix)))
		if !matched {
			return nil, false
		}
		return &tokenBinding{Record: r, Root: lexical.Root, POS: lexical.POS, Form: form, Possessive: query.possessive}, true
	}
	root := strings.ToLower(r.ID)
	if word != root {
		return nil, false
	}
	return &tokenBinding{Record: r, Root: root, Form: "root", Possessive: query.possessive}, true
}

func (b *tokenBinding) lexicalType() string {
	if b.POS != "" {
		pos, form := b.POS, b.Form
		if pos == "noun" && form == "active" {
			pos, form = "verb", "applicative"
		}
		if pos == "noun" && form == "descriptive" {
			pos, form = "adjective", "root"
		}
		if pos == "verb" && form == "objective" {
			pos, form = "noun", "root"
		}
		t := pos + "s.generic." + form
		if b.Possessive {
			t += ".possessive"
		}
		return t
	}
	if b.Possessive {
		return "nouns.generic.root.possessive"
	}
	r := b.Record
	if r.Value.Type == storagePrimitive && r.Value.Primitive != nil {
		return "primitive." + strings.ToLower(r.Value.Primitive.Type.String())
	}
	return "nouns.generic.root"
}

func resolveTokenBinding(contents []byte, memory map[string]*record, expected ...partOfSpeech) (*tokenBinding, error) {
	query := newBindingQuery(contents)
	var first, second *tokenBinding
	var firstKey, secondKey string
	for key, rec := range memory {
		binding, ok := rec.binding(query)
		if !ok {
			continue
		}
		if len(expected) > 0 && expected[0] != posInvalid && !strings.HasPrefix(binding.lexicalType(), expected[0].String()+"s.") {
			continue
		}
		// Preserve the sorted scan's first two distinct matching records
		// without sorting or allocating storage for every unrelated name.
		if first == nil || key < firstKey {
			if first != nil && binding.Record != first.Record {
				second, secondKey = first, firstKey
			}
			first, firstKey = binding, key
		} else if binding.Record != first.Record && (second == nil || key < secondKey) {
			second, secondKey = binding, key
		}
	}
	if second != nil {
		return nil, lerrors.AmbiguousReference.Errorf("ambiguous reference %q: %s and %s", contents, first.Record.ID, second.Record.ID)
	}
	if first == nil && len(expected) > 0 && expected[0] != posInvalid {
		return resolveTokenBinding(contents, memory)
	}
	return first, nil
}

// Only a configured constructor modifier prefix supplies adjective context.
// This does not prefer exact roots over inflections in other grammar positions.
func constructorModifierPOS(tokens []*token, index int) partOfSpeech {
	if index+1 >= len(tokens) {
		return posInvalid
	}
	followingNominal := false
	for _, next := range tokens[index+1:] {
		if next.getPOS(true) == "adjective" || next.isPossessive() {
			continue
		}
		followingNominal = next.getPOS(true) == "noun" || next.getPOS(true) == "type" || next.getPOS(true) == "unknown"
		break
	}
	if !followingNominal {
		return posInvalid
	}
	for prior := index - 1; prior >= 0; prior-- {
		current := tokens[prior]
		if current.hasRole("adjective", "initialization") || current.hasRole("adjective", "abstraction") {
			return posAdjective
		}
		if current.getPOS(true) != "adjective" && !current.isPossessive() {
			break
		}
	}
	return posInvalid
}

func bindingContextPOS(tokens []*token, index int) partOfSpeech {
	for previous := index - 1; previous >= 0; previous-- {
		if tokens[previous].hasRole("verb", "action.passive") {
			return posVerb
		}
		if tokens[previous].getPOS(true) != "adverb" && !tokens[previous].isPossessive() {
			break
		}
	}
	return constructorModifierPOS(tokens, index)
}

// bindStatementMembers resolves the right side of possessive member access in
// the owner's namespace. The tokens retain their separate grammatical roles.
func (r semanticResolver) bindStatementMembers(statement *lStatement) (bool, error) {
	ready := true
	var subject, action *token
	for i, member := range statement.tokens {
		var owner *token
		possessed := false
		if i > 0 {
			owner = statement.tokens[i-1]
			_, possessed = possessiveOwner(string(owner.rawBytes))
			if subject == nil && !possessed && owner.getPOS(true) != "article" && owner.getPOS(true) != "adjective" {
				subject, action = owner, member
				if ready && r.scopes != nil && !r.bindAppScope(statement, subject, statement.tokens[i:]) {
					return false, nil
				}
			}
		}
		contextual := r
		contextual.expectedPOS = bindingContextPOS(statement.tokens, i)
		if r.scopes != nil {
			if binding, ok := r.scopes.Pronouns[member]; ok && binding.Kind == scopeParagraph {
				if rec := r.semantics.Subjects[binding.TargetToken]; rec != nil {
					if scope := rec.storageScope; ready && scope != nil && scope.kind == lexicalApp && scope != member.scope {
						return false, lerrors.UnresolvedReference.Errorf("App-local binding %s is not visible here", rec.ID)
					}
					member.binding = &tokenBinding{Record: rec, Root: rec.ID, Form: "root"}
				} else {
					ready = false
				}
			}
		}
		if !possessed {
			// Any inherited environment must reconsider local reservations, including
			// program/dictionary roots; this does not classify an activation frame.
			if !member.isDeclare() && !member.isPronoun() && (member.getPOS(false) == "unknown" || (member.scope != nil && member.scope.parent != nil)) {
				state, err := contextual.bindToken(member)
				if err != nil {
					return false, err
				}
				if state != lookupFound && !contextual.bindEarlierStatementDeclaration(statement, i, member) && state == lookupPending {
					ready = false
				}
			}
			continue
		}
		if r.scopes != nil && r.scopes.Pronouns[owner].Kind == scopeActionArgument {
			// The call's argument supplies this owner during instruction lowering.
			continue
		}
		resolvedOwner, ownerReady, err := r.owner(owner)
		if err != nil {
			return false, err
		}
		if !ownerReady {
			ready = false
			continue
		}
		if resolvedOwner.Record == nil && owner.getPOS(false) == "unknown" {
			name, _ := possessiveOwner(string(owner.rawBytes))
			kind, category := checkType([]byte(name))
			owner.mem = initEntry(kind, category)
			owner.tType = "nouns.generic.root.possessive"
		}
		if member.isDeclare() {
			continue
		}
		resolved, memberReady, err := contextual.member(resolvedOwner, member, statement)
		if err != nil {
			return false, err
		}
		if !memberReady {
			member.binding, member.bindingError, member.defined = nil, nil, false
			member.tType = "primitive.unknown"
			member.mem = &entry{Type: storagePrimitive, Primitive: newPrimitive(valueUnknown)}
			ready = false
			continue
		}
		member.mem = resolved.Value
		member.binding, member.tType, member.defined = resolved.Binding, resolved.Type, resolved.Binding != nil
		if member.binding != nil {
			member.binding.qualified = true
		}
		member.bindingError = nil
	}
	// A grammatical subject selects its action namespace just as a possessive
	// selects a member. Keep the subject; it is not an invented argument.
	if subject != nil && !subject.isDeclare() && subject.binding != nil && subject.getPOS(true) != "verb" && action.getPOS(true) != "preposition" {
		if err := validateAuthoredName(action.rawBytes); err != nil {
			return false, err
		}
		member, _, err := r.lookupMember(subject.binding.Record, action.rawBytes)
		if err != nil {
			return false, err
		}
		if member != nil {
			action.binding, action.tType, action.defined = member, member.lexicalType(), true
			action.mem = &entry{}
			action.mem.bindFrom(member.Record.Value)
		}
	}
	return ready, nil
}

// Resolve the subject before binding any clauses. App aliases share their
// underlying App, while the surrounding lexical scope still owns the subject.
func (r semanticResolver) bindAppScope(stmt *lStatement, subject *token, body []*token) bool {
	var owner *record
	if subject.binding != nil {
		owner = subject.binding.Record
	} else if ordered := r.scopes.byStatement[stmt]; ordered != nil && subject.tType == "type.applicative.app" {
		incoming := ordered.IncomingSubjectToken
		owner = r.semantics.Subjects[incoming]
		if incoming != nil && owner == nil {
			return false
		}
	}
	if owner == nil || owner.Value == nil || owner.Value.Applicative == nil || owner.Value.Applicative.App == nil {
		return true
	}
	local := subject.scope.appBody(owner.Value.Applicative.App)
	for _, tok := range body {
		tok.scope = local
		if d := r.scopes.declarations[tok]; d != nil && d.Scope != local {
			moveReservation(d, local)
		}
	}
	return true
}

// Expose only the earlier label's grammar. Registration must supply the
// actual result record and signature before a later clause can use it.
func (r semanticResolver) bindEarlierStatementDeclaration(statement *lStatement, index int, tok *token) bool {
	if r.scopes == nil || tok.numericLiteral {
		return false
	}
	query := newBindingQuery(tok.rawBytes)
	for _, candidate := range statement.tokens[:index] {
		declaration := r.scopes.declarations[candidate]
		if declaration == nil || declaration.Record != nil || declaration.Owner != nil || declaration.Scope != tok.scope {
			continue
		}
		word := newLexeme("verb")
		if declaration.callable && word.declareFamily(string(candidate.rawBytes)) == nil {
			rec := &record{ID: word.Root, Value: initEntry(valueFunction.String(), storageApplicative), word: word}
			binding, ok := rec.binding(query)
			if !ok {
				continue
			}
			tok.mem, tok.binding, tok.tType = rec.Value, binding, binding.lexicalType()
		} else if declaration.SubjectID == query.word && (declaration.callable || !strings.Contains(string(candidate.rawBytes), "|")) {
			word.POS, word.Root = "noun", query.word
			tok.mem, tok.tType = &entry{Type: storageLexeme, Lexeme: word}, "nouns.generic.root"
		} else {
			continue
		}
		tok.pendingDeclaration = candidate
		tok.defined = true
		return true
	}
	return false
}
