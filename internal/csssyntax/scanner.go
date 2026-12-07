package csssyntax

import (
	"strings"
	"unicode/utf8"

	"github.com/gorilla/css/scanner"
)

// Scanner supplements the legacy scanner with CSS identifiers and strings.
// In particular, whitespace escaped inside an identifier belongs to that token,
// and tabs/control characters are legal inside a quoted string. Other token
// kinds (including URLs and numbers) retain the legacy scanner's behavior.
type Scanner struct {
	input             string
	pos, line, column int
	lexer             *scanner.Scanner
	err               *scanner.Token
}

// NewScanner preprocesses CSS input and returns a scanner retaining token spelling.
func NewScanner(input string) *Scanner {
	s := &Scanner{line: 1, column: 1}
	var err error
	s.input, err = Preprocess(input)
	if err != nil {
		s.err = &scanner.Token{Type: scanner.TokenError, Value: err.Error(), Line: 1, Column: 1}
	} else {
		s.lexer = scanner.New(s.input)
	}
	return s
}

// Next returns the next token, with one-based source coordinates.
func (s *Scanner) Next() *scanner.Token {
	if s.err != nil {
		return s.err
	}
	rest := s.input[s.pos:]
	original := s.lexer.Next()
	t := *original
	t.Line, t.Column = s.line, s.column
	if len(rest) > 0 && (rest[0] == '\'' || rest[0] == '"') {
		end := stringEnd(rest)
		if end == 0 {
			t.Type, t.Value = scanner.TokenError, "invalid or unclosed CSS string"
		} else {
			t.Type, t.Value = scanner.TokenString, rest[:end]
		}
	} else if t.Type != scanner.TokenURI && t.Type != scanner.TokenUnicodeRange && t.Type != scanner.TokenCDC && startsIdent(rest) {
		end := nameEnd(rest)
		t.Type = scanner.TokenIdent
		if end < len(rest) && rest[end] == '(' {
			end++
			t.Type = scanner.TokenFunction
		}
		t.Value = rest[:end]
	}
	if t.Type == scanner.TokenError || t.Type == scanner.TokenEOF {
		s.err = &t
		return &t
	}
	s.pos += len(t.Value)
	if lines := strings.Count(t.Value, "\n"); lines > 0 {
		s.line += lines
		s.column = 1 + utf8.RuneCountInString(t.Value[strings.LastIndexByte(t.Value, '\n')+1:])
	} else {
		s.column += utf8.RuneCountInString(t.Value)
	}
	if t.Type != original.Type || t.Value != original.Value {
		// Resume after the corrected token; ordinary tokens reuse the scanner.
		s.lexer = scanner.New(s.input[s.pos:])
	}
	return &t
}

func startsIdent(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '-' {
		if len(s) == 1 {
			return false
		}
		s = s[1:]
		if s[0] == '-' {
			return true
		}
	}
	r, _ := utf8.DecodeRuneInString(s)
	return nameStart(r) || validEscape(s, 0)
}

func nameStart(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_' || r >= 0x80
}

func validEscape(s string, i int) bool {
	return i+1 < len(s) && s[i] == '\\' && s[i+1] != '\n'
}

// escapeEnd consumes a valid escape, including a hex escape's optional CSS
// whitespace terminator. That terminator is part of the original token spelling.
func escapeEnd(s string, i int) int {
	i++
	start := i
	for i < len(s) && i-start < 6 {
		if _, ok := hex(s[i]); !ok {
			break
		}
		i++
	}
	if i > start {
		if i < len(s) && strings.ContainsRune(Space, rune(s[i])) {
			i++
		}
		return i
	}
	_, size := utf8.DecodeRuneInString(s[i:])
	return i + size
}

func nameEnd(s string) int {
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case nameStart(r) || r == '-' || r >= '0' && r <= '9':
			i += size
		case validEscape(s, i):
			i = escapeEnd(s, i)
		default:
			return i
		}
	}
	return i
}

func stringEnd(s string) int {
	for i := 1; i < len(s); {
		switch s[i] {
		case s[0]:
			return i + 1
		case '\n':
			return 0
		case '\\':
			if i+1 == len(s) {
				return 0
			}
			if s[i+1] == '\n' {
				i += 2 // A CSS string continuation.
			} else {
				i = escapeEnd(s, i)
			}
		default:
			_, size := utf8.DecodeRuneInString(s[i:])
			i += size
		}
	}
	return 0
}
