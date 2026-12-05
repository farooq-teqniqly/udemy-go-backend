# 28 - Querying multiple rows

## The C# habit

Loop over a `DataReader` with `while (reader.Read())`, and close it: "Always call the `Close` method
when you have finished using the `DataReader` object."
([MS Learn](https://learn.microsoft.com/en-us/dotnet/framework/data/adonet/retrieving-data-using-a-datareader))

## The Go equivalent

From `sqlite3_example`:

```go
func getUsersCreatedInLast24Hours(db *sql.DB) (users []userDTO, err error) {
	const stmt = `
		SELECT id, name, email, created_at FROM users
		WHERE created_at >= datetime('now', '-24 hours')
		ORDER BY created_at, id`

	rows, err := db.Query(stmt)
	if err != nil {
		return nil, err
	}

	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			users, err = nil, errors.Join(err, closeErr)
		}
	}()

	for rows.Next() {
		var dto userDTO
		if err := rows.Scan(&dto.id, &dto.name, &dto.email, &dto.createdAt); err != nil {
			return nil, err
		}
		users = append(users, dto)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
```

## Traps for .NET developers

**Check `rows.Err` after the loop.** `Next` "returns true on success, or false if there is no next
result row or an error happened while preparing it. [Rows.Err] should be consulted to distinguish
between the two cases." ([database/sql](https://pkg.go.dev/database/sql#Rows.Next)) Without the
check, a partial result can look complete.

**Still defer `Close`.** A full loop closes the rows, but an early `return` doesn't finish the loop.
"Looping all the way through the rows also closes it implicitly," but "it is better to use `defer` to
make sure `rows` is closed no matter what."
([Querying for data](https://go.dev/doc/database/querying))

**No rows is not an error here.** In a local test, an empty result returned a `nil` slice and a `nil`
error. `len` and `range` work on a `nil` slice
([Go spec, Length and capacity](https://go.dev/ref/spec#Length_and_capacity),
[For range](https://go.dev/ref/spec#For_range)). **Unverified:** those two spec sections were not
re-fetched for this doc.

## `[]userDTO` or `[]*userDTO`?

Both work. For a small struct that is only read, values are a reasonable default: "Don't pass
pointers as function arguments just to save a few bytes." The same section adds that this "does not
apply to large structs, or even small structs that might grow."
([Code Review Comments, Pass Values](https://go.dev/wiki/CodeReviewComments#pass-values)) That advice
is about arguments; applying it to slice elements is a judgment, and no rule for slices of results
was found (**Unverified**). `userDTO` was 64 bytes in a local test (windows/amd64).

With values, the range variable is a copy of the element
([Go spec, For range](https://go.dev/ref/spec#For_range)), so mutate through the index:

```go
for _, u := range users {
	u.name = "x" // changes the copy only
}

for i := range users {
	users[i].name = "x" // changes the element
}
```

A pointer such as `&users[0]` can go stale: when capacity runs out, "`append` allocates a new,
sufficiently large underlying array"
([Go spec, append](https://go.dev/ref/spec#Appending_and_copying_slices)).

Prefer `[]*userDTO` when elements are shared and mutated, the struct is large, or its methods have
pointer receivers and values must not be copied.

## Date filters in SQLite

- "SQLite does not have a storage class set aside for storing dates and/or times."
  ([datatypes](https://www.sqlite.org/datatype3.html)) Here `created_at` holds text, and text
  comparison defaults to `BINARY`, which "Compares string data using memcmp()".
- `CURRENT_TIMESTAMP` is "a text representation of the current UTC date and/or time", formatted
  "YYYY-MM-DD HH:MM:SS". ([CREATE TABLE](https://www.sqlite.org/lang_createtable.html))
- `datetime()` returns that same format, and for `'now'`, UTC is used
  ([date functions](https://www.sqlite.org/lang_datefunc.html)). So both sides of `>=` match.

**Passing a `time.Time` as the cutoff is risky.** go-sqlite3 v1.14.53 formats it with
`SQLiteTimestampFormats[0]`, `"2006-01-02 15:04:05.999999999-07:00"`, keeping its time zone
([source](https://github.com/mattn/go-sqlite3/blob/v1.14.53/sqlite3.go)). In a local test,
`time.Now()` was bound as `2026-12-05 13:34:40.3450882-08:00`, while the stored values are UTC. A
text comparison between the two ignores the offset. If you do pass a `time.Time`, converting it with
`.UTC()` removes the offset in hours; the formats still differ by the fraction and `+00:00` suffix.

## Sources

- [pkg.go.dev: database/sql Rows](https://pkg.go.dev/database/sql#Rows)
- [Go: Querying for data](https://go.dev/doc/database/querying)
- [Go spec](https://go.dev/ref/spec)
- [SQLite: Datatypes](https://www.sqlite.org/datatype3.html)
- [SQLite: CREATE TABLE](https://www.sqlite.org/lang_createtable.html)
- [SQLite: Date and time functions](https://www.sqlite.org/lang_datefunc.html)
- [go-sqlite3 v1.14.53 source](https://github.com/mattn/go-sqlite3/blob/v1.14.53/sqlite3.go)
- [MS Learn: Retrieve data using a DataReader](https://learn.microsoft.com/en-us/dotnet/framework/data/adonet/retrieving-data-using-a-datareader)
