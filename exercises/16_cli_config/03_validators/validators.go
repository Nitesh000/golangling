// validators: validator: rules as tags
//
// Instead of dozens of ifs, describe what is valid in tags. Gin uses the same
// package behind the scenes.
//
// YOUR TASK: add the tags and write Check.
//
//	Name   required, 3 to 20 characters
//	Email  required, an e-mail address
//	Age    from 18 to 130
//	Plan   "free" or "pro"
//	Site   optional, but if given it must be a url
//	Tags   at most 3, none of them empty
//
// Check it:  go run . check validators
// Stuck?     go run . hint validators

package validators

type SignUp struct {
	Name  string
	Email string
	Age   int
	Plan  string
	Site  string
	Tags  []string
}

// Check returns the broken rule per field, for example {"Age": "gte"}. The map
// is empty when everything is fine.
func Check(s SignUp) map[string]string {
	problems := map[string]string{}
	// TODO
	return problems
}
