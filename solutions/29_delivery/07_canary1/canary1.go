// canary1: One percent first (one possible solution)

package canary1

import "hash/fnv"

// Enabled reports whether a user gets the new feature when it is switched on for
// percent of all users. The answer for a user is always the same, and somebody
// who has it keeps it when percent grows. Different features select different
// users.
func Enabled(feature, user string, percent int) bool {
	h := fnv.New32a()
	h.Write([]byte(feature + "/" + user))
	return int(h.Sum32()%100) < percent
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
	if canary.Requests < minRequests {
		return Wait
	}
	twice := canary.Errors*stable.Requests > 2*stable.Errors*canary.Requests || stable.Requests == 0
	if twice && canary.Errors*100 > canary.Requests {
		return Rollback
	}
	return Continue
}
