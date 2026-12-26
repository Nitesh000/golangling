// canary1: One percent first
//
// Miners took a canary underground. If the bird fell off its perch, they knew that
// the air was bad. A canary release does the same: the new version first gets
// very few users. If they see more errors than the others, it is rolled back
// before most people have noticed.
//
//	blue-green   two complete installations, all users switch at once
//	rolling      replace one server after another
//	canary       a small share of the users, then more and more
//	feature flag the code is there already, and is switched on per user
//
// YOUR TASK: choose the users, and judge the canary.
//
// Check it:  go run . check canary1
// Stuck?     go run . hint canary1

package canary1

// Enabled reports whether a user gets the new feature when it is switched on for
// percent of all users. The answer for a user is always the same, and somebody
// who has it keeps it when percent grows. Different features select different
// users.
func Enabled(feature, user string, percent int) bool {
	// TODO
	return false
}

type Stats struct{ Requests, Errors int }

type Verdict string

const (
	Wait     Verdict = "wait"
	Continue Verdict = "continue"
	Rollback Verdict = "rollback"
)

const minRequests = 100

// Judge compares the new version with the old one.
//
//   - With less than 100 requests to the canary: Wait, any result could be chance.
//   - If its error rate is more than twice the stable one, and also more than 1
//     percent: Rollback.
//   - Otherwise: Continue.
func Judge(stable, canary Stats) Verdict {
	// TODO
	return Wait
}
