package css

import (
	"github.com/npillmayer/w3c-dom/style"
	"github.com/npillmayer/w3c-dom/styledtree"
)

// GetBorderSpacing resolves cascade/defaults and returns checked, unsized
// horizontal/vertical lengths. Relative values still need source-font resolution.
func GetBorderSpacing(node *styledtree.StyNode) ([2]style.BoxLength, error) {
	p, err := elementProperty(node, "border-spacing")
	if err != nil {
		return [2]style.BoxLength{}, err
	}
	return style.ParseBorderSpacing(string(p))
}
