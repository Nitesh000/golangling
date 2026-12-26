// Package explain turns the Go toolchain's messages into plain English with a
// next step, so learners know what to fix rather than just what is wrong.
package explain

import (
	"regexp"
	"strings"
)

// Tip explains one message.
type Tip struct {
	Why string // what the message means
	Fix string // what to try
}

type rule struct {
	re       *regexp.Regexp
	why, fix string // may use $1, $2 for captured groups
}

func r(re, why, fix string) rule { return rule{regexp.MustCompile(re), why, fix} }

// Order matters: the first match wins, so specific rules come first.
var compile = []rule{
	r(`declared and not used: (\w+)`, "You created the variable `$1` but never read it. Go refuses to build programs with unused variables.", "Use `$1` somewhere, delete it, or assign to `_` if you only need part of a result."),
	r(`"([^"]+)" imported and not used`, "The package `$1` is imported but nothing from it is used.", "Delete the import line, or use the package. Editors with Go support do this on save."),
	r(`undefined: (fmt|strings|errors|os|time|sync|strconv|sort|slices|maps|context|io|json|http|bytes|math|testing)$`, "You are using the package `$1` without importing it.", "Add it to the import block at the top of the file."),
	r(`undefined: (\w+)\.(\w+)`, "Package `$1` has nothing called `$2` that you can reach. Only names starting with a Capital letter are visible outside their package.", "Check the spelling and the capital letter."),
	r(`undefined: (\w+)`, "Go doesn't know the name `$1` at this point.", "Check the spelling, declare it with `:=` or `var`, or see whether it was declared inside a block that has already ended."),
	r(`no new variables on left side of :=`, "`:=` declares new variables, but everything on the left already exists.", "Use plain `=` to give an existing variable a new value."),
	r(`assignment mismatch: (\d+) variables? but (.+) returns? (\d+) values?`, "$2 gives back $3 value(s), but you are catching $1.", "Match the number of variables. Use `_` for a result you don't need, but think twice before ignoring an error."),
	r(`assignment mismatch`, "The number of variables on the left doesn't match the number of values on the right.", "Count both sides and make them equal."),
	r(`missing return`, "This function promises a result, but some path reaches the closing brace without a `return`.", "Add a `return` for every way through the function, including the one after the last `if` or loop."),
	r(`not enough return values`, "The function signature promises more results than this `return` provides.", "Return one value for each result type. For `(T, error)` the success case is `return value, nil`."),
	r(`too many return values`, "This `return` gives back more values than the function signature promises.", "Add the result types to the signature, or return less."),
	r(`not enough arguments in call to (\S+)`, "`$1` needs more arguments than you passed.", "Compare your call with the function's signature (the `want` line shows the types)."),
	r(`too many arguments in call to (\S+)`, "`$1` takes fewer arguments than you passed.", "Compare your call with the function's signature. To pass a whole slice to a variadic function, write `slice...`."),
	r(`does not implement (\S+) \(method (\w+) has pointer receiver\)`, "`$2` is defined on the pointer type, so only a pointer satisfies `$1`.", "Pass the address with `&value`, or change the method to a value receiver."),
	r(`does not implement (\S+) \(missing method (\w+)\)`, "To count as a `$1`, the type needs a method called `$2`.", "Write that method with exactly the name and signature the interface asks for."),
	r(`does not implement (\S+) \(wrong type for method (\w+)\)`, "The type has a method `$2`, but its parameters or results differ from what `$1` asks for.", "Compare the `have` and `want` lines and change the signature."),
	r(`does not (?:satisfy|implement) (\S+)`, "This type isn't allowed here because it doesn't meet the constraint or interface `$1`.", "Use a type that does, or loosen the constraint."),
	r(`cannot infer (\w+)`, "Go can't work out the type parameter `$1` from the arguments.", "Spell it out in square brackets, like `Name[int](...)`."),
	r(`cannot use generic (?:type|function) (\w+)`, "`$1` is generic, so it needs a type in square brackets.", "Write something like `$1[string]`."),
	r(`cannot use nil as (\S+) value`, "A `$1` always holds a real value and can't be `nil`.", "Return its zero value instead (`0`, `\"\"`, `false` or `T{}`)."),
	r(`cannot use (.+) \((?:untyped )?(.+)\) as (\S+) value in (.+)`, "`$1` is a $2, but this $4 needs a `$3`. Go never converts types for you.", "Convert it, like `$3(value)`; use the `strconv` package between text and numbers; or change the declared type."),
	r(`mismatched types (?:untyped )?(\S+) and (?:untyped )?(\S+)\)`, "The two sides have different types: `$1` and `$2`. Go never mixes types silently, not even int and float64.", "Convert one side, for example `$1(value)`."),
	r(`invalid operation: operator (\S+) not defined on (.+)`, "The operator `$1` doesn't work on $2.", "In generic code, tighten the constraint (such as `cmp.Ordered`). Otherwise check that you are using the value you meant."),
	r(`cannot compare|incomparable|can only be compared to nil`, "Slices, maps and functions can't be compared with `==`.", "Use `slices.Equal` or `maps.Equal`, or compare the parts you care about."),
	r(`cannot assign to struct field (.+) in map`, "`$1` lives inside a map, and values in a map can't be changed in place.", "Copy it out, change the copy, and store it back; or keep pointers in the map."),
	r(`cannot assign to (.+) \(.*(?:constant|neither addressable)`, "`$1` can't be changed: it is a constant, or a byte inside a string (strings are read-only).", "Use a `var`, or build a new value. For strings convert to `[]rune` first."),
	r(`(\S+) undefined \(type (\S+) has no field or method (\w+), but does have (?:field|method) (\w+)\)`, "There is no `$3` on `$2`, but there is a `$4`. Capital letters matter in Go.", "Did you mean `$4`?"),
	r(`(\S+) undefined \(type (.+) has no field or method (\w+)\)`, "The type `$2` has no field or method called `$3`.", "Check the spelling, or add that field or method to the type."),
	r(`(\S+) undefined \(cannot refer to unexported (?:field|method) (\w+)\)`, "`$2` starts with a lowercase letter, so it is private to its package.", "Use an exported (Capitalised) method, or export the name in its own package."),
	r(`name (\w+) not exported by package (\w+)|cannot refer to unexported name (\S+)`, "Names starting with a lowercase letter are private to their package.", "Capitalise the name where it is defined, and here."),
	r(`(\w+) redeclared in this block`, "`$1` is declared twice in the same scope.", "Rename or delete one of them. If you just want a new value, use `=`."),
	r(`non-boolean condition|non-bool`, "Conditions must be true or false. Go has no \"truthy\" values.", "Compare explicitly, such as `if n != 0` or `if s != \"\"`."),
	r(`is not used$`, "This line computes something and throws the result away.", "Assign the result to a variable, return it, or delete the line. Remember `append` returns the new slice."),
	r(`overflows? (\w+)|cannot use .+ \(truncated\)|constant .+ truncated`, "The number doesn't fit in the type.", "Use a larger type, or convert deliberately."),
	r(`cannot range over (.+)`, "`range` works on slices, arrays, maps, strings, channels, integers and iterator functions, but not on $1.", "Loop over one of those instead."),
	r(`invalid recursive type`, "A struct can't contain itself: it would be infinitely large.", "Hold a pointer, like `next *Node`."),
	r(`impossible type assertion|is not an interface`, "Type assertions `v.(T)` only make sense when `v` is an interface.", "Declare the value as an interface type (such as `any`), or use a normal conversion `T(v)`."),
	r(`missing (?:',' before newline|',')`, "A list spread over several lines needs a comma after every item, including the last.", "Add the comma at the end of the line above."),
	r(`syntax error: non-declaration statement outside function body`, "Statements must live inside a function. At the top level only `var`, `const`, `type`, `func` and `import` are allowed.", "Replace `x := 1` with `var x = 1`, or move it into a function. A stray `}` above can also cause this."),
	r(`string literal not terminated|newline in string`, "A string was opened with a quote but never closed on the same line.", "Add the closing `\"`. For text over several lines use backticks."),
	r(`unexpected newline, expected|unexpected semicolon or newline`, "Go ends statements at the end of the line, and this one isn't finished.", "Keep the opening `{` on the same line as `if`, `for` or `func`, and check for a missing part."),
	r(`syntax error`, "Go couldn't read the code at this spot. The real mistake is often on this line or the one just above.", "Look for a missing bracket, brace, comma or quote."),
	r(`import cycle not allowed`, "Two packages import each other, directly or through others.", "Move the shared part into a third package both can import."),
	r(`no required module provides package (\S+)`, "The package `$1` isn't listed in go.mod.", "Check the import path for typos. For a real dependency run `go get` with that path."),
	r(`possible misuse of|Printf format (\S+) has arg|Printf format`, "The verbs in the format string don't match the values you passed.", "Common verbs: `%d` integers, `%s` text, `%q` quoted text, `%.2f` decimals, `%v` anything, `%w` wrapping errors in fmt.Errorf."),
	r(`passes lock by value|copies lock value`, "A mutex is being copied. A copied lock protects nothing.", "Use a pointer receiver or pass a pointer."),
	r(`the cancel function .*(?:not used|discarded)`, "The cancel function of this context is never called, which leaks a timer.", "Write `defer cancel()` right after creating the context."),
}

