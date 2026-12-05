# 22 - Deleting a partial file when a function fails

## The C# habit

Create a file, and delete it only if something throws:

```csharp
var file = File.Create(path);
try
{
    using (file)
    {
        // download into file
    }
}
catch
{
    File.Delete(path);
    throw;
}
```

## The Go equivalent

Go has no `catch`. Use a deferred function literal that inspects a **named** error result:

```go
func download(path string) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err // nothing was created, so no cleanup is registered
	}

	defer func() {
		err = errors.Join(err, file.Close()) // close first
		if err != nil {
			err = errors.Join(err, os.Remove(path)) // "=", not ":="
		}
	}()

	return errors.New("download failed with status 404 Not Found")
}
```

## Why it works

- A deferred literal can see and change the result. The spec: "if the deferred function is a
  function literal and the surrounding function has named result parameters that are in scope within
  the literal, the deferred function may access and modify the result parameters before they are
  returned." ([Go spec, Defer statements](https://go.dev/ref/spec#Defer_statements))
- It sees whatever the `return` returned, even a different variable: 'A "return" statement that
  specifies results sets the result parameters before any deferred functions are executed.'
  ([Go spec, Return statements](https://go.dev/ref/spec#Return_statements))
- Every later failure path is covered, as long as it returns a non-nil error. A non-200 HTTP status
  must be turned into an error by your code: "A non-2xx status
  code doesn't cause an error." ([pkg.go.dev/net/http#Client.Do](https://pkg.go.dev/net/http#Client.Do))

## Traps for .NET developers

**Order of defers.** Deferred functions run "in the reverse order they were deferred"
([Go spec](https://go.dev/ref/spec#Defer_statements)). If you split close and remove into two
`defer` statements, register the remove one *first* so that it runs *last*.

**Close before remove on Windows.** Go's `syscall.Open` on Windows sets the share mode to
`FILE_SHARE_READ | FILE_SHARE_WRITE`, without `FILE_SHARE_DELETE`
([source](https://github.com/golang/go/blob/master/src/syscall/syscall_windows.go)). Windows'
`DeleteFile` "fails if an application attempts to delete a file that has other handles open for
normal I/O or as a memory-mapped file"
([MS Learn](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-deletefilew)).
Removing a file still open from `os.Create` failed in a local test (go1.27.3, windows/amd64).
**Unverified:** the `os` package documentation was not found to state this.

**Shadowing.** Inside the literal, `err := os.Remove(path)` declares a *new* variable: "An identifier
declared in a block may be redeclared in an inner block."
([Go spec, Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)). Assigning to it
does not change the function's result. If nothing reads the new variable,
go1.27.3 rejects it (`declared and not used: err`); if something does, such as a log call, it compiles.

**`errors.Join` discards nils.** "Join returns nil if every value in errs is nil."
([pkg.go.dev/errors#Join](https://pkg.go.dev/errors#Join)) So joining `file.Close()` and
`os.Remove(path)` into `err` is safe when they succeed.

**Panics.** In a local test (go1.27.3, windows/amd64), a panic reached the deferred literal with
`err` still `nil`, so the `err != nil` check left the file behind.

## Sources

- [Go spec: Defer statements](https://go.dev/ref/spec#Defer_statements)
- [Go spec: Return statements](https://go.dev/ref/spec#Return_statements)
- [Go spec: Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)
- [Go blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [pkg.go.dev: os.Remove](https://pkg.go.dev/os#Remove)
- [pkg.go.dev: errors.Join](https://pkg.go.dev/errors#Join)
- [pkg.go.dev: net/http.Client.Do](https://pkg.go.dev/net/http#Client.Do)
- [Go source: syscall_windows.go](https://github.com/golang/go/blob/master/src/syscall/syscall_windows.go)
- [MS Learn: DeleteFileW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-deletefilew)
- [MS Learn: exception-handling statements](https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/exception-handling-statements)
- [MS Learn: File.Delete](https://learn.microsoft.com/en-us/dotnet/api/system.io.file.delete)
