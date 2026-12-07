package style

import (
	"errors"
	"reflect"
	"testing"
)

func TestListStyleExpansion(t *testing.T) {
	for _, tc := range []struct{ input, marker, position string }{
		{"square", "square", "outside"},
		{"inside", "disc", "inside"},
		{"outside", "disc", "outside"},
		{"square inside", "square", "inside"},
		{"inside square", "square", "inside"},
		{"none", "none", "outside"},
		{"none none", "none", "outside"},
		{"none inside", "none", "inside"},
		{"inside none", "none", "inside"},
		{"inside none none", "none", "inside"},
		{"none inside none", "none", "inside"},
		{"none none inside", "none", "inside"},
		{"none square inside", "square", "inside"},
		{"none inside square", "square", "inside"},
		{"inside none square", "square", "inside"},
		{"inside square none", "square", "inside"},
		{"square inside none", "square", "inside"},
		{"square none inside", "square", "inside"},
		{"outside outside", "outside", "outside"},
		{"inside outside", "outside", "inside"},
		{"outside inside", "inside", "outside"},
		{"inside INSIDE", "INSIDE", "inside"},
		{`s\71 uare/*gap*/INSIDE \6e one`, "square", "inside"},
		{"UPPER-ROMAN", "upper-roman", "outside"},
		{"CJK-IDEOGRAPHIC", "cjk-ideographic", "outside"},
		{"MyCounter inside", "MyCounter", "inside"},
		{`\31 st inside`, `\31 st`, "inside"},
		{"例 outside", "例", "outside"},
		{"--Custom inside", "--Custom", "inside"},
		{"--123", "--123", "outside"},
		{"--", "--", "outside"},
		{`"Note: ; !important" inside`, `"Note: ; !important"`, "inside"},
		{`inside"Note: "`, `"Note: "`, "inside"},
		{`'Note: 'inside`, `'Note: '`, "inside"},
		{`""`, `""`, "outside"},
		{`"none" none`, `"none"`, "outside"},
		{`'inherit' inside`, `'inherit'`, "inside"},
		{`"a\"b"`, `"a\"b"`, "outside"},
		{`'a\'b'`, `'a\'b'`, "outside"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			want := []KeyValue{
				{"list-style-type", Property(tc.marker)},
				{"list-style-position", Property(tc.position)},
				{"list-style-image", "none"},
			}
			got, err := SplitCompoundProperty("list-style", Property(tc.input))
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("expansion = %v, %v; want %v", got, err, want)
			}
			if _, err := NormalizeDeclaration("list-style", Property(tc.input)); err != nil {
				t.Fatalf("normalization disagrees: %v", err)
			}
			for _, kv := range got {
				if v, err := NormalizeDeclaration(kv.Key, kv.Value); err != nil || v != kv.Value {
					t.Errorf("expanded %s does not round-trip: %q, %v", kv.Key, v, err)
				}
			}
		})
	}
}

func TestListStyleWhitespaceAndEscapes(t *testing.T) {
	for _, marker := range []string{"'a\tb'", "'a\x01b'", "'a\\\nb'", "custom\\ ", "custom\\\t", "--custom\\ ", "\u00a0", "custom\u00a0", "inherit\u00a0", "\u00a0initial", "İNİTİAL", "\uFEFFcustom"} {
		t.Run(marker, func(t *testing.T) {
			v, err := NormalizeDeclaration("list-style-type", Property(marker))
			if err != nil || v != Property(marker) {
				t.Errorf("longhand = %q, %v; want %q", v, err, marker)
			}
			for _, input := range []string{marker, "inside " + marker, marker + " inside"} {
				got, err := SplitCompoundProperty("list-style", Property(input))
				if err != nil || len(got) != 3 || got[0].Value != Property(marker) {
					t.Errorf("%q: %v, %v", input, got, err)
				}
			}
		})
	}
}

