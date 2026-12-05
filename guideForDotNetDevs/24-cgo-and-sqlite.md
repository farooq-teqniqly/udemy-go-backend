# 24 - cgo and native dependencies

## The C# starting point

In C# you add `Microsoft.Data.Sqlite`, restore, and run. The package "is built on top of
`SQLitePCLRaw`" and brings in `SQLitePCLRaw.bundle_e_sqlite3` by default, which "Provides a consistent
version of SQLite on all platforms"
([MS Learn: Custom SQLite versions](https://learn.microsoft.com/en-us/dotnet/standard/data/sqlite/custom-versions)).
The native SQLite builds arrive through NuGet
([SQLitePCL.raw](https://github.com/ericsink/SQLitePCL.raw)).

`github.com/mattn/go-sqlite3` is a **cgo** package: Go code that compiles
and calls C. "If you want to build your app using go-sqlite3, you need gcc"
([README](https://github.com/mattn/go-sqlite3/blob/v1.14.53/README.md)).

## The error

`sqlite3_example` on Windows with no C compiler:

```
2026/12/05 11:32:36 Binary was compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo to work. This is a stub
exit status 1
```

cgo "is disabled by default when cross-compiling as well as when the CC environment variable is unset
and the default C compiler (typically gcc or clang) cannot be found on the system PATH"
([cmd/cgo](https://pkg.go.dev/cmd/cgo)). Check with:

```powershell
go env CGO_ENABLED CC
```

## Why it builds and then fails at run time

With cgo disabled, "files that import "C" will not be built by the go tool"
([cmd/cgo](https://pkg.go.dev/cmd/cgo)). The library ships a second file for that case,
[`static_mock.go`](https://github.com/mattn/go-sqlite3/blob/v1.14.53/static_mock.go), selected by a
build constraint (roughly `#if`, applied to a whole file):

```go
//go:build !cgo

func init() { sql.Register("sqlite3", &SQLiteDriver{}) }

func (SQLiteDriver) Open(s string) (driver.Conn, error) { return nil, errorMsg }
```

(Abridged.) The stub keeps the package compilable and registers the same driver name, so the failure
moves to run time.

## Where the error surfaces

The blank import in `main.go` exists only to run that `init`. The spec calls this importing "solely for
its side-effects (initialization)"
([Import declarations](https://go.dev/ref/spec#Import_declarations)).

```go
import _ "github.com/mattn/go-sqlite3"

db, err := sql.Open("sqlite3", dbName) // succeeds, even with the stub
// ...
err = db.Ping()                        // the stub's error appears here
```

"Open may just validate its arguments without creating a connection to the database. To verify that
the data source name is valid, call DB.Ping" ([database/sql](https://pkg.go.dev/database/sql#Open)).
Don't read `sql.Open` as the equivalent of C#'s `connection.Open()` (**Unverified** C# comparison).

## Option A: install a C compiler

The Go wiki says that on Windows "you'll also need to first install a gcc compiler" and have it on
`PATH` ([Go wiki: cgo](https://go.dev/wiki/cgo)). One route is MSYS2, whose docs say "If you are
unsure, go with UCRT64" ([environments](https://www.msys2.org/docs/environments/),
[msys2.org](https://www.msys2.org/)).

Install MSYS2 with the installer from [msys2.org](https://www.msys2.org/), or with winget
([package manifest](https://github.com/microsoft/winget-pkgs/tree/master/manifests/m/MSYS2/MSYS2)):

```powershell
winget install -e --id MSYS2.MSYS2
```

In the **MSYS2 UCRT64** terminal:

```bash
pacman -S mingw-w64-ucrt-x86_64-gcc
```

Add `C:\msys64\ucrt64\bin` to your user `PATH`. `C:\msys64` is
[the default path](https://www.msys2.org/docs/installer/). These steps were run on Windows 11 on 2026-12-05 (winget, then `pacman -Syu` to update, then gcc
16.2.0), after which `sqlite3_example` connected. Open a new terminal (restart the IDE too), then:

```powershell
gcc --version
go env CGO_ENABLED   # expect 1
go run .
```

If `CGO_ENABLED` is still `0`, check that `gcc --version` works in that same terminal and that you are
not cross-compiling (`go env GOOS GOARCH`). Also look for an explicit setting: check `$env:CGO_ENABLED`; a value
saved with `go env -w` is removed with `go env -u CGO_ENABLED` ([cmd/go](https://pkg.go.dev/cmd/go)).
Setting `CGO_ENABLED=1` is not enough on its own: you must also "have a `gcc` compiler present within
your path" ([README](https://github.com/mattn/go-sqlite3/blob/v1.14.53/README.md)).

## Option B: a pure-Go driver

[`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) is "a sql/database driver using a
CGo-free port of the C SQLite3 library", and lists windows/amd64 as supported. The driver name differs:

```go
import _ "modernc.org/sqlite"

db, err := sql.Open("sqlite", dbName) // "sqlite", not "sqlite3"
```

The rest of the `database/sql` calls in `main.go` should stay as written (**Unverified**: the swap was
not compiled or run). Its docs also say your `go.mod`
should use the exact same `modernc.org/libc` version that the driver's `go.mod` uses.

## What cgo costs

- Every machine that builds the program with cgo, including CI, needs a C compiler.
- Cross-compiling needs a C cross-compiler: "you must specify a C cross-compiler for cgo to use"
  ([cmd/cgo](https://pkg.go.dev/cmd/cgo)).
- "Memory allocations made by C code are not known to Go's memory manager"
  ([Go blog: C? Go? Cgo!](https://go.dev/blog/cgo)). This matters when you write cgo yourself.

## Sources

- [cmd/cgo](https://pkg.go.dev/cmd/cgo)
- [cmd/go](https://pkg.go.dev/cmd/go)
- [Go spec: Import declarations](https://go.dev/ref/spec#Import_declarations)
- [database/sql](https://pkg.go.dev/database/sql)
- [Go wiki: cgo](https://go.dev/wiki/cgo)
- [Go blog: C? Go? Cgo!](https://go.dev/blog/cgo)
- [mattn/go-sqlite3 v1.14.53 README](https://github.com/mattn/go-sqlite3/blob/v1.14.53/README.md)
- [mattn/go-sqlite3 `static_mock.go`](https://github.com/mattn/go-sqlite3/blob/v1.14.53/static_mock.go)
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)
- [MSYS2](https://www.msys2.org/), [MSYS2 environments](https://www.msys2.org/docs/environments/) and
  [MSYS2 installer](https://www.msys2.org/docs/installer/)
- [winget MSYS2 manifest](https://github.com/microsoft/winget-pkgs/tree/master/manifests/m/MSYS2/MSYS2)
- [MS Learn: Custom SQLite versions](https://learn.microsoft.com/en-us/dotnet/standard/data/sqlite/custom-versions)
- [SQLitePCL.raw](https://github.com/ericsink/SQLitePCL.raw)
