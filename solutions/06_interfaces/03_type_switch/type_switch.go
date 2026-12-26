// type_switch: What's in the box? (one possible solution)

package typeswitch

import (
	"fmt"
	"strings"
)

func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nothing"
	case int:
		return fmt.Sprintf("number %d", x)
	case string:
		return fmt.Sprintf("text of length %d", len(x))
	case bool:
		if x {
			return "yes"
		}
		return "no"
	case []any:
		parts := make([]string, len(x))
		for i, item := range x {
			parts[i] = Describe(item)
		}
		return fmt.Sprintf("list of %d: %s", len(x), strings.Join(parts, ", "))
	default:
		return fmt.Sprintf("unknown (%T)", x)
	}
}
