package style

import (
	"errors"
	"testing"

	"github.com/npillmayer/w3c-dom/dimen"
)

func TestBorderSpacingGrammar(t *testing.T) {
	for _, input := range []string{"3px", "3px 4px", "3px/**/4px", "0", "0em", "1em 2rem"} {
		got, err := ParseBorderSpacing(input)
		if err != nil || got[0].Kind == InvalidLength || got[1].Kind == InvalidLength {
			t.Fatal(input, got, err)
		}
	}
	got, err := ParseBorderSpacing("3px/**/4px")
	if err != nil || got[0].Absolute != 3*dimen.PX || got[1].Absolute != 4*dimen.PX {
		t.Fatal(got, err)
	}
	for _, input := range []string{"", "-1px", "-1e-100px", "1px 2px 3px", "10%", "auto", "1", "1px,2px", "calc(1px + 1px)"} {
		if _, err := ParseBorderSpacing(input); !errors.Is(err, ErrInvalidValue) {
			t.Fatal(input, err)
		}
	}
	for key, value := range map[string]string{"border-collapse": `c\6f llapse`, "table-layout": "FIXED", "empty-cells": "hide", "vertical-align": "middle", "text-align": "RIGHT"} {
		if _, err := NormalizeDeclaration(key, Property(value)); err != nil {
			t.Fatal(key, err)
		}
	}
	if _, err := NormalizeDeclaration("border-spacing", "1px -2px"); !errors.Is(err, ErrInvalidValue) {
		t.Fatal(err)
	}
	for _, value := range []Property{"-2px", "10%", "calc(1px + 2px)"} {
		if got, err := NormalizeDeclaration("vertical-align", value); err != nil || got != value {
			t.Fatal("valid unsupported alignment must reach the consumer", got, err)
		}
	}
}
