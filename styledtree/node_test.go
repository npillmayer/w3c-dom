package styledtree

import (
	"github.com/npillmayer/w3c-dom/style"
	"golang.org/x/net/html"
	"testing"
)

func TestPropertyValueAncestorAndMissing(t *testing.T) {
	root := NewNodeForHTMLNode(&html.Node{Type: html.ElementNode, Data: "div"})
	pm := style.NewPropertyMap()
	pm.Add("color", "red")
	pm.Add("width", "20px")
	root.Payload.SetStyles(pm)
	child := NewNodeForHTMLNode(&html.Node{Type: html.ElementNode, Data: "p"})
	root.AddChild(child)
	if got := child.Payload.GetPropertyValue("color", nil); got != "red" {
		t.Fatalf("inherited color = %q", got)
	}
	if got := child.Payload.GetPropertyValue("width", nil); got != "auto" {
		t.Fatalf("non-inherited width = %q", got)
	}
	local := style.NewPropertyMap()
	local.Add("width", "inherit")
	if got := child.Payload.GetPropertyValue("width", local); got != "20px" {
		t.Fatalf("explicit inherit = %q", got)
	}
	local.Add("color", "blue")
	if got := child.Payload.GetPropertyValue("color", local); got != "blue" {
		t.Fatalf("local color = %q", got)
	}
	for _, node := range []*StyNode{nil, root.Payload, child.Payload} {
		if got := node.GetPropertyValue("unknown", nil); got != style.NullStyle {
			t.Fatalf("missing value = %q", got)
		}
	}
}

func TestHTMLListDefaultsForDetachedNodes(t *testing.T) {
	for _, tag := range []string{"ol", "ul", "menu"} {
		n := NewNodeForHTMLNode(&html.Node{Type: html.ElementNode, Data: tag}).Payload
		want := style.Property("disc")
		if tag == "ol" {
			want = "decimal"
		}
		if got := n.GetPropertyValue("list-style-type", nil); got != want {
			t.Errorf("detached %s = %q; want %q", tag, got, want)
		}
		for _, keyword := range []style.Property{"inherit", "initial", "unset"} {
			local := style.NewPropertyMap()
			local.Add("list-style-type", keyword)
			if got := n.GetPropertyValue("list-style-type", local); got != "disc" {
				t.Errorf("root %s:%s = %q; want CSS initial disc", tag, keyword, got)
			}
		}
	}
	// A styled subtree retains the original HTML ancestry used by UA selectors,
	// even when that ancestry is outside the styled tree.
	ol := &html.Node{Type: html.ElementNode, Data: "ol"}
	li := &html.Node{Type: html.ElementNode, Data: "li"}
	ul := &html.Node{Type: html.ElementNode, Data: "ul"}
	ol.AppendChild(li)
	li.AppendChild(ul)
	n := NewNodeForHTMLNode(ul).Payload
	if got := n.GetPropertyValue("list-style-type", nil); got != "circle" {
		t.Errorf("source ancestry lost: got %q; want circle", got)
	}
}
