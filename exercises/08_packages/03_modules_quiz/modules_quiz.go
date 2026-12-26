// modules_quiz: Quiz: modules and versions
//
// A module is a tree of packages that is versioned together. The file go.mod
// in its root names the module and lists what it depends on. Have a look at
// the one in the root of this repository!
//
// YOUR TASK: answer with the letter, for example "b".
//
// Check it:  go run . check modules_quiz
// Stuck?     go run . hint modules_quiz

package modulesquiz

const (
	// 1. You use v1.4.2 of a library. Which update may break your code?
	//    a) v1.4.3   b) v1.5.0   c) v2.0.0

	// 2. How do you import version 5 of github.com/go-chi/chi?
	//    a) "github.com/go-chi/chi"   b) "github.com/go-chi/chi/v5"
	//    c) "github.com/go-chi/chi@v5"

	// 3. You deleted the last use of a dependency. What cleans up go.mod?
	//    a) go mod tidy   b) go clean   c) go get -u

	// 4. Who may import example.com/shop/internal/db?
	//    a) everybody   b) only code below example.com/shop
	//    c) only code in example.com/shop/internal

	// 5. Should go.sum be committed to git?
	//    a) no, it is generated   b) yes, it proves nobody tampered with the
	//    downloads

	Answer1 = "?"
	Answer2 = "?"
	Answer3 = "?"
	Answer4 = "?"
	Answer5 = "?"
)
