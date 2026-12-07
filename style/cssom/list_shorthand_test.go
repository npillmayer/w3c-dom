package cssom_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/aymerick/douceur/parser"
	"github.com/npillmayer/w3c-dom/style"
	"github.com/npillmayer/w3c-dom/style/css"
	"github.com/npillmayer/w3c-dom/style/cssom"
	"github.com/npillmayer/w3c-dom/style/cssom/douceuradapter"
	"github.com/npillmayer/w3c-dom/styledtree"
	"golang.org/x/net/html"
)

func TestListStyleCascade(t *testing.T) {
	for _, tc := range []struct{ name, decls, marker, position string }{
		{"later longhand", "list-style:square inside;list-style-type:circle", "circle", "inside"},
		{"later shorthand resets", "list-style-type:square;list-style-position:inside;list-style:outside", "disc", "outside"},
		{"duplicate order", "list-style:square;list-style-type:circle;list-style:inside", "disc", "inside"},
		{"winning longhand order", "list-style-type:square;list-style:inside;list-style-type:circle", "circle", "inside"},
		{"earlier important shorthand", "list-style:square inside!important;list-style-type:circle;list-style:outside", "square", "inside"},
		{"later important longhand", "list-style:square inside!important;list-style-type:circle!important", "circle", "inside"},
		{"earlier important longhand", "list-style-type:circle!important;list-style:inside", "circle", "inside"},
		{"later important shorthand resets", "list-style-type:circle!important;list-style:inside!important", "disc", "inside"},
		{"important reset survives", "list-style:outside!important;list-style-type:circle;list-style-position:inside", "disc", "outside"},
		{"invalid later shorthand", "list-style:square inside;list-style:circle disc!important", "square", "inside"},
		{"invalid later longhand", "list-style-type:square;list-style-type:default!important;list-style-position:inside;list-style-position:below!important", "square", "inside"},
		{"unsupported URL does not displace", "list-style:square inside;list-style:circle url(a)!important;list-style-image:url(a)", "square", "inside"},
		{"unsupported function does not displace", "list-style:square inside;list-style:var(--list)!important;list-style-type:symbols('a')!important", "square", "inside"},
		{"quoted declaration punctuation", "list-style:'Note: ; !important' inside;list-style-type:circle;list-style:'Next: ; '!important", "'Next: ; '", "outside"},
		{"custom name case", `list-style:MyCounter inside;list-style-type:\31 st`, `\31 st`, "inside"},
		{"hex-escaped tab string", `list-style:'a\9 b' inside`, `'a\9 b'`, "inside"},
		{"hex-escaped trailing space", `list-style:custom\20;list-style-position:inside`, `custom\20`, "inside"},
		{"position name ambiguity", "list-style:inside outside", "outside", "inside"},
		{"both none slots", "list-style:square inside;list-style:none none", "none", "outside"},
	} {
		for _, route := range []string{"inline", "inspected", "legacy"} {
			t.Run(tc.name+"/"+route, func(t *testing.T) {
				n := boxNode(t, route, tc.decls, "")
				wantListStyle(t, n, tc.marker, tc.position, "none")
				if got := css.GetLocalProperty(n.Styles(), "list-style"); got != style.NullStyle {
					t.Errorf("unexpanded shorthand stored: %q", got)
				}
			})
		}
	}
	for _, route := range []string{"inspected", "legacy"} {
		t.Run("specificity/"+route, func(t *testing.T) {
			n := boxNode(t, route, "list-style:square inside", `#x {list-style-type:MyCounter} .box {list-style:outside} #x {list-style:disc circle!important}`)
			wantListStyle(t, n, "MyCounter", "outside", "none")
		})
	}
}

