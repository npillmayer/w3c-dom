package dimen_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/npillmayer/w3c-dom/dimen"
)

func TestCSSPixelsScaleAndStorageRange(t *testing.T) {
	for _, tc := range []struct {
		name string
		du   dimen.DU
		want float64
	}{
		{"zero", 0, 0},
		{"pixel", dimen.PX, 1},
		{"negative pixel", -dimen.PX, -1},
		{"half pixel", dimen.PX / 2, .5},
		{"source quantum", 1, 1.0 / 49152},
		{"negative source quantum", -1, -1.0 / 49152},
		{"point", dimen.BP, 4.0 / 3},
		{"inch", dimen.IN, 96},
		{"minimum storage", math.MinInt32, -2147483648.0 / 49152},
		{"maximum storage", math.MaxInt32, 2147483647.0 / 49152},
		// These values are not interpreted as glue or rejected as nonphysical.
		{"fil", dimen.Fil, 2147483644.0 / 49152},
		{"fill", dimen.Fill, 2147483645.0 / 49152},
		{"filll", dimen.Filll, 2147483646.0 / 49152},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.du.CSSPixels(); got != tc.want {
				t.Fatalf("CSSPixels(%d) = %.17g, want %.17g", tc.du, got, tc.want)
			}
		})
	}
}

func TestCSSPixelsRetainsParsedPrecision(t *testing.T) {
	// Parsing quantizes once to source DU. Conversion keeps that result in
	// float64; it neither recovers the authored decimal nor narrows to float32.
	for _, tc := range []struct {
		number, unit string
		du           dimen.DU
		want         float64
	}{
		{".1", "px", 4915, 4915.0 / 49152},
		{"-.1", "mm", -18577, -18577.0 / 49152},
		{"1", "pt", 65536, 4.0 / 3},
	} {
		t.Run(tc.number+tc.unit, func(t *testing.T) {
			d, err := dimen.ParseAbsolute(tc.number, tc.unit)
			if err != nil || d != tc.du {
				t.Fatalf("ParseAbsolute = %d, %v; want %d", d, err, tc.du)
			}
			got := d.CSSPixels()
			if got != tc.want || got == float64(float32(got)) {
				t.Fatalf("lost fractional precision: %.17g, want %.17g", got, tc.want)
			}
		})
	}
}

func ExampleDU_CSSPixels() {
	fmt.Println(dimen.IN.CSSPixels())
	fmt.Println((dimen.PX / 2).CSSPixels())
	// Output:
	// 96
	// 0.5
}
