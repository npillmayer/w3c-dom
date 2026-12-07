package csssyntax

import (
	"reflect"
	"testing"

	"github.com/gorilla/css/scanner"
)

func TestTextTokenSpellingAndCoordinates(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []scanner.Token
	}{
		{"'a\tb' x", []scanner.Token{
			{Type: scanner.TokenString, Value: "'a\tb'", Line: 1, Column: 1},
			{Type: scanner.TokenS, Value: " ", Line: 1, Column: 6},
			{Type: scanner.TokenIdent, Value: "x", Line: 1, Column: 7},
		}},
		{"'a\\\nb' x", []scanner.Token{
			{Type: scanner.TokenString, Value: "'a\\\nb'", Line: 1, Column: 1},
			{Type: scanner.TokenS, Value: " ", Line: 2, Column: 3},
			{Type: scanner.TokenIdent, Value: "x", Line: 2, Column: 4},
		}},
		{"custom\\ ;x", []scanner.Token{
			{Type: scanner.TokenIdent, Value: "custom\\ ", Line: 1, Column: 1},
			{Type: scanner.TokenChar, Value: ";", Line: 1, Column: 9},
			{Type: scanner.TokenIdent, Value: "x", Line: 1, Column: 10},
		}},
		{"--123 \u00a0x", []scanner.Token{
			{Type: scanner.TokenIdent, Value: "--123", Line: 1, Column: 1},
			{Type: scanner.TokenS, Value: " ", Line: 1, Column: 6},
			{Type: scanner.TokenIdent, Value: "\u00a0x", Line: 1, Column: 7},
		}},
		{"\uFEFFcustom", []scanner.Token{
			{Type: scanner.TokenIdent, Value: "\uFEFFcustom", Line: 1, Column: 1},
		}},
		{"--x\x00y\r\nz", []scanner.Token{
			{Type: scanner.TokenIdent, Value: "--x\uFFFDy", Line: 1, Column: 1},
			{Type: scanner.TokenS, Value: "\n", Line: 1, Column: 6},
			{Type: scanner.TokenIdent, Value: "z", Line: 2, Column: 1},
		}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			l := NewScanner(tc.input)
			var got []scanner.Token
			for token := l.Next(); token.Type != scanner.TokenEOF; token = l.Next() {
				if token.Type == scanner.TokenError {
					t.Fatal(token)
				}
				got = append(got, *token)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSupplementedScannerPreservesOtherTokens(t *testing.T) {
	for _, input := range []string{
		"<!-- .x {color:red} -->", "url(a.svg) calc(1px + 2%)",
		"U+0025-00FF @font-face #abc [lang|=en]", "a/*comment*/b",
	} {
		legacy, current := scanner.New(input), NewScanner(input)
		for {
			want, got := legacy.Next(), current.Next()
			if got.Type != want.Type || got.Value != want.Value {
				t.Fatalf("%q: got %+v, want %+v", input, got, want)
			}
			if got.Type == scanner.TokenEOF {
				break
			}
		}
	}
	for _, input := range []string{"'unclosed", "'a\nb'", "'a\\", "\xff"} {
		if got := NewScanner(input).Next(); got.Type != scanner.TokenError {
			t.Errorf("accepted %q: %+v", input, got)
		}
	}
}
