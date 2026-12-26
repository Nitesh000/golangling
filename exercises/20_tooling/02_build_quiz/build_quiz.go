// build_quiz: Quiz: one command, any computer
//
// You can build a Windows program on a Mac, without installing anything:
//
//	GOOS=windows GOARCH=amd64 go build
//
// YOUR TASK: answer the questions. `go help environment`, `go tool link -h` and
// `go tool compile -h` know everything.
//
// Check it:  go run . check build_quiz
// Stuck?     go run . hint build_quiz

package buildquiz

const (
	// Which variable chooses the processor, like arm64?
	Answer1 = "?"
	// Which setting makes a program that needs no C libraries? (NAME=value)
	Answer2 = "?"
	// go build -ldflags "?? main.version=1.4.2" stamps a version into the
	// program. Which option is missing?
	Answer3 = "?"
	// go build -gcflags=?? prints which functions are inlined and which
	// variables escape to the heap. Which option is missing?
	Answer4 = "?"
	// Copying a small function's body to where it is called is named...
	Answer5 = "?"
	// Which command runs the lines that start with //go:generate?
	Answer6 = "?"
)
