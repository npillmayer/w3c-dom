package css_test

import (
	"testing"

	"github.com/npillmayer/w3c-dom/dimen"
	"github.com/npillmayer/w3c-dom/style/css"
)

func TestTablePropertyCascade(t *testing.T) {
	nodes := displayNodes(t, `<div style="border-spacing:3px 4px;border-collapse:collapse;empty-cells:hide;text-align:right;vertical-align:bottom;table-layout:fixed"><table id="table"><thead><tr><th id="cell" style="vertical-align:top">A</th></tr></thead></table><table id="reset" style="border-spacing:initial;border-collapse:unset"></table></div>`, nil)
	spacing, err := css.GetBorderSpacing(nodes["table"])
	if err != nil || spacing[0].Absolute != 3*dimen.PX || spacing[1].Absolute != 4*dimen.PX {
		t.Fatal(spacing, err)
	}
	for _, tc := range []struct{ id, key, value string }{
		{"table", "table-layout", "auto"}, {"table", "border-collapse", "collapse"},
		{"table", "empty-cells", "hide"}, {"cell", "text-align", "right"},
		{"cell", "vertical-align", "top"}, {"table", "vertical-align", "baseline"},
		{"reset", "border-collapse", "collapse"},
	} {
		got, err := css.GetBoxKeyword(nodes[tc.id], tc.key)
		if err != nil || got != tc.value {
			t.Fatal(tc, got, err)
		}
	}
	spacing, err = css.GetBorderSpacing(nodes["reset"])
	if err != nil || spacing[0].Absolute != 0 || spacing[1].Absolute != 0 {
		t.Fatal(spacing, err)
	}
}
