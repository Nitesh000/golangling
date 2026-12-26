// type_switch: What's in the box?
//
// Sometimes you really don't know what you get, for example from JSON. The type
// any accepts everything, and a type switch finds out what is inside.
//
//	n, ok := v.(int)      // type assertion: is it an int?
//	switch x := v.(type)  // or check many types at once
//
// YOUR TASK: write Describe with these results:
//
//	nil                -> nothing
//	42                 -> number 42
//	"hi"               -> text of length 2
//	true / false       -> yes / no
//	[]any{1, "a"}      -> list of 2: number 1, text of length 1
//	anything else      -> unknown (string-like T), for example unknown (float64)
//
// Check it:  go run . check type_switch
// Stuck?     go run . hint type_switch

package typeswitch

func Describe(v any) string {
	// TODO. For the last case, the verb %T prints a value's type.
	return ""
}
