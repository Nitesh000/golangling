// net_quiz: Quiz: what's on the wire?
//
// Some facts every backend developer needs one day, usually at 3 am.
//
// YOUR TASK: replace the question marks. One word or number each.
//
// Check it:  go run . check net_quiz
// Stuck?     go run . hint net_quiz

package netquiz

const (
	// Does TCP keep the borders between two Write calls? (yes or no)
	Answer1 = "?"
	// HTTP/3 runs on QUIC. On which protocol does QUIC run?
	Answer2 = "?"
	// Which HTTP version was the first to send many requests at the same time
	// through one TCP connection? (1.1, 2 or 3)
	Answer3 = "?"
	// "too many open files" on a web server: open what?
	Answer4 = "?"
	// Linux has epoll. What is it called on macOS?
	Answer5 = "?"
	// Which type of DNS record holds an IPv6 address? (A holds IPv4)
	Answer6 = "?"
	// A goroutine waits for data from a socket. Does it occupy an operating
	// system thread meanwhile? (yes or no)
	Answer7 = "?"
)
