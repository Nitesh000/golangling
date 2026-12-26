// tool_quiz: Quiz: which tool do you grab?
//
// Go's tools, and how to call them:
//
//	gofmt           gofmt -w .                       one format for everybody
//	go vet          go vet ./...                     likely mistakes
//	golangci-lint   golangci-lint run                many linters in one
//	dlv             dlv test ./pkg                   debugger: break, step, look
//	pprof           go tool pprof cpu.out            where time or memory goes
//	trace           go tool trace trace.out          timeline of goroutines and GC
//	govulncheck     govulncheck ./...                known security holes
//	go work         go work init ./app ./lib         several modules together
//	race            go test -race ./...              unsynchronised access
//
// YOUR TASK: pick the best tool for each situation. Write its name exactly as
// in the left column.
//
// Check it:  go run . check tool_quiz
// Stuck?     go run . hint tool_quiz

package toolquiz

const (
	// Printf("%d", "text") compiles, but is wrong. Which built-in tool notices?
	Answer1 = "?"
	// You want to stop at line 42 and look at the variables.
	Answer2 = "?"
	// The service is slow, and you want to know which function burns the CPU.
	Answer3 = "?"
	// Every few seconds everything pauses. You want to see WHEN and why.
	Answer4 = "?"
	// Does any code you really call have a published security problem?
	Answer5 = "?"
	// You change a library and an app that uses it, in two modules, together.
	Answer6 = "?"
	// The team wants 50 more checks in CI, with one configuration file.
	Answer7 = "?"
	// A counter is sometimes too low when many requests come in.
	Answer8 = "?"
)
