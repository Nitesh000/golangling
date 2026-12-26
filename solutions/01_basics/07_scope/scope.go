// scope: Quiz: which x is it? (one possible solution)

package scope

const (
	Answer1 = 1  // the inner x is a different variable
	Answer2 = 5  // = changes the outer x
	Answer3 = 13 // the inner x starts as a copy (10+1), then 11+2 is stored in y
)
