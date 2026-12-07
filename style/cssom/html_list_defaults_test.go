package cssom_test

import (
	"testing"

	"github.com/npillmayer/w3c-dom/style"
)

func TestHTMLListMarkerDefaults(t *testing.T) {
	markup := `<body style="list-style:MyCounter inside!important">
<div id="ordinary">text</div>
<ol id="ordered"><li id="ordered-item"><span id="span">item</span>
  <ul id="nested-ul"><li id="nested-ul-item">
    <ol id="nested-ol"><li id="nested-ol-item">
      <menu id="deep-menu"><li id="deep-menu-item">
        <ul id="deep-ul"><li id="deep-ul-item">item</li></ul>
      </li></menu>
    </li></ol>
  </li></ul>
</li></ol>
<ul id="unordered"><li id="unordered-item">item</li></ul>
<menu id="menu"><li id="menu-item">item</li></menu>
</body>`
	nodes := styleListDocument(t, markup, "inline", "")
	for id, marker := range map[string]string{
		"ordinary": "MyCounter", "ordered": "decimal", "ordered-item": "decimal", "span": "decimal",
		"nested-ul": "circle", "nested-ul-item": "circle", "nested-ol": "decimal", "nested-ol-item": "decimal",
		"deep-menu": "square", "deep-menu-item": "square", "deep-ul": "square", "deep-ul-item": "square",
		"unordered": "disc", "unordered-item": "disc", "menu": "disc", "menu-item": "disc",
	} {
		t.Run(id, func(t *testing.T) { wantListStyle(t, nodes[id], marker, "inside", "none") })
	}
}

func TestHTMLListDefaultsAndAuthorDeclarations(t *testing.T) {
	for _, tag := range []string{"ol", "ul", "menu"} {
		for _, tc := range []struct{ decls, marker, position string }{
			{"", "", "inside"}, // The container's HTML default.
			{"list-style-type:initial", "disc", "inside"},
			{"list-style-type:inherit", "lower-roman", "inside"},
			{"list-style-type:unset", "lower-roman", "inside"},
			{"list-style:initial", "disc", "outside"},
			{"list-style:inherit", "lower-roman", "inside"},
			{"list-style:unset", "lower-roman", "inside"},
			{"list-style:inside", "disc", "inside"},
			{"list-style:none", "none", "outside"},
			{"list-style:MyCounter outside", "MyCounter", "outside"},
			{"list-style:upper-alpha!important;list-style-type:circle", "upper-alpha", "outside"},
			{"list-style:inside;list-style-type:circle!important", "circle", "inside"},
		} {
			for _, route := range []string{"inline", "inspected", "legacy"} {
				t.Run(tag+"/"+tc.decls+"/"+route, func(t *testing.T) {
					attributes, rules := ` id="target"`, ""
					if route == "inline" {
						attributes += ` style="` + tc.decls + `"`
					} else {
						rules = "#target {" + tc.decls + "}"
					}
					markup := `<body><ol style="list-style:lower-roman inside!important"><li><` + tag + attributes + `><li id="item">text</li></` + tag + `></li></ol></body>`
					nodes := styleListDocument(t, markup, route, rules)
					marker := tc.marker
					if marker == "" {
						marker = "circle"
						if tag == "ol" {
							marker = "decimal"
						}
					}
					wantListStyle(t, nodes["target"], marker, tc.position, "none")
					wantListStyle(t, nodes["item"], marker, tc.position, "none")
				})
			}
		}
	}
	for _, route := range []string{"inspected", "legacy"} {
		t.Run("universal author rule/"+route, func(t *testing.T) {
			nodes := styleListDocument(t, `<ol id="list"><li id="item">text</li></ol>`, route, `* {list-style-type:MyCounter}`)
			wantListStyle(t, nodes["list"], "MyCounter", "outside", "none")
			wantListStyle(t, nodes["item"], "MyCounter", "outside", "none")
		})
	}
}

func TestHTMLListConfiguredDefaults(t *testing.T) {
	nodes := styleListDocument(t, `<body>
<ol id="ordered"><li id="item"><ul id="nested"><li id="nested-item">text</li></ul></li></ol>
<ul id="unordered"><li>text</li></ul><menu id="menu"><li>text</li></menu>
<ol id="initial" style="list-style:initial"><li id="initial-item">text</li></ol>
<ol id="author" style="list-style-type:MyCounter"><li id="author-item">text</li></ol>
</body>`, "inline", "", style.KeyValue{Key: "list-style-type", Value: "upper-alpha"})
	for _, id := range []string{"ordered", "item", "nested", "nested-item", "unordered", "menu"} {
		wantListStyle(t, nodes[id], "upper-alpha", "outside", "none")
	}
	for _, id := range []string{"initial", "initial-item"} {
		wantListStyle(t, nodes[id], "disc", "outside", "none")
	}
	for _, id := range []string{"author", "author-item"} {
		wantListStyle(t, nodes[id], "MyCounter", "outside", "none")
	}
}
