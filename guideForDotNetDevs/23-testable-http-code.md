# 23 - Making HTTP code testable

## The C# habit

- Inject `HttpClient`: "A typed client accepts an `HttpClient` parameter in its constructor"
  ([IHttpClientFactory](https://learn.microsoft.com/en-us/dotnet/core/extensions/httpclient-factory)).
- Fake the network by mocking `HttpMessageHandler`; a Microsoft Learn
  [OData example](https://learn.microsoft.com/en-us/odata/client/using-extensions) does it with Moq.
- Parameterize xUnit tests: "[Theory] represents a suite of tests that execute the same code but
  have different input arguments."
  ([xUnit tutorial](https://learn.microsoft.com/en-us/dotnet/core/testing/unit-testing-csharp-with-xunit))
- Put an `IDownloader` interface in front for mocking, and assert with a library such as
  FluentAssertions. **Unverified** as common practice; no source checked.

## The Go equivalent

Pass dependencies as parameters, and test through a real `*http.Client` against a test server. The
signature of `download` in `concurrent_downloader`:

```go
func download(ctx context.Context, client *http.Client, url sourceURL, dir targetDir) (DownloadResult, error)
```

- **Context first.** "Most functions that use a Context should accept it as their first parameter"
  ([Code Review Comments](https://go.dev/wiki/CodeReviewComments)).
- **Inject the client.** `http.Get` uses `DefaultClient`: "DefaultClient is the default Client and
  is used by Get, Head, and Post." For `Client.Timeout`, "A Timeout of zero means no timeout."
  ([net/http](https://pkg.go.dev/net/http))
- **Skip the mocking interface.** "Do not define interfaces on the implementor side of an API “for
  mocking”; instead, design the API so that it can be tested using the public API of the real
  implementation." If you need an interface, "Go interfaces generally belong in the package that
  uses values of the interface type"
  ([Code Review Comments](https://go.dev/wiki/CodeReviewComments)).

## A test

Go 1.27 added `httptest.NewTestServer`: "The new NewTestServer function creates a Server configured
to use an in-memory fake network suitable for use with the testing/synctest package."
([Go 1.27 release notes](https://go.dev/doc/go1.27)) Its client "will direct HTTP and HTTPS
requests, regardless of destination address or hostname, to the server", so `example.com` below never
leaves the process. The server also registers a cleanup to shut itself down
([httptest](https://pkg.go.dev/net/http/httptest#Server)).

```go
func TestDownloadNotFound(t *testing.T) {
	srv := httptest.NewTestServer(t, http.NotFoundHandler())
	dir := t.TempDir()

	_, err := download(t.Context(), srv.Client(), "http://example.com/a.jpg", targetDir(dir))

	if err == nil {
		t.Fatal("download() error = nil, want a 404 error")
	}

	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("download() left %d files, want 0", len(entries))
	}
}
```

| C# | Go |
|---|---|
| fake `HttpMessageHandler` | `httptest` server, or a fake `http.RoundTripper` |
| temp folder fixture (**Unverified**) | `t.TempDir()`: "automatically removed when the test and all its subtests complete" |
| `[Theory]` / `[InlineData]` | table of cases plus `t.Run` |
| `CancellationToken` in tests (**Unverified**) | `t.Context()` |
| FluentAssertions (**Unverified**) | plain `if` plus `t.Errorf` |

Sources: [testing](https://pkg.go.dev/testing),
[TableDrivenTests](https://go.dev/wiki/TableDrivenTests). On assertions, Google's guide says "Do
not create “assertion libraries” as helpers for testing."
([decisions](https://google.github.io/styleguide/go/decisions))

## Keep `main` thin

`os.Exit`: "The program terminates immediately; deferred functions are not run."
([os](https://pkg.go.dev/os#Exit)) `log.Fatal` calls it
([log](https://pkg.go.dev/log#Fatal)). So put the work in a function that takes its inputs and
returns an error, and exit only in `main`. Return results from functions rather than only logging
them, so a test has something to inspect.

## Trap: file names from URLs

`filepath.Base` "returns the last element of path"
([path/filepath](https://pkg.go.dev/path/filepath#Base)); it knows nothing about URLs. In a local
test on Windows, `.../a.jpg?next=/p/evil.txt` gave `evil.txt`. Parsing the URL and using
`path.Base(u.Path)` fixes that, but a decoded path can contain `..\`, so validate the name with
[`filepath.Localize`](https://pkg.go.dev/path/filepath#Localize).

## Sources

- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Google Go Style Guide: decisions](https://google.github.io/styleguide/go/decisions)
- [pkg.go.dev: net/http](https://pkg.go.dev/net/http)
- [pkg.go.dev: net/http/httptest](https://pkg.go.dev/net/http/httptest)
- [pkg.go.dev: testing](https://pkg.go.dev/testing)
- [Go wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests)
- [Go 1.27 release notes](https://go.dev/doc/go1.27)
- [pkg.go.dev: os.Exit](https://pkg.go.dev/os#Exit)
- [pkg.go.dev: log.Fatal](https://pkg.go.dev/log#Fatal)
- [pkg.go.dev: path/filepath](https://pkg.go.dev/path/filepath)
- [MS Learn: Use the IHttpClientFactory](https://learn.microsoft.com/en-us/dotnet/core/extensions/httpclient-factory)
- [MS Learn: Use Extensions in OData Client](https://learn.microsoft.com/en-us/odata/client/using-extensions)
- [MS Learn: Unit testing C# with dotnet test and xUnit](https://learn.microsoft.com/en-us/dotnet/core/testing/unit-testing-csharp-with-xunit)
