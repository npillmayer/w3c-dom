package style

import (
	"testing"

	"golang.org/x/net/html"
)

func TestHTMLListTypeDefaults(t *testing.T) {
	for _, tc := range []struct {
		name string
		tags []string
		want Property
	}{
		{"ordered", []string{"ol"}, "decimal"},
		{"unordered", []string{"ul"}, "disc"},
		{"menu", []string{"menu"}, "disc"},
		{"mixed case", []string{"OL", "LI", "MeNu"}, "circle"},
		{"nested unordered", []string{"ul", "li", "ul"}, "circle"},
		{"unordered in ordered", []string{"ol", "li", "section", "ul"}, "circle"},
		{"menu in unordered", []string{"ul", "li", "menu"}, "circle"},
		{"ordered in unordered", []string{"ul", "li", "ol"}, "decimal"},
		{"third level unordered", []string{"ol", "li", "menu", "li", "ul"}, "square"},
		{"deep unordered", []string{"menu", "li", "ol", "li", "ul", "li", "ul"}, "square"},
		{"deep ordered", []string{"ul", "li", "menu", "li", "ol"}, "decimal"},
		{"nonlist ancestors", []string{"dl", "dd", "div", "ul"}, "disc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var leaf *html.Node
			for _, tag := range tc.tags {
				n := &html.Node{Type: html.ElementNode, Data: tag}
				if leaf != nil {
					leaf.AppendChild(n)
				}
				leaf = n
			}
			if got := GetUserAgentDefaultProperty(leaf, "list-style-type"); got != tc.want {
				t.Errorf("default = %q; want %q", got, tc.want)
			}
			if got := ListStyleTypeForHTMLNode(leaf); got != tc.want {
				t.Errorf("local UA declaration = %q; want %q", got, tc.want)
			}
		})
	}
	if got := InitialProperty("list-style-type"); got != "disc" {
		t.Fatalf("CSS initial changed to %q", got)
	}
	for _, n := range []*html.Node{nil, {Type: html.DocumentNode}, {Type: html.TextNode, Data: "ol"}, {Type: html.ElementNode, Namespace: "svg", Data: "ol"}, {Type: html.ElementNode, Data: "li"}, {Type: html.ElementNode, Data: "div"}} {
		if got := GetUserAgentDefaultProperty(n, "list-style-type"); got != "disc" {
			t.Errorf("non-HTML-list default = %q", got)
		}
		if got := ListStyleTypeForHTMLNode(n); got != NullStyle {
			t.Errorf("unexpected local UA declaration: %q", got)
		}
	}
	foreign := &html.Node{Type: html.ElementNode, Namespace: "svg", Data: "ol"}
	ul := &html.Node{Type: html.ElementNode, Data: "ul"}
	foreign.AppendChild(ul)
	if got := GetUserAgentDefaultProperty(ul, "list-style-type"); got != "disc" {
		t.Errorf("foreign ancestor counted as a list: %q", got)
	}
}
