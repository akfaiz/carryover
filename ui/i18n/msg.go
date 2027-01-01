package i18n

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/akfaiz/carryover/internal/app/msg"
)

// The texts of the core (internal/app/msg) are translated from the same
// catalogs: a message's English template is its key, so every template of
// msg.Defs is listed in translations/en.json (TestTranslationCatalog).

// Msg translates a text of the core. A code this catalog lacks, and text
// without a code (an error of rclone or the system), stay in English.
func Msg(m msg.Message) string { return m.Translate(coreText) }

// Text is the text of a view field and its message: m translated, or english
// when there is no message.
func Text(english string, m *msg.Message) string {
	if m == nil {
		return english
	}
	return Msg(*m)
}

// Err is the translated text of an error, "" for nil, for use inside another
// text. An error shown on its own takes ErrSentence.
func Err(err error) string { return Msg(msg.Of(err)) }

// Sentence is Text for a message that stands on its own, as in a toast or a
// callout. The core starts its errors in lower case so they also read well
// after a colon, so the first letter is capitalized here. A message that starts
// with one of its values (a name, a program) keeps it as it is, and so does
// text without a code (an error of rclone or the system).
func Sentence(english string, m *msg.Message) string {
	if m == nil {
		return english
	}
	return sentence(*m)
}

// ErrSentence is Sentence for an error, "" for nil.
func ErrSentence(err error) string { return sentence(msg.Of(err)) }

func sentence(m msg.Message) string {
	text := Msg(m)
	if m.Code == "" || text == "" {
		return text
	}
	for _, v := range m.Args {
		if s, ok := v.(string); ok && s != "" && strings.HasPrefix(text, s) {
			return text
		}
	}
	first, size := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(first)) + text[size:]
}

// Translated is err with its text translated, for a widget that shows an
// error's text itself. It is nil for nil.
func Translated(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(ErrSentence(err))
}

func coreText(code msg.Code, args map[string]any) (string, bool) {
	def, ok := msg.Lookup(code)
	if !ok {
		return "", false
	}
	var data []any
	if args != nil {
		data = []any{args}
	}
	var count any
	if def.One != "" {
		if n, ok := msg.Count(args[msg.CountArg]); ok {
			count = n
		}
	}
	return localize(def.Other, count, data), true
}
