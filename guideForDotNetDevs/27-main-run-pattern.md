# 27 - `main` and `run`: exiting without skipping cleanup

## The C# habit

`using` and `finally` handle cleanup, and `Main` returns normally. `Environment.Exit` bypasses that:
"If Exit is called from a try or catch block, the code in any finally block does not execute."
([Environment.Exit](https://learn.microsoft.com/en-us/dotnet/api/system.environment.exit))

## The trap in Go

```go
db, err := sql.Open("sqlite3", dbName)
// ...
defer db.Close()

if err := db.Ping(); err != nil {
	log.Fatal(err) // db.Close never runs
}
```

`log.Fatal` "is equivalent to Print followed by a call to os.Exit(1)"
([log](https://pkg.go.dev/log#Fatal)), and for `os.Exit`, "The program terminates immediately;
deferred functions are not run." ([os](https://pkg.go.dev/os#Exit))

## The pattern

Do the work in `run`, return errors, and exit only in `main`:

```go
func main() {
	if err := run(); err != nil {
		log.Fatal(err) // run has returned, so its defers have run
	}
}

func run() (err error) {
	db, err := sql.Open("sqlite3", "sqlite3example.db")
	if err != nil {
		return err
	}

	defer func() {
		closeErr := db.Close()
		if closeErr != nil {
			err = errors.Join(err, closeErr)
			return
		}

		log.Println("db closed")
	}()

	if err := db.Ping(); err != nil {
		return err
	}

	return createUsersTable(db)
}
```

## Why it works

- Deferred functions "are invoked immediately before the surrounding function returns, in the
  reverse order they were deferred." ([Go spec, Defer statements](https://go.dev/ref/spec#Defer_statements))
  So they finish before `main` receives the error.
- `run` names its result `err` so the deferred literal can change it: "the deferred function may
  access and modify the result parameters before they are returned."
  ([Go spec, Defer statements](https://go.dev/ref/spec#Defer_statements))
- `return createUsersTable(db)` still reaches the literal: 'A "return" statement that specifies
  results sets the result parameters before any deferred functions are executed.'
  ([Go spec, Return statements](https://go.dev/ref/spec#Return_statements))
- `errors.Join` keeps both the original error and the close error: "Any nil error values are
  discarded. Join returns nil if every value in errs is nil." ([errors](https://pkg.go.dev/errors#Join))

## What Google's style guide says

For initialization errors such as bad flags and configuration, errors "should be propagated upward
to main, which should call log.Exit"
([best practices](https://google.github.io/styleguide/go/best-practices)). `log.Exit` is not in the
standard library `log` package, and the guide notes that it "calls os.Exit and any deferred functions
will not be run." ([decisions](https://google.github.io/styleguide/go/decisions))

**Unverified:** the `run` function name as a documented convention. Neither style guide page above
was found to prescribe it, or to restrict `log.Fatal` to `main`.

Related: [22 - cleanup on failure](22-cleanup-on-failure.md),
[23 - testable HTTP code](23-testable-http-code.md).

## Sources

- [Go spec: Defer statements](https://go.dev/ref/spec#Defer_statements)
- [Go spec: Return statements](https://go.dev/ref/spec#Return_statements)
- [pkg.go.dev: log.Fatal](https://pkg.go.dev/log#Fatal)
- [pkg.go.dev: os.Exit](https://pkg.go.dev/os#Exit)
- [pkg.go.dev: errors.Join](https://pkg.go.dev/errors#Join)
- [Google Go Style Guide: best practices](https://google.github.io/styleguide/go/best-practices)
- [Google Go Style Guide: decisions](https://google.github.io/styleguide/go/decisions)
- [MS Learn: Environment.Exit](https://learn.microsoft.com/en-us/dotnet/api/system.environment.exit)
