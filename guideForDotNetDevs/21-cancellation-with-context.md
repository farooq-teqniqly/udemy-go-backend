# 21 - Cancellation: `context.Context` vs. `CancellationToken`

**C#:** a `CancellationTokenSource` hands out a `CancellationToken`; calling `Cancel()` signals every
holder of the token, and each listener is responsible for noticing and responding.

**Go:** `context.WithCancel` returns a context and a `cancel` function. The context goes to each goroutine,
which watches `ctx.Done()`. Example from `ping_pong`:

```go
func ping(ctx context.Context, ch chan<- string) {
	for {
		select {
		case <-ctx.Done():
			log.Println("ping: got done signal")
			return
		case ch <- fmt.Sprintf("ping %v", time.Now()):
			time.Sleep(1 * time.Second)
		}
	}
}

// in main
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
```

## 1. `Done()` is a channel

"The returned context's Done channel is closed when the returned cancel function is called or when the
parent context's Done channel is closed, whichever happens first"
(<https://pkg.go.dev/context#WithCancel>). A receive on a closed channel "can always proceed immediately"
(<https://go.dev/ref/spec#Receive_operator>), so one close reaches every goroutine watching it. The close
"may happen asynchronously, after the cancel function returns" (<https://pkg.go.dev/context#Context>).

## 2. Cancellation is cooperative, and `cancel` does not wait

"A CancelFunc does not wait for the work to stop" (<https://pkg.go.dev/context#CancelFunc>). In `ping_pong`,
`cancel` only runs through `defer`, as `main` returns. When `main` returns, "the program exits. It does not
wait for other (non-main) goroutines to complete" (<https://go.dev/ref/spec#Program_execution>). So the
"got done signal" lines are not guaranteed to print.

`time.Sleep` takes no context: it "pauses the current goroutine for at least the duration d"
(<https://pkg.go.dev/time#Sleep>). A goroutine that is sleeping sees cancellation only after it wakes and
reaches the `select` again.

## 3. `Done` has no priority in `select`

When several cases can proceed, one is "chosen via a uniform pseudo-random selection"
(<https://go.dev/ref/spec#Select_statements>). If `ctx.Done()` is closed and a receiver is also ready, the
send may still win that round.

## 4. Cancelling does not make a closed channel safe

`ping_pong` has the receiver close `pinger` while both senders are still running. "A send on a closed
channel proceeds by causing a run-time panic" (<https://go.dev/ref/spec#Send_statements>), and a send case
in `select` is no exception: if that case is chosen, it panics. See
[19 - Producer/consumer with channels](19-producer-consumer-with-channels.md).

The safe shape is to close only after every sender has returned. The Go blog puts it this way: "Sends on a
closed channel panic, so it's important to ensure all sends are done before calling close"
(<https://go.dev/blog/pipelines>).

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

var wg sync.WaitGroup
wg.Go(func() { ping(ctx, pinger) })
wg.Go(func() { pong(ctx, pinger) })

go func() {
	wg.Wait()     // both senders have returned
	close(pinger) // no sender left
}()

for msg := range pinger { // ends when pinger is closed
	log.Printf("main: message received: %s", msg)
}
```

`WithTimeout` closes `Done` when the timeout elapses (<https://pkg.go.dev/context#Context>), so no separate
`time.After` deadline or `done` channel is needed. Each sender still has to return on `ctx.Done()`, including
while pausing: replace `time.Sleep` with a `select` on `ctx.Done()` and `time.After(time.Second)`.

## 5. C# contrast

| C# | Go |
|---|---|
| `new CancellationTokenSource()` | `context.WithCancel(parent)` |
| `cts.Token` | `ctx` |
| `cts.Cancel()` | `cancel()` |
| `token.IsCancellationRequested` | `ctx.Err() != nil` |
| `Task.Delay(1000, token)` | `select` on `ctx.Done()` and `time.After(time.Second)` |

The rows are analogies, not exact equivalents: a cancelled `Task.Delay` throws `TaskCanceledException`, while
the `select` just takes the `Done` case.

## Sources

- `context` package (`WithCancel`, `CancelFunc`, `Context.Done`, `Context.Err`): <https://pkg.go.dev/context>
- Go spec, Receive operator: <https://go.dev/ref/spec#Receive_operator>
- Go spec, Select statements: <https://go.dev/ref/spec#Select_statements>
- Go spec, Send statements: <https://go.dev/ref/spec#Send_statements>
- Go spec, Program execution: <https://go.dev/ref/spec#Program_execution>
- `time.Sleep`, `time.After`: <https://pkg.go.dev/time>
- `sync.WaitGroup.Go` (added in Go 1.25): <https://pkg.go.dev/sync#WaitGroup>
- Go blog, Pipelines and cancellation: <https://go.dev/blog/pipelines>
- MS Learn, Cancellation in managed threads: <https://learn.microsoft.com/en-us/dotnet/standard/threading/cancellation-in-managed-threads>
- MS Learn, `Task.Delay`: <https://learn.microsoft.com/en-us/dotnet/api/system.threading.tasks.task.delay>

Fact-checked 2026-12-04 against the pages above, fetched directly. The first excerpt was not compiled or run
separately; a complete program using the safe shape passed `go vet` and ran to completion on Go 1.27.3. It was
not run with the race detector.