var runtime = []rule{
	r(`WARNING: DATA RACE`, "Two goroutines touched the same variable at the same time and at least one of them wrote to it.", "Protect it with a `sync.Mutex`, use `sync/atomic`, or let a single goroutine own it and talk to it over a channel."),
	r(`concurrent map (?:writes|read and map write|iteration and map write)`, "Ordinary maps can't be used by several goroutines at once when any of them writes.", "Guard the map with a `sync.Mutex`."),
	r(`all goroutines are asleep - deadlock`, "Every goroutine is waiting for something that will never happen.", "Is there a send without a receiver, a `range` over a channel nobody closes, or a `wg.Wait()` missing a `Done`?"),
	r(`test timed out|took too long`, "The code never finished. It is stuck in an endless loop or waiting forever.", "Check that loops move towards their end, channels get closed, locks get released, and every goroutine can stop."),
	r(`assignment to entry in nil map`, "The map was declared but never created, so there is nowhere to store the entry.", "Create it first with `make(map[K]V)` or a literal `map[K]V{}`."),
	r(`nil pointer dereference`, "The code followed a pointer (or interface) that is `nil`, meaning it points at nothing.", "Find where the value should have been set, or check `if p == nil` before using it."),
	r(`index out of range \[(-?\d+)\](?: with length (\d+))?`, "You asked for index $1, but valid indexes run from 0 to length-1.", "Check the loop bounds (`<`, not `<=`) and handle the empty case."),
	r(`slice bounds out of range`, "The slice expression reaches past the end.", "Check the length first, or clamp with `min(end, len(s))`."),
	r(`interface conversion: .*is (.+), not (.+)`, "A type assertion guessed wrong: the value is a $1, not a $2.", "Use the two-value form `v, ok := x.($2)` and handle `!ok`."),
	r(`integer divide by zero`, "Something was divided by zero.", "Check the divisor first and return an error."),
	r(`send on closed channel`, "Code sent on a channel after it was closed.", "Only the sender should close, once, after its last send."),
	r(`close of (?:closed|nil) channel`, "The channel was closed twice, or never created.", "Close it in exactly one place."),
	r(`negative WaitGroup counter`, "`Done` ran more times than `Add`.", "Prefer `wg.Go(func() { ... })`, which pairs them for you."),
	r(`stack overflow|goroutine stack exceeds`, "A function keeps calling itself without stopping.", "Check that the recursion has a base case and gets closer to it every time."),
	r(`all goroutines in bubble are blocked`, "Everything in this test is waiting and nothing can make progress.", "Look for a goroutine that never stops, or a channel nobody sends on."),
}

func match(rules []rule, msg string) (Tip, bool) {
	for _, r := range rules {
		m := r.re.FindStringSubmatchIndex(msg)
		if m == nil {
			continue
		}
		return Tip{
			Why: string(r.re.ExpandString(nil, braces(r.why), msg, m)),
			Fix: string(r.re.ExpandString(nil, braces(r.fix), msg, m)),
		}, true
	}
	return Tip{}, false
}

var group = regexp.MustCompile(`\$(\d)`)

// braces rewrites $1 to ${1} so text can follow a group directly.
func braces(s string) string { return group.ReplaceAllString(s, `$${${1}}`) }

// Compile explains a compiler or vet message.
func Compile(msg string) (Tip, bool) { return match(compile, strings.TrimSpace(msg)) }

// Runtime explains a panic, race or timeout found anywhere in the output.
func Runtime(output string) (Tip, bool) { return match(runtime, output) }
