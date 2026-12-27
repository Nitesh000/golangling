<div align="center">

```text
  _.-----._                 _                   _ _             
 (_ O   O _)     __ _  ___ | | __ _ _ __   __ _| (_)_ __   __ _ 
  |  (_)  |     / _` |/ _ \| |/ _` | '_ \ / _` | | | '_ \ / _` |
  |  |U|  |    | (_| | (_) | | (_| | | | | (_| | | | | | | (_| |
 o|       |o    \__, |\___/|_|\__,_|_| |_|\__, |_|_|_| |_|\__, |
  '._____.'     |___/                     |___/           |___/ 
```

### Learn Go by fixing small programs, in your own editor

[**Website**](https://nitesh000.github.io/golangling/) · [**Get started**](#get-started) · [**The course**](#the-course) · [**Contributing**](CONTRIBUTING.md)

[![CI](https://github.com/Nitesh000/golangling/actions/workflows/ci.yml/badge.svg)](https://github.com/Nitesh000/golangling/actions/workflows/ci.yml)
![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
![MIT licence](https://img.shields.io/badge/licence-MIT-5a3527)

</div>

Golangling is a set of small Go programs that are broken, unfinished or slow. You repair them in the editor you already use, and golangling checks your work every time you save. It starts at "what is a variable" and ends with a key-value store that survives failing machines, by way of the packages Go teams use at work.

![The golangling dashboard: chapters with progress bars on the left, details of the selected exercise on the right](assets/dashboard.png)

## Get started

You need [Go](https://go.dev/dl/) 1.26 or newer and Git. For 14 of the exercises, from chapter 18 on, you also need [Docker](https://docs.docker.com/get-started/get-docker/): they use a real Postgres, which golangling starts for you.

```sh
git clone https://github.com/Nitesh000/golangling.git
cd golangling
go run .
```

1. Press <kbd>c</kbd> to open your current exercise. The screen shows which file to edit.
2. Open that file in your editor, read the comment at the top, change the code and **save**.
3. When it turns green, press <kbd>n</kbd> for the next one. Stuck? <kbd>h</kbd> gives you a hint.

Your progress is saved on your computer, so you can stop whenever you like.

> [!NOTE]
> Your editor will underline errors in exercises you haven't reached yet. That is expected: broken code is what you're here to fix.

## When something fails

You see the line, what Go says, what that means and what to do about it:

```text
✗ Doesn't build yet: 1 problem to fix

exercises/01_basics/01_hello/hello.go:22:30
   21 │ func main() {
   22 │     fmt.Println("Hello, Gopher!)
      │                                 ▲
   23 │     fmt.println("Let's learn Go.")
  newline in string

  A string was opened with a quote but never closed on the same line.
  → Add the closing ". For text over several lines use backticks.

Stuck? go run . hint hello
```

Run `go run . check --raw` if you want to see exactly what the Go tools printed.

## Commands

The dashboard does everything, but each step is also a command. Leave out the exercise to use the current one, or name it by its id, its number or its path.

| Command | What it does |
|---|---|
| `go run .` | Open the dashboard |
| `go run . watch` | Open the current exercise and check it on every save |
| `go run . check [exercise]` | Check once. `--raw` shows Go's own output, `--all` checks everything you solved |
| `go run . hint [exercise]` | Show the next hint. `--all` shows all of them |
| `go run . solution [exercise]` | Show our solution |
| `go run . next` | Move on to the next unsolved exercise |
| `go run . goto <exercise>` | Jump to any exercise |
| `go run . open [exercise]` | Open the file in your editor |
| `go run . list [chapter]` | List the exercises and what you have solved |
| `go run . stats` | Show XP, rank, streak and progress per chapter |
| `go run . reset <exercise>` | Start an exercise over. Your version is backed up first |
| `go run . doctor` | Check that your setup works |
| `go run . db start` or `stop` | Start or stop the Postgres for the database exercises |

Tired of typing `go run .`? Run `go install .` once and use `golangling check` instead.

## Eight kinds of exercise

| Kind | Your job |
|---|---|
| **fix** | The program doesn't compile or gives the wrong answer. Repair it. |
| **complete** | Write the missing part until the tests pass. |
| **predict** | Say what the code prints *before* you run it. |
| **debug** | It compiles and looks right, but it isn't. Find out why. |
| **write tests** | We plant bugs in working code. Your tests have to catch every one. |
| **optimize** | It is correct but slow. Make it fast. |
| **refactor** | It works, but nobody wants to maintain it. Clean it up. |
| **project** | Combine what you learned into something you could really use. |

## The course

The chapters build on each other, so the best route is from top to bottom. You can jump anywhere if you know the basics.

<!-- course:begin -->
**210 exercises in 31 chapters.**

### Foundations

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 1 | [Basics](exercises/01_basics) | 7 | package main, var, short declaration, const, type conversion, fmt.Printf, scope |
| 2 | [Control flow](exercises/02_control_flow) | 5 | if, for, switch, break, loops |
| 3 | [Functions](exercises/03_functions) | 7 | parameters, multiple results, variadic parameters, function types, closures, defer, recursion |
| 4 | [Collections & text](exercises/04_collections) | 7 | slices, arrays vs slices, slice aliasing, maps, strings, slices.Sort, maps of slices |
| 5 | [Structs & pointers](exercises/05_structs_pointers) | 6 | pointers, struct types, methods, constructor functions, struct embedding, linked data |

### Core Go

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 6 | [Interfaces](exercises/06_interfaces) | 6 | interfaces, fmt.Stringer, any, nil interfaces, io.Reader, dependency injection |
| 7 | [Errors](exercises/07_errors) | 6 | error values, sentinel errors, custom error types, panic, shadowed err, error design |
| 8 | [Packages & modules](exercises/08_packages) | 3 | packages, import cycles, go.mod |
| 9 | [Generics & iterators](exercises/09_generics) | 5 | type parameters, several type parameters, generic types, iter.Seq, LRU cache |
| 10 | [Testing](exercises/10_testing) | 5 | testing.T, table-driven tests, fakes, t.Helper, fuzzing |
| 11 | [Standard library](exercises/11_stdlib) | 6 | encoding/json, json.Marshaler, time.Time, strings, log/slog, flag |
| 12 | [File I/O](exercises/12_file_io) | 14 | os.ReadFile, os.OpenFile, os.OpenFile flags, bufio.Writer, os.ReadDir, encoding/csv, bufio, ReadAt, atomic writes, io.Copy, go:embed, fstest.MapFS, path traversal, filepath.WalkDir |

### Advanced Go

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 13 | [Concurrency](exercises/13_concurrency) | 9 | goroutines, channels, deadlock, select, data races, context, worker pool, sync.Once, fan-out |

### Backend Go

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 14 | [HTTP services](exercises/14_http) | 5 | http.HandlerFunc, http.ServeMux, middleware, http.Client, REST |

### Popular packages

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 15 | [Everyday packages](exercises/15_toolbox) | 9 | stretchr/testify, google/go-cmp, google/uuid, shopspring/decimal, samber/lo, golang.org/x/sync/errgroup, golang.org/x/sync/singleflight, fsnotify/fsnotify, testify/mock |
| 16 | [CLIs, config & logging](exercises/16_cli_config) | 5 | spf13/cobra, spf13/viper, go-playground/validator, uber-go/zap, robfig/cron |
| 17 | [Web frameworks & auth](exercises/17_web_packages) | 6 | go-chi/chi, gin-gonic/gin, golang.org/x/crypto/bcrypt, golang-jwt/jwt, gin middleware, gorilla/websocket |
| 18 | [Databases & caching](exercises/18_databases) | 7 | database/sql, SQL injection, transactions, jmoiron/sqlx, GORM, redis/go-redis, schema migrations |
| 19 | [gRPC microservices](exercises/19_grpc) | 3 | google.golang.org/grpc, deadlines, interceptors |

### Deep Go

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 20 | [Tools of the trade](exercises/20_tooling) | 7 | go vet, cross-compilation, build constraints, testable examples, benchmarks, net/http/pprof, semantic versioning |
| 21 | [Networking](exercises/21_networking) | 11 | TCP and UDP, net.Listener, message framing, UDP, DNS, deadlines, Unix sockets, TLS, HTTP/2, event loop, connection pooling |
| 22 | [Database engineering](exercises/22_db_engineering) | 9 | indexes, connection pool, lost updates, optimistic locking, jackc/pgx, deadlocks, sqlc, golang-migrate, replication |
| 23 | [Advanced concurrency](exercises/23_advanced_concurrency) | 9 | sync.RWMutex, deadlocks, goroutine lifecycle, cancellation propagation, pipelines, backpressure, structured concurrency, Go memory model, lock-free programming |
| 24 | [Inside Go](exercises/24_internals) | 9 | escape analysis, iface and eface, defer order, reflect.Type and reflect.Value, unsafe.String, lexing and parsing, mark and sweep, channel internals, GMP model |
| 25 | [Performance](exercises/25_performance) | 4 | strings.Builder, memory layout, sync.Pool, lock contention |

### Industry expert

| | Chapter | Exercises | You'll meet |
|--:|---|--:|---|
| 26 | [Design patterns in Go](exercises/26_patterns) | 4 | functional options, repository pattern, decorator pattern, finite state machine |
| 27 | [Software architecture](exercises/27_architecture) | 6 | SOLID, domain-driven design, event-driven architecture, API versioning, backward compatibility, code review |
| 28 | [Production readiness](exercises/28_production) | 6 | graceful shutdown, exponential backoff, token bucket, circuit breaker, prometheus/client_golang, idempotency keys |
| 29 | [Ship it](exercises/29_delivery) | 8 | Docker, liveness and readiness, Kubernetes deployments, CI/CD, secrets management, OpenTelemetry, canary releases, disaster recovery |
| 30 | [Distributed systems](exercises/30_distributed) | 8 | consistent hashing, transactional outbox, at-least-once delivery, sagas, quorums, logical clocks, leader election, API gateway |
| 31 | [Capstone projects](exercises/31_capstones) | 8 | API design, write-ahead log, worker pool, reverse proxy, TCP servers, visibility timeouts, metrics, consensus |

<!-- course:end -->

### Packages you'll learn by using them

| For | Packages |
|---|---|
| Testing | [testify](https://github.com/stretchr/testify) with its mocks, [go-cmp](https://github.com/google/go-cmp) |
| Everyday tools | [uuid](https://github.com/google/uuid), [decimal](https://github.com/shopspring/decimal), [lo](https://github.com/samber/lo), [fsnotify](https://github.com/fsnotify/fsnotify) |
| Concurrency | [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup), [singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight), [x/time/rate](https://pkg.go.dev/golang.org/x/time/rate) |
| Command-line tools and config | [cobra](https://github.com/spf13/cobra), [viper](https://github.com/spf13/viper), [validator](https://github.com/go-playground/validator), [cron](https://github.com/robfig/cron) |
| Web | [chi](https://github.com/go-chi/chi), [gin](https://github.com/gin-gonic/gin), [gorilla/websocket](https://github.com/gorilla/websocket), [golang-jwt](https://github.com/golang-jwt/jwt), [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) |
| Data | `database/sql`, [sqlx](https://github.com/jmoiron/sqlx), [GORM](https://gorm.io), [go-redis](https://github.com/redis/go-redis), [pgx](https://github.com/jackc/pgx), [golang-migrate](https://github.com/golang-migrate/migrate), code in the style of [sqlc](https://sqlc.dev) |
| Services | [gRPC](https://grpc.io/docs/languages/go/), [zap](https://github.com/uber-go/zap), [Prometheus](https://github.com/prometheus/client_golang), [OpenTelemetry](https://opentelemetry.io/docs/languages/go/) |

Everything works offline once the packages are downloaded.

### Postgres in Docker

14 exercises on SQL use a real Postgres. When you reach the first one, golangling downloads it (about 125 MB) and starts it with the settings in [compose.yaml](compose.yaml). Its data is only kept in memory. `go run . db stop` removes the container.

- **The port 15432 is taken?** Set `GOLANGLING_DB_PORT` to another one.
- **You'd rather use your own Postgres?** Set `GOLANGLING_DB` to its address, like `postgres://user:password@localhost/test`. Each test creates a schema of its own there and deletes it afterwards.
- **No Docker?** Skip these exercises with `go run . goto <exercise>`. All others work without it.

## Where things are

```text
exercises/   the programs you edit, one folder each, with the tests in separate _test.go files
solutions/   our commented solutions, in the same layout
curriculum/  titles, hints and the original exercises that "reset" restores
internal/    the golangling program itself
```

Exercises never contain their answers. In VS Code the `solutions` and `curriculum` folders are hidden from the file list and from search, so you won't trip over an answer by accident. In other editors, just leave those two folders closed until you want them.

## Editor tips

- **VS Code:** install the recommended Go extension. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>B</kbd> (<kbd>⇧⌘B</kbd> on a Mac) checks the exercise you have open.
- **Any editor:** press <kbd>e</kbd> in the dashboard to open the current file. Golangling uses `GOLANGLING_EDITOR`, then `VISUAL` and `EDITOR`. For example: `export GOLANGLING_EDITOR=code`.
- **Side by side:** keep `go run . watch` in a terminal next to your editor.

## Getting new exercises

Commit your work, then pull:

```sh
git add exercises && git commit -m "My solutions so far"
git pull --no-rebase
```

Your progress file, `.golangling/progress.json`, isn't tracked by Git, so pulling never touches it.

## Contributing

New exercises, better hints and corrected mistakes are all welcome. [CONTRIBUTING.md](CONTRIBUTING.md) explains how an exercise is put together and how to check one.

## Thanks

To [Rustlings](https://github.com/rust-lang/rustlings), which showed how well this way of learning works, and to the authors of every package in the course. The code is available under the [MIT licence](LICENSE).