func TestListStyleInspection(t *testing.T) {
	input := `list-style:square inside;list-style:disc circle!important;list-style:url(a);list-style-type:default;list-style-position:below;list-style-image:url(a);list-style:var(--list);list-style-type:symbols('a')`
	r := cssom.InspectStylesheet(".unmatched {" + input + "}")
	decls, diagnostics := cssom.InspectInlineStyle(input)
	for i, ds := range [][]cssom.Diagnostic{r.Diagnostics, diagnostics} {
		if len(ds) != 7 {
			t.Fatalf("route %d lost diagnostics: %+v", i, ds)
		}
		for j, d := range ds {
			if d.Code != "css.invalid-value" || d.Declaration != j+2 || d.Rule != 1-i || d.Line < 1 || d.Column < 1 || !errors.Is(d.Err, style.ErrInvalidValue) {
				t.Errorf("wrong provenance: %+v", d)
			}
		}
	}
	for _, source := range [][]cssom.SourceDeclaration{r.Rules[0].Declarations, decls} {
		if len(source) != 8 || source[1].Value != "disc circle" || !source[1].Important || source[1].Valid || !source[0].Valid || source[2].Value != "url(a)" {
			t.Fatalf("source lost: %+v", source)
		}
	}
	if got := r.Sheet.Rules()[0].Value("list-style"); got != "square inside" {
		t.Fatalf("invalid declarations displaced valid value: %q", got)
	}
}

func TestListStyleInheritance(t *testing.T) {
	for _, route := range []string{"inline", "inspected", "legacy"} {
		t.Run(route, func(t *testing.T) {
			var rules strings.Builder
			attrs := func(id, declarations string) string {
				if declarations == "" {
					return ` id="` + id + `"`
				}
				if route == "inline" {
					return ` id="` + id + `" style="` + declarations + `"`
				}
				rules.WriteString("#" + id + " {" + declarations + "}")
				return ` id="` + id + `"`
			}
			markup := `<html` + attrs("root", "list-style:inherit") + `><head></head><body><ul` + attrs("parent", "list-style:MyCounter inside") + `>`
			for _, tc := range []struct{ id, declarations string }{
				{"default", ""}, {"inherit", "list-style:inherit"}, {"unset", "list-style:unset"},
				{"initial", "list-style:initial"}, {"reset", "list-style:outside"},
				{"longhand", "list-style-type:circle"}, {"none", "list-style:none"},
				{"revert", "list-style:revert"}, {"revert-layer", "list-style:revert-layer"},
			} {
				markup += `<li` + attrs(tc.id, tc.declarations) + `>item</li>`
			}
			markup += `<li><ul` + attrs("nested", "list-style:circle outside") + `><li` + attrs("grandchild", "list-style:unset") + `>item</li></ul></li></ul></body></html>`
			nodes := styleListDocument(t, markup, route, rules.String())
			wantListStyle(t, nodes["root"], "disc", "outside", "none")
			for _, id := range []string{"parent", "default", "inherit", "unset"} {
				wantListStyle(t, nodes[id], "MyCounter", "inside", "none")
			}
			for _, id := range []string{"initial", "reset"} {
				wantListStyle(t, nodes[id], "disc", "outside", "none")
			}
			wantListStyle(t, nodes["longhand"], "circle", "inside", "none")
			wantListStyle(t, nodes["none"], "none", "outside", "none")
			for _, id := range []string{"nested", "grandchild"} {
				wantListStyle(t, nodes[id], "circle", "outside", "none")
			}
			for _, keyword := range []string{"revert", "revert-layer"} {
				wantListStyle(t, nodes[keyword], keyword, keyword, keyword)
			}
		})
	}
}

func TestListStyleInlinePriority(t *testing.T) {
	markup := `<body><ul><li id="normal" style="list-style:circle inside">a</li><li id="important" style="list-style:circle inside!important">b</li></ul></body>`
	for _, route := range []string{"inspected", "legacy"} {
		nodes := styleListDocument(t, markup, route, `#normal, #important {list-style:square outside!important}`)
		wantListStyle(t, nodes["normal"], "square", "outside", "none")
		wantListStyle(t, nodes["important"], "circle", "inside", "none")
	}
}

