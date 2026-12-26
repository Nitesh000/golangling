// modules_quiz: Quiz: modules and versions (one possible solution)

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

	Answer1 = "c"
	Answer2 = "b"
	Answer3 = "a"
	Answer4 = "b"
	Answer5 = "b"
)
