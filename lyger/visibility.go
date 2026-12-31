package Lyger

import (
	"fmt"

	"github.com/l-programming-language/l/lerrors"
)

type declarationVisibility uint8

const (
	visibilityDefault declarationVisibility = iota
	visibilityPublic
	declarationVisibilityCount
)

const publicVisibilityRole = "visibility.public"

var declarationVisibilityNames = [declarationVisibilityCount]string{
	visibilityDefault: "default",
	visibilityPublic:  "public",
}

func (v declarationVisibility) String() string {
	if v >= declarationVisibilityCount {
		return fmt.Sprintf("declarationVisibility(%d)", v)
	}
	return declarationVisibilityNames[v]
}

func (l *lexeme) declarationVisibility() (declarationVisibility, bool) {
	if l == nil || (l.POS != posAdjective.String() && l.POS != posAdverb.String()) || l.Type != publicVisibilityRole {
		return visibilityDefault, false
	}
	return visibilityPublic, true
}

func (t *token) declarationVisibility() (declarationVisibility, bool) {
	if t == nil || t.mem == nil || t.mem.Type != storageLexeme {
		return visibilityDefault, false
	}
	return t.mem.Lexeme.declarationVisibility()
}

func valueModifiers(tokens []*token) []*token {
	var values []*token
	for _, tok := range tokens {
		if _, visibility := tok.declarationVisibility(); !visibility {
			values = append(values, tok)
		}
	}
	return values
}

// Keep public declarations on the grammar candidate. A failed alternative
// never changes the statement's visibility or publishes a token.
func (sg *statementGram) checkVisibility() error {
	sg.visibility = nil
	return sg.walkRegistration(func(_ registrationSite, own []*token, _ bool) error {
		var target, modifier *token
		count := 0
		for _, tok := range own {
			if tok.isDeclare() {
				target, count = tok, count+1
			}
			if _, ok := tok.declarationVisibility(); ok && modifier == nil {
				modifier = tok
			}
		}
		if modifier == nil {
			return nil
		}
		if count != 1 {
			return lerrors.Syntax.Errorf("visibility modifier %q requires exactly one declaration in its clause", modifier.rawBytes)
		}
		if sg.visibility == nil {
			sg.visibility = make(map[*token]declarationVisibility)
		}
		sg.visibility[target] = visibilityPublic
		return nil
	})
}
