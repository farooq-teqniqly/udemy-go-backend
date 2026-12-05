# 25 - `go.sum` and source control

## The C# starting point

NuGet's `packages.lock.json` is opt-in, for example through the `RestorePackagesWithLockFile`
property. Microsoft's advice on committing it depends on the project: check it in for an application
(an executable at the start of the dependency chain), but not for a library project that you do not
ship or a common code project that other projects depend on
([MS Learn: Locking dependencies](https://learn.microsoft.com/en-us/nuget/consume-packages/package-references-in-project-files#locking-dependencies)).

## The Go answer: commit it

"Include the go.mod and go.sum files in your repository with your code"
([Managing dependencies](https://go.dev/doc/modules/managing-dependencies)). "Both `go.mod` and
`go.sum` should be checked into version control"
([Go blog: Using Go Modules](https://go.dev/blog/using-go-modules)).

## What is in it

From `sqlite3_example`:

```
github.com/mattn/go-sqlite3 v1.14.53 h1:mnTM0owzUMrKuLo+0w51NUiB0ir2Fo7kFXlPt/l3BGs=
github.com/mattn/go-sqlite3 v1.14.53/go.mod h1:6JTjA44L93a0QCyJef5YvlPoKXntQPjzWv5gtm9sB6w=
```

Each line is a module path, a version and a hash. A version ending in `/go.mod` means the hash covers
only that version's `go.mod` file; otherwise it covers the module's files
([Modules reference: go.sum files](https://go.dev/ref/mod#go-sum-files)).

## How it is checked

- If a downloaded module's hash does not match `go.sum`, "the `go` command reports a security error
  and deletes the downloaded file"
  ([Modules reference: Authenticating modules](https://go.dev/ref/mod#authenticating)).
- If a hash is missing, the `go` command may verify it against the checksum database, by default
  `sum.golang.org`, and then add it to `go.sum`
  ([Authenticating modules](https://go.dev/ref/mod#authenticating),
  [Checksum database](https://go.dev/ref/mod#checksum-database)).
- That database check is skipped for modules matched by `GOPRIVATE` or `GONOSUMDB`, or when
  `GOSUMDB=off` ([Authenticating modules](https://go.dev/ref/mod#authenticating)).

## It is not a lock file

"No, `go.sum` is not a lock file. The `go.mod` files in a build provide enough information for 100%
reproducible builds" ([Go wiki: Modules](https://go.dev/wiki/Modules)).

Versions are chosen from the `go.mod` requirements by minimal version selection, which takes the
highest *required* version of each module. "Unlike other dependency management systems, the build list
is not saved in a 'lock' file"
([Modules reference: Minimal version selection](https://go.dev/ref/mod#minimal-version-selection)).

| Job | .NET | Go |
|---|---|---|
| Declare dependencies | `PackageReference` | `go.mod` |
| Pin what gets resolved | `packages.lock.json` (opt-in) | `go.mod` plus minimal version selection |
| Check downloaded content | `packages.lock.json` content hashes ([NU1403](https://learn.microsoft.com/en-us/nuget/reference/errors-and-warnings/nu1403)) | `go.sum` |

`go.sum` can list versions the build no longer needs; `go mod tidy` removes unnecessary lines
([Modules reference: go.sum files](https://go.dev/ref/mod#go-sum-files)).

The Go spec does not define modules or `go.sum`; the `go` command's documentation does.

## Sources

- [Managing dependencies](https://go.dev/doc/modules/managing-dependencies)
- [Go blog: Using Go Modules](https://go.dev/blog/using-go-modules)
- [Go Modules Reference](https://go.dev/ref/mod)
- [Go wiki: Modules](https://go.dev/wiki/Modules)
- [Go spec](https://go.dev/ref/spec)
- [MS Learn: PackageReference, locking dependencies](https://learn.microsoft.com/en-us/nuget/consume-packages/package-references-in-project-files#locking-dependencies)
- [MS Learn: NU1403](https://learn.microsoft.com/en-us/nuget/reference/errors-and-warnings/nu1403)
