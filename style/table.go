package style

import "github.com/npillmayer/w3c-dom/internal/csssyntax"

// ParseBorderSpacing checks one or two nonnegative lengths, in horizontal then
// vertical order. A single value applies to both axes. Values remain unsized;
// percentages and CSS-wide keywords are not lengths in this grammar.
func ParseBorderSpacing(input string) ([2]BoxLength, error) {
	var result [2]BoxLength
	parts, err := csssyntax.Components(input)
	if err != nil || len(parts) < 1 || len(parts) > 2 {
		return result, invalidValue("border-spacing", input)
	}
	for i, part := range parts {
		// Padding shares the nonnegative length grammar; exclude its percentage
		// branch explicitly. Keep unit checking and numeric conversion shared.
		v, err := ParseBoxLength("padding-left", part)
		if err != nil || v.Kind != AbsoluteLength && v.Kind != RelativeLength {
			return [2]BoxLength{}, invalidValue("border-spacing", input)
		}
		result[i] = v
	}
	if len(parts) == 1 {
		result[1] = result[0]
	}
	return result, nil
}
