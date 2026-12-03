# 20 - Required flags and writing to stderr

**C#:** with System.CommandLine you set `Required = true` on an option: "When an option is required and its
parent command is invoked without it, an error results"
(<https://learn.microsoft.com/en-us/dotnet/api/system.commandline.option.required>). By hand, you write to
`Console.Error`.

**Go:** the standard `flag` package documents no "required" setting (<https://pkg.go.dev/flag>). You check
the values after `flag.Parse()` and write the error to `os.Stderr` yourself. Example based on `flagExample`:

```go
flag.Parse()

if strings.TrimSpace(*inputFile) == "" || strings.TrimSpace(*outputFile) == "" {
	fmt.Fprintln(os.Stderr, "Error: Please provide input AND output files.")
	fmt.Fprintln(os.Stderr, "Tip: Use --help for usage information.")
	os.Exit(2)
}
```

## 1. `Fprint*` takes the destination

`fmt.Println` writes to standard output. `Fprint`, `Fprintln` and `Fprintf` take an `io.Writer` first;
`Fprint` "formats using the default formats for its operands and writes to w"
(<https://pkg.go.dev/fmt#Fprint>). `os.Stderr` is an open `*os.File` for standard error
(<https://pkg.go.dev/os#pkg-variables>), so it can be that writer. `Console.Error.WriteLine(x)` becomes
`fmt.Fprintln(os.Stderr, x)`.

## 2. Printing the usage text too

`flag.PrintDefaults()` "prints, to standard error unless configured otherwise, a usage message showing the
default settings of all defined command-line flags" (<https://pkg.go.dev/flag#PrintDefaults>). `flag.Usage`
is a function variable that prints a header and calls `PrintDefaults`, and it "may be changed to point to a
custom function" (<https://pkg.go.dev/flag#pkg-variables>).

```go
fmt.Fprintln(os.Stderr, "Error: Please provide input AND output files.")
flag.Usage()
os.Exit(2)
```

A custom usage function can write to `flag.CommandLine.Output()`, which returns "the destination for usage
and error messages" and is `os.Stderr` unless changed (<https://pkg.go.dev/flag#FlagSet.Output>):

```go
flag.Usage = func() {
	w := flag.CommandLine.Output()
	fmt.Fprintf(w, "Usage: %s [options]\n", app)
	flag.PrintDefaults()
}
```

Assign it before `flag.Parse()`, because `flag` also calls it "when an error occurs while parsing flags".

`PrintDefaults` visits flags through `VisitAll`, which goes "in lexicographical order"
(<https://pkg.go.dev/flag#VisitAll>,
<https://github.com/golang/go/blob/release-branch.go1.27/src/flag/flag.go>). A hand-written loop over a map
such as `usages` has no fixed order: "The iteration order over maps is not specified"
(<https://go.dev/ref/spec#For_range>).

### The "unhandled error" warning

`Fprintln` returns `(n int, err error)`: "the number of bytes written and any write error encountered"
(<https://pkg.go.dev/fmt#Fprintln>). `Console.Error` is a `TextWriter`
(<https://learn.microsoft.com/en-us/dotnet/api/system.console.error>); its `WriteLine` returns nothing and can throw `IOException`
(<https://learn.microsoft.com/en-us/dotnet/api/system.io.textwriter.writeline>).

- GoLand's "Unhandled error" inspection reports calls that do not handle an `error` result. Its default
  exclusions include `fmt.Print`, `Printf` and `Println`, but no `Fprint*`
  (<https://www.jetbrains.com/help/inspectopedia/GoUnhandledErrorResult.html>).
- The `errcheck` linter's default exclusions do include `fmt.Fprintln(os.Stderr)`
  (<https://github.com/kisielk/errcheck/blob/master/errcheck/excludes.go>).
- Go's own `pack` command calls `fmt.Fprintln(os.Stderr, usageMessage)` unchecked, then `os.Exit(2)`
  (<https://github.com/golang/go/blob/master/src/cmd/pack/pack.go>).
- The written guidance is stricter: "If a function returns an error, check it"
  (<https://go.dev/wiki/CodeReviewComments#handle-errors>). Google's guide says that in the rare case where
  discarding is appropriate, "an accompanying comment should explain why this is safe"
  (<https://google.github.io/styleguide/go/decisions#handle-errors>).

To suppress one statement in GoLand, put `//noinspection GoUnhandledErrorResult` above it
(<https://www.jetbrains.com/help/inspectopedia/GoUnhandledErrorResult.html>).

## 3. Exit codes

- `os.Exit`: "Conventionally, code zero indicates success, non-zero an error." Deferred functions do not run
  (<https://pkg.go.dev/os#Exit>).
- The default `flag.CommandLine` uses `ExitOnError`: "Call os.Exit(2) or for -h/-help Exit(0)"
  (<https://pkg.go.dev/flag#ErrorHandling>, <https://pkg.go.dev/flag#pkg-variables>). Using 2 for your own missing-flag error matches that.

## 4. The `log` shortcut

The standard logger "writes to standard error and prints the date and time of each logged message", and
`log.Fatal` calls `os.Exit(1)` after writing (<https://pkg.go.dev/log>).

```go
log.SetFlags(0) // drop the date and time
log.Fatal("Error: Please provide input AND output files.")
```

`SetFlags` controls those prefixes (<https://pkg.go.dev/log#SetFlags>). The built-in `println` also writes to
standard error, but "is not guaranteed to stay in the language" (<https://pkg.go.dev/builtin#println>).

## 5. Compared with System.CommandLine

System.CommandLine records a missing required option with no default value as an error
(<https://github.com/dotnet/command-line-api/blob/main/src/System.CommandLine/Parsing/CommandResult.cs>). When
you call `Invoke`, parse errors give a non-zero exit code and "are printed to the standard error"
(<https://learn.microsoft.com/en-us/dotnet/standard/commandline/how-to-parse-and-invoke#parse-errors>). In
Go's `flag`, that check and message are your code.

**Unverified:** that Effective Go, Code Review Comments or `os.Exit` state a general rule that CLI error
messages must go to stderr or that usage errors must exit 2 (no such rule was found); the exact text
System.CommandLine prints for a missing required option; that any of the style guides above makes an explicit
exception for `fmt` writes to stderr (none was found).

## Sources

- `flag` package: <https://pkg.go.dev/flag>
- `flag` source (Go 1.27): <https://github.com/golang/go/blob/release-branch.go1.27/src/flag/flag.go>
- `fmt.Fprint`: <https://pkg.go.dev/fmt#Fprint>
- `fmt.Fprintln`: <https://pkg.go.dev/fmt#Fprintln>
- `os` variables and `os.Exit`: <https://pkg.go.dev/os>
- `log` package: <https://pkg.go.dev/log>
- `builtin.println`: <https://pkg.go.dev/builtin#println>
- JetBrains, Unhandled error inspection: <https://www.jetbrains.com/help/inspectopedia/GoUnhandledErrorResult.html>
- `errcheck` default exclusions: <https://github.com/kisielk/errcheck/blob/master/errcheck/excludes.go>
- `cmd/pack` source: <https://github.com/golang/go/blob/master/src/cmd/pack/pack.go>
- Go Code Review Comments, Handle Errors: <https://go.dev/wiki/CodeReviewComments#handle-errors>
- Google Go Style Decisions, Handle errors: <https://google.github.io/styleguide/go/decisions#handle-errors>
- MS Learn, `Console.Error`: <https://learn.microsoft.com/en-us/dotnet/api/system.console.error>
- MS Learn, `TextWriter.WriteLine`: <https://learn.microsoft.com/en-us/dotnet/api/system.io.textwriter.writeline>
- Go spec, For statements with range clause: <https://go.dev/ref/spec#For_range>
- MS Learn, `Option.Required`: <https://learn.microsoft.com/en-us/dotnet/api/system.commandline.option.required>
- MS Learn, parse errors: <https://learn.microsoft.com/en-us/dotnet/standard/commandline/how-to-parse-and-invoke#parse-errors>
- System.CommandLine source, `CommandResult.cs`: <https://github.com/dotnet/command-line-api/blob/main/src/System.CommandLine/Parsing/CommandResult.cs>

Fact-checked 2026-12-02 against the pages above, fetched directly. The Go behavior was compiled and run with
Go 1.27.3; the C# side was not run.
