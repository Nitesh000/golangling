# Contributing

Thank you for helping! Small corrections are as welcome as new exercises.

## How an exercise is put together

An exercise called `slices1` in chapter `04_collections` consists of:

| File | Purpose |
|---|---|
| `exercises/04_collections/01_slices1/slices1.go` | What the learner edits. The comment at the top explains the task. |
| `exercises/04_collections/01_slices1/slices1_test.go` | The tests, which the learner doesn't edit. |
| `solutions/04_collections/01_slices1/` | The commented solution, with a copy of the same tests. |
| `curriculum/04_collections.toml` | Title, kind, difficulty, concepts, links and hints. |

The quickest way to add one is to copy an exercise of the same kind and change it. `mode` in the TOML file decides how it is checked:

- `run` runs the program and compares its output with `expect`.
- `test` runs the tests.
- `mutate` is for "write tests" exercises: the learner's tests have to pass on the real code and fail on every planted bug.

## What makes a good exercise

- It teaches one idea, and it only needs what earlier chapters explained.
- Its failure messages tell the learner what was expected and what happened.
- The exercise file never gives the answer away. Hints go from a nudge to nearly the solution.
- It needs no network and no C compiler.
- It needs Docker only if it is about SQL. Then set `database = true` in the TOML file and call `pgtest.Open(t)` in the test, which gives you an empty Postgres database.

## Before you open a pull request

```sh
go run . dev snapshot        # stores the originals and updates the course table in the README
go run . dev verify slices1  # exercises matching "slices1" start unsolved, and their solutions pass
go vet . ./internal/...
go test ./internal/...
```

`dev snapshot` stores the exercises as they are on disk, so make sure they are **unsolved** first. `dev verify` without a filter checks the whole course, and needs Docker for the exercises with a database.

## The website

The website is generated from the same files:

```sh
go run . dev site _site
```

The templates are in `internal/site/templates`. GitHub Actions publishes the site on every push to the default branch.
