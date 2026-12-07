package style

import (
	"github.com/gorilla/css/scanner"
	"github.com/npillmayer/w3c-dom/internal/csssyntax"
)

var listStyleLonghands = []string{"list-style-type", "list-style-position", "list-style-image"}

// expandListStyle validates before duplicate reduction and expands atomically.
// Images other than none and functional counter styles are outside this profile.
func expandListStyle(value Property) ([]KeyValue, error) {
	wide := DeclarationKeyword(string(value))
	var marker, position Property
	if wide == "" {
		parts, err := listStyleTokens("list-style", string(value))
		if err != nil {
			return nil, err
		}
		nones := 0
		for _, part := range parts {
			name, _ := listStyleIdent(part)
			switch word := csssyntax.Lower(name); {
			case word == "none":
				nones++
			case (word == "inside" || word == "outside") && position == "":
				position = Property(word)
			default:
				// An already fulfilled position production leaves a second
				// inside/outside available as a custom counter-style name.
				if marker != "" || DeclarationKeyword(part) != "" {
					return nil, invalidValue("list-style", string(value))
				}
				marker, err = normalizeListStyleLonghand("list-style-type", Property(part))
				if err != nil {
					return nil, invalidValue("list-style", string(value))
				}
			}
		}
		// One none fills every otherwise unset type/image slot. Two nones
		// explicitly fill both slots, so cannot accompany a separate type.
		if nones > 2 || nones == 2 && marker != "" {
			return nil, invalidValue("list-style", string(value))
		}
		if nones > 0 && marker == "" {
			marker = "none"
		}
	}
	result := make([]KeyValue, 0, len(listStyleLonghands))
	for _, key := range listStyleLonghands {
		v := InitialProperty(key)
		switch {
		case wide != "":
			v = Property(wide)
		case key == "list-style-type" && marker != "":
			v = marker
		case key == "list-style-position" && position != "":
			v = position
		}
		result = append(result, KeyValue{Key: key, Value: v})
	}
	return result, nil
}

func normalizeListStyleLonghand(key string, value Property) (Property, error) {
	if wide := DeclarationKeyword(string(value)); wide != "" {
		return Property(wide), nil
	}
	parts, err := listStyleTokens(key, string(value))
	if err != nil || len(parts) != 1 {
		return NullStyle, invalidValue(key, string(value))
	}
	raw := parts[0]
	name, err := listStyleIdent(raw)
	word := csssyntax.Lower(name)
	switch key {
	case "list-style-position":
		if word == "inside" || word == "outside" {
			return Property(word), nil
		}
	case "list-style-image":
		if word == "none" {
			return "none", nil
		}
	case "list-style-type":
		if err == nil {
			if word == "default" {
				return NullStyle, invalidValue(key, string(value))
			}
			if word == "none" || predefinedCounterStyle(word) {
				return Property(word), nil
			}
			// Preserve custom-name case and escapes: decoding an escaped
			// leading digit here would turn a valid name into a number.
			return Property(raw), nil
		}
		if csssyntax.NewScanner(raw).Next().Type == scanner.TokenString {
			return Property(raw), nil
		}
	}
	return NullStyle, invalidValue(key, string(value))
}

// listStyleTokens accepts identifiers and strings only, preserving their token
// boundaries and raw spelling (including escaped and non-ASCII whitespace).
func listStyleTokens(key, input string) ([]string, error) {
	var tokens []string
	l := csssyntax.NewScanner(input)
	for {
		t := l.Next()
		switch t.Type {
		case scanner.TokenS, scanner.TokenComment:
			continue
		case scanner.TokenEOF:
			if len(tokens) == 0 {
				return nil, invalidValue(key, input)
			}
			return tokens, nil
		case scanner.TokenIdent, scanner.TokenString:
			tokens = append(tokens, t.Value)
		default:
			return nil, invalidValue(key, input)
		}
	}
}

func listStyleIdent(raw string) (string, error) {
	l := csssyntax.NewScanner(raw)
	t := l.Next()
	if t.Type == scanner.TokenIdent && l.Next().Type == scanner.TokenEOF {
		return csssyntax.DecodeIdent(t.Value), nil
	}
	return "", invalidValue("list-style identifier", raw)
}

// CSS Counter Styles Level 3 names are ASCII case-insensitive; custom names are
// case-sensitive. This recognizes names, not their marker-generation algorithms.
func predefinedCounterStyle(word string) bool {
	switch word {
	case "decimal", "decimal-leading-zero", "arabic-indic", "armenian", "upper-armenian", "lower-armenian",
		"bengali", "cambodian", "khmer", "cjk-decimal", "devanagari", "georgian", "gujarati", "gurmukhi",
		"hebrew", "kannada", "lao", "malayalam", "mongolian", "myanmar", "oriya", "persian",
		"lower-roman", "upper-roman", "tamil", "telugu", "thai", "tibetan",
		"lower-alpha", "lower-latin", "upper-alpha", "upper-latin", "lower-greek",
		"hiragana", "hiragana-iroha", "katakana", "katakana-iroha",
		"disc", "circle", "square", "disclosure-open", "disclosure-closed",
		"cjk-earthly-branch", "cjk-heavenly-stem", "japanese-informal", "japanese-formal",
		"korean-hangul-formal", "korean-hanja-informal", "korean-hanja-formal",
		"simp-chinese-informal", "simp-chinese-formal", "trad-chinese-informal", "trad-chinese-formal",
		"cjk-ideographic", "ethiopic-numeric", "nko-ordinal":
		return true
	}
	return false
}
