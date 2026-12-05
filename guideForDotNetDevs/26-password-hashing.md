# 26 - Password hashing

## The C# starting point

In ASP.NET Core Identity you use `PasswordHasher<TUser>`. Microsoft says "New apps should use the
PasswordHasher class" rather than calling `KeyDerivation.Pbkdf2`
([MS Learn: Hash passwords](https://learn.microsoft.com/en-us/aspnet/core/security/data-protection/consumer-apis/password-hashing)).
Its version 3 format is "PBKDF2 with HMAC-SHA512, 128-bit salt, 256-bit subkey, 100000 iterations"
([`PasswordHasher.cs`, `main` branch](https://github.com/dotnet/aspnetcore/blob/main/src/Identity/Extensions.Core/src/PasswordHasher.cs)).

## Choosing in Go

| Package | What you write | When |
|---|---|---|
| `golang.org/x/crypto/bcrypt` | Almost nothing; closest to `PasswordHasher` | Simplest. OWASP limits it to legacy systems |
| `golang.org/x/crypto/argon2` | Salt, encoding, verify | OWASP's first choice (Argon2id) |
| `crypto/pbkdf2` (standard library) | Salt, encoding, verify | FIPS-140 requirements |

The [OWASP Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
says to "Use Argon2id with a minimum configuration of 19 MiB of memory, an iteration count of 2, and 1
degree of parallelism." It says bcrypt "should only be used for password storage in legacy systems
where Argon2 and scrypt are not available." For FIPS-140 it gives PBKDF2 with HMAC-SHA-256 and 600,000
or more iterations.

`golang.org/x/...` packages are not in the standard library; add the module with
`go get golang.org/x/crypto`.

## bcrypt

```go
func hashBcrypt(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

func verifyBcrypt(hash []byte, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(hash, []byte(password))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return false, nil
	default:
		return false, err // for example, a malformed hash
	}
}
```

- You don't supply a salt. The returned `[]byte` is self-contained text you can store as a string,
  and two calls with the same password gave different results when run.
- `DefaultCost` is 10
  ([bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt#pkg-constants)).
- `GenerateFromPassword` "does not accept passwords longer than 72 bytes"
  ([GenerateFromPassword](https://pkg.go.dev/golang.org/x/crypto/bcrypt#GenerateFromPassword)).
- **Unverified** as a documented guarantee: with x/crypto v0.60.0, `CompareHashAndPassword` did *not*
  reject a longer input. A 72-byte password plus extra characters matched the 72-byte password's hash.
- The limit counts bytes. `len(s)` on a string is its number of bytes
  ([Go spec: String types](https://go.dev/ref/spec#String_types)), so 37 `é` characters are too long.

## Argon2id

`argon2.IDKey` only derives a key. The package has no encoded string format and no verify function
([argon2](https://pkg.go.dev/golang.org/x/crypto/argon2)).

```go
const (
	memoryKiB uint32 = 19 * 1024
	passes    uint32 = 2
	threads   uint8  = 1
	saltLen          = 16
	keyLen    uint32 = 32
)

func hashArgon2id(password string) string {
	salt := make([]byte, saltLen)
	rand.Read(salt) // crypto/rand

	key := argon2.IDKey([]byte(password), salt, passes, memoryKiB, threads, keyLen)
	b64 := base64.RawStdEncoding

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, passes, threads,
		b64.EncodeToString(salt), b64.EncodeToString(key))
}
```

To verify, read the parameters and salt back out of the stored string, derive again, and compare:

```go
var errBadHash = errors.New("invalid argon2id hash")

// Only for hashes from your own database: the cost comes from the string.
func verifyArgon2id(encoded, password string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errBadHash
	}

	var v int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &v); err != nil || v != argon2.Version {
		return false, errBadHash
	}

	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || t < 1 || p < 1 {
		return false, errBadHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errBadHash
	}

	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) < 16 {
		return false, errBadHash
	}

	got := argon2.IDKey([]byte(password), salt, t, m, p, uint32(len(want)))

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
```

The string layout follows the
[PHC string format](https://github.com/C2SP/C2SP/blob/main/phc-strings.md). This parser is a demo:
it is lenient and puts no upper bound on `m` or `t`.

## Details a .NET developer may trip over

- [`rand.Read`](https://pkg.go.dev/crypto/rand#Read) "never returns an error, and always fills b
  entirely". Use `crypto/rand`, the counterpart of [`RandomNumberGenerator`](https://learn.microsoft.com/en-us/dotnet/api/system.security.cryptography.randomnumbergenerator), for salts.
- [`subtle.ConstantTimeCompare`](https://pkg.go.dev/crypto/subtle#ConstantTimeCompare) is the
  counterpart of [`CryptographicOperations.FixedTimeEquals`](https://learn.microsoft.com/en-us/dotnet/api/system.security.cryptography.cryptographicoperations.fixedtimeequals),
  but returns an `int` (1 means equal).
- Slices can't be compared with each other using `==`, only with `nil`
  ([Go spec: Comparison operators](https://go.dev/ref/spec#Comparison_operators)).
- `PasswordHasher` can report `SuccessRehashNeeded`
  ([source](https://github.com/dotnet/aspnetcore/blob/main/src/Identity/Extensions.Core/src/PasswordHasher.cs)).
  In Go you check this yourself: [`bcrypt.Cost`](https://pkg.go.dev/golang.org/x/crypto/bcrypt#Cost)
  reads the cost from a hash, and for Argon2id you compare the parsed parameters.

## Sources

- [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)
- [argon2](https://pkg.go.dev/golang.org/x/crypto/argon2)
- [crypto/pbkdf2](https://pkg.go.dev/crypto/pbkdf2)
- [crypto/rand](https://pkg.go.dev/crypto/rand)
- [crypto/subtle](https://pkg.go.dev/crypto/subtle)
- [Go spec](https://go.dev/ref/spec)
- [OWASP Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- [PHC string format](https://github.com/C2SP/C2SP/blob/main/phc-strings.md)
- [MS Learn: Hash passwords in ASP.NET Core](https://learn.microsoft.com/en-us/aspnet/core/security/data-protection/consumer-apis/password-hashing)
- [ASP.NET Core `PasswordHasher.cs`](https://github.com/dotnet/aspnetcore/blob/main/src/Identity/Extensions.Core/src/PasswordHasher.cs)
- [MS Learn: RandomNumberGenerator](https://learn.microsoft.com/en-us/dotnet/api/system.security.cryptography.randomnumbergenerator)
- [MS Learn: CryptographicOperations.FixedTimeEquals](https://learn.microsoft.com/en-us/dotnet/api/system.security.cryptography.cryptographicoperations.fixedtimeequals)