func TestListStyleRejectsWholeDeclaration(t *testing.T) {
	for _, input := range []string{
		"", "/* empty */", "square circle", "inside disc outside", "inside inside inside",
		"none none none", "none square none", "none none inside square", `none "" none`,
		"default", `\64 efault`, "inside inherit", "initial square", `none \75 nset`,
		"square revert", "revert-layer inside", "1", "12px", "-1", "#square",
		"square, inside", "square / inside", "square !important", `"a" "b"`,
		"url(bullet.svg)", `url("bullet.svg")`, "square url(bullet.svg) inside",
		"symbols(cyclic 'a' 'b')", "linear-gradient(red, blue)", "var(--list)", "env(list)",
		"square (", "square )", "[square]", "square url(", `"unclosed`, "'a\nb'",
		"--(bad)", "--123.4", "- -custom", "square\xff",
	} {
		t.Run(input, func(t *testing.T) {
			got, err := SplitCompoundProperty("list-style", Property(input))
			if got != nil || !errors.Is(err, ErrInvalidValue) {
				t.Fatalf("partial/accepted expansion %v, %v", got, err)
			}
			if v, err := NormalizeDeclaration("list-style", Property(input)); v != NullStyle || !errors.Is(err, ErrInvalidValue) {
				t.Fatalf("accepted declaration %q, %v", v, err)
			}
		})
	}
}

func TestListStyleLonghandValidation(t *testing.T) {
	for _, tc := range []struct{ key, input, want string }{
		{"list-style-type", "DISC", "disc"},
		{"list-style-type", "MyCounter", "MyCounter"},
		{"list-style-type", `\31 st`, `\31 st`},
		{"list-style-type", "--123", "--123"},
		{"list-style-type", "inside", "inside"},
		{"list-style-type", "INSIDE", "INSIDE"},
		{"list-style-type", `"default"`, `"default"`},
		{"list-style-type", `""`, `""`},
		{"list-style-type", `/*gap*/ 'A B' /*gap*/`, `'A B'`},
		{"list-style-position", `\69 nside`, "inside"},
		{"LIST-STYLE-POSITION", "OUTSIDE", "outside"},
		{"list-style-image", `\6e one`, "none"},
	} {
		if got, err := NormalizeDeclaration(tc.key, Property(tc.input)); err != nil || got != Property(tc.want) {
			t.Errorf("%s:%s = %q, %v; want %q", tc.key, tc.input, got, err, tc.want)
		}
	}
	for key, inputs := range map[string][]string{
		"list-style-type":     {"", "default", "1", "disc square", "inside square", `"a" "b"`, "url(a)", "symbols('a')", "var(--type)", "inherit disc"},
		"list-style-position": {"", "none", "center", "inside outside", `"inside"`, "var(--position)"},
		"list-style-image":    {"", "disc", `"none"`, "none none", "url(a)", `url("a")`, "linear-gradient(red,blue)", "var(--image)"},
	} {
		for _, input := range inputs {
			if v, err := NormalizeDeclaration(key, Property(input)); v != NullStyle || !errors.Is(err, ErrInvalidValue) {
				t.Errorf("accepted %s:%s = %q, %v", key, input, v, err)
			}
		}
	}
}

func TestListStyleCSSWideAndMetadata(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"INHERIT", "inherit"}, {"initial", "initial"}, {`\75 nset`, "unset"},
		{"revert", "revert"}, {"revert-layer", "revert-layer"},
	} {
		got, err := SplitCompoundProperty("list-style", Property(tc.input))
		if err != nil || len(got) != 3 {
			t.Fatalf("%s: %v, %v", tc.input, got, err)
		}
		for _, kv := range got {
			if kv.Value != Property(tc.want) {
				t.Errorf("%s:%s = %s", tc.input, kv.Key, kv.Value)
			}
			if v, err := NormalizeDeclaration(kv.Key, Property(tc.input)); err != nil || v != Property(tc.want) {
				t.Errorf("%s normalization: %s, %v", kv.Key, v, err)
			}
		}
		if v, err := NormalizeDeclaration("LIST-STYLE", Property(tc.input)); err != nil || v != Property(tc.want) {
			t.Errorf("shorthand normalization: %s, %v", v, err)
		}
	}
	for key, initial := range map[string]Property{"list-style-type": "disc", "list-style-position": "outside", "list-style-image": "none"} {
		if InitialProperty(key) != initial || !IsCascading(key) || GroupNameFromPropertyKey(key) != PGText {
			t.Errorf("incorrect metadata for %s", key)
		}
	}
}
