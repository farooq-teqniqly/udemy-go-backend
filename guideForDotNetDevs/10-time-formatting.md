# 10 - Time formatting layouts

**C#:** format strings are letter tokens — `"yyyy-MM-dd"`, `"HH:mm:ss"` — each letter is a
case-sensitive placeholder defined by the format-string spec. Tokens don't have to be a real date;
`y`, `M`, `d` are just symbols.

**Go:** `time.Format`/`time.Parse` take a *layout string* built from one specific reference
instant:

```
Mon Jan 2 15:04:05 MST 2006
```

This is not an example you can substitute — it's the only reference value the formatter
recognizes. `Format`/`Parse` scan the layout for its literal substrings (`"2006"`, `"01"`, `"02"`,
`"15"`, `"04"`, `"05"`, `"MST"`, `"Mon"`, `"Jan"`, etc.) and swap each for the real value in that
slot. Any other date or number in a layout string is just literal text, not a placeholder.

```go
joinedAt.Format("2006-01-02")          // "2025-11-17"
joinedAt.Format("Jan 2, 2006 3:04 PM") // "Nov 17, 2025 12:00 AM"
```

## The mnemonic

The reference instant's fields read as `1 2 3 4 5 6 -7` in order: month=1 (`01`), day=2 (`02`),
hour=3 as `15` (3 PM in 24h), minute=4 (`04`), second=5 (`05`), year=06 (`06` or `2006`), timezone
offset=-7 (`MST` / `-0700`). Written as a timestamp it's `01/02 03:04:05PM '06 -0700`.

## Predefined layouts: RFC3339

**C#:** `createdAt.ToString("o")` uses a built-in round-trip format that "complies with ISO 8601",
with seven fractional-second digits.

**Go:** pass a layout constant from the `time` package:

```go
log.Println(user.createdAt.Format(time.RFC3339))     // 2026-12-05T14:30:45Z
log.Println(user.createdAt.Format(time.RFC3339Nano)) // keeps any fractional seconds
```

- `RFC3339` is `"2006-01-02T15:04:05Z07:00"`, an ordinary layout string with no fractional seconds.
- `Z07:00` prints `Z` for UTC and `±hh:mm` otherwise: "Replacing the sign in the format with a Z
  triggers the ISO 8601 behavior of printing Z instead of an offset for the UTC zone."
- "The RFC3339Nano format removes trailing zeros from the seconds field and thus may not sort
  correctly once formatted."

### `%+v` does not format unexported time fields

`userDTO.createdAt` is unexported, so `log.Printf("%+v", user)` shows the internals of `time.Time`
instead of a date: "When printing a struct, fmt cannot and therefore does not invoke formatting
methods such as Error or String on unexported fields." Format the field explicitly:

```go
log.Printf("user created: id=%d createdAt=%s", user.id, user.createdAt.Format(time.RFC3339))
```

## Source

Go's `time` package docs, "Reference time" (`pkg.go.dev/time#pkg-constants`): "The reference time
used in these layouts is the specific time... Jan 2 15:04:05 2006 UTC-7... Only these values are
recognized" when building a layout.

- `time` package constants: <https://pkg.go.dev/time#pkg-constants>
- `Time.Format`: <https://pkg.go.dev/time#Time.Format>
- `fmt` package, "Printing": <https://pkg.go.dev/fmt#hdr-Printing>
- .NET standard date and time format strings:
  <https://learn.microsoft.com/en-us/dotnet/standard/base-types/standard-date-and-time-format-strings>