func TestListStyleNativeWhitespace(t *testing.T) {
	for _, marker := range []string{"'a\tb'", "'a\x01b'", "'a\\\nb'", "custom\\ ", "custom\\\t", "\u00a0", "custom\u00a0", "inherit\u00a0", "\u00a0initial", "İNİTİAL", "\uFEFFcustom"} {
		for _, key := range []string{"list-style", "list-style-type"} {
			input := key + ":" + marker + ";color:red"
			t.Run(input, func(t *testing.T) {
				declarations, diagnostics := cssom.InspectInlineStyle(input)
				if len(diagnostics) != 0 || len(declarations) != 2 || declarations[0].Value != style.Property(marker) {
					t.Errorf("inspection: %+v, %+v", declarations, diagnostics)
				}
				for _, route := range []string{"inline", "inspected"} {
					n := boxNode(t, route, input, "")
					wantListStyle(t, n, marker, "outside", "none")
					if v, _ := css.GetProperty(n, "color"); v != "red" {
						t.Errorf("%s lost following declaration: %q", route, v)
					}
				}
			})
		}
	}
}

func TestListStyleEscapedImportance(t *testing.T) {
	for _, route := range []string{"inline", "inspected"} {
		for _, input := range []string{
			`list-style:square inside !\69 mportant;list-style-type:circle;list-style-position:outside`,
			`list-style:square inside;list-style-type:circle !İMPORTANT`,
		} {
			n := boxNode(t, route, input, "")
			wantListStyle(t, n, "square", "inside", "none")
		}
	}
	declarations, diagnostics := cssom.InspectInlineStyle(`list-style:square !\69 mportant`)
	if len(diagnostics) != 0 || len(declarations) != 1 || !declarations[0].Important || declarations[0].Value != "square" {
		t.Fatalf("lost escaped importance: %+v, %+v", declarations, diagnostics)
	}
}

func TestListStyleDiagnosticAfterQuotedTab(t *testing.T) {
	input := "list-style:'a\tb' !important;\n  list-style:disc circle"
	declarations, diagnostics := cssom.InspectInlineStyle(input)
	if len(declarations) != 2 || !declarations[0].Important || declarations[0].Value != "'a\tb'" || !declarations[0].Valid {
		t.Fatalf("lost first declaration: %+v", declarations)
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "css.invalid-value" || diagnostics[0].Line != 2 || diagnostics[0].Column != 3 || diagnostics[0].Declaration != 2 {
		t.Fatalf("wrong diagnostic after corrected token: %+v", diagnostics)
	}
	r := cssom.InspectStylesheet("\uFEFF.x {list-style:\uFEFFcustom}")
	if len(r.Diagnostics) != 0 || len(r.Rules) != 1 || r.Rules[0].Column != 2 || r.Rules[0].Declarations[0].Value != "\uFEFFcustom" {
		t.Fatalf("input BOM confused with value text: %+v", r)
	}
}

func styleListDocument(t *testing.T, markup, route, rules string, defaults ...style.KeyValue) map[string]*styledtree.StyNode {
	t.Helper()
	h, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		t.Fatal(err)
	}
	om := cssom.NewCSSOM(defaults)
	if rules != "" {
		var sheet cssom.StyleSheet
		if route == "legacy" {
			parsed, err := parser.Parse(rules)
			if err != nil {
				t.Fatal(err)
			}
			sheet = douceuradapter.Wrap(parsed)
		} else {
			r := cssom.InspectStylesheet(rules)
			if len(r.Diagnostics) != 0 {
				t.Fatal(r.Diagnostics)
			}
			sheet = r.Sheet
		}
		if err := om.AddStylesForScope(nil, sheet, cssom.Author); err != nil {
			t.Fatal(err)
		}
	}
	root, err := om.Style(h)
	if err != nil {
		t.Fatal(err)
	}
	nodes := make(map[string]*styledtree.StyNode)
	var visit func(*styledtree.StyNode)
	visit = func(n *styledtree.StyNode) {
		for _, a := range n.HTMLNode().Attr {
			if a.Key == "id" {
				nodes[a.Val] = n
			}
		}
		for _, child := range n.Children(true) {
			visit(child.Payload)
		}
	}
	visit(root.Payload)
	return nodes
}

func wantListStyle(t *testing.T, n *styledtree.StyNode, marker, position, image string) {
	t.Helper()
	if n == nil {
		t.Fatal("missing list element")
	}
	for key, want := range map[string]string{"list-style-type": marker, "list-style-position": position, "list-style-image": image} {
		if got, err := css.GetProperty(n, key); err != nil || got != style.Property(want) {
			t.Errorf("%s = %q, %v; want %q", key, got, err, want)
		}
	}
}
