# 18 - Concurrency: goroutines vs. Tasks/Threads

**C#:** concurrency is `Thread` (an OS-backed managed thread) or, almost always in practice, `Task`/`Task<T>`
on the thread pool via `Task.Run`, coordinated with `async`/`await`, `Task.WaitAll`, or `CountdownEvent`.

**Go:** concurrency is a `go` statement starting a goroutine, coordinated with `sync.WaitGroup` or channels.
Examples come from `section12_53`, launching 10 goroutines and waiting for them with a `WaitGroup`.

## 1. Goroutine vs. `Thread` vs. `Task`

A `go` statement "starts the execution of a function call as an independent concurrent thread of control,
or goroutine, within the same address space... program execution does not wait for the invoked function to
complete." If the function has return values, "they are discarded when the function completes."

Goroutines are not OS threads. The Go FAQ: the runtime "multiplex[es] independently executing
functions... onto a set of threads," and a goroutine costs "little more than the allocation of stack
space" — a few kilobytes, growing and shrinking as needed, so "hundreds of thousands" can exist in one
process — Go's M:N scheduler, many goroutines over few OS threads.

A C# `Thread` is "the basic unit to which an operating system allocates processor time", 1:1 with an OS
thread. `Task` reuses pooled threads, but a running `Task` still occupies one.

```go
go printRandomNumber(5*time.Second, &wg) // fire-and-forget; no handle, no return value
```

```csharp
Task.Run(() => PrintRandomNumber(TimeSpan.FromSeconds(5))); // returns a Task — a handle you can await
```

## 2. `sync.WaitGroup`: `Add`/`Done`/`Wait`

`Add adds delta... to the WaitGroup task counter`. `Wait` "blocks until the WaitGroup task counter is
zero." The documented footgun: "calls with a positive delta that occur when the counter is zero must happen
before a Wait... Typically this means the calls to Add should execute before the statement creating the
goroutine" — call `Add` in the loop that starts the goroutines, not inside the goroutine, or `Wait` can race
past a counter still at zero. `section12_53` does this correctly:

```go
wg.Add(workerCount) // before the loop
for range workerCount {
	go printRandomNumber(5*time.Second, &wg)
}
wg.Wait()
```

Each goroutine calls `defer wg.Done()` (`Add(-1)`) once done.

The nearest C# type is `CountdownEvent` (`Signal()`/`AddCount`, `Wait()`). In practice, C# code uses
`Task.WaitAll(tasks)`, which blocks until every `Task` completes and wraps exceptions in
`AggregateException`.

## 3. Why Go needs `WaitGroup` but C# usually doesn't

A goroutine returns nothing (the spec confirms discarded return values), so there is no handle to wait on
unless you build one (`WaitGroup`, or a channel). A C# `Task`/`Task<T>` *is* that handle: awaitable and, for
`Task<T>`, carrying the result.

Go 1.25 added `WaitGroup.Go`, collapsing the Add/go/defer-Done triplet above into one call: "Go calls f in a
new goroutine and adds that task to the WaitGroup. When f returns, the task is removed from the WaitGroup."
(<https://pkg.go.dev/sync#WaitGroup>) `wg.Go(func() { ... })` replaces `wg.Add(1)` plus `defer wg.Done()`.

There is no ID either, unlike `Environment.CurrentManagedThreadId` ("a unique identifier for the current
managed thread") or `Task.CurrentId`. The Go FAQ, "Why is there no goroutine ID?": goroutines "expose no
unique identifier, name, or data structure to the programmer" (<https://go.dev/doc/faq#no_goroutine_id>). To
tell identical goroutines apart in logs, pass your own value in:

```go
func ping(ctx context.Context, id int, ch chan<- string) // log and send id along with "ping"

wg.Go(func() { ping(ctx, 1, pinger) })
wg.Go(func() { ping(ctx, 2, pinger) })
```

## 4. No implicit join: `main` returning kills goroutines

Go spec, program execution: "When that function invocation returns, the program exits. It does not wait
for other (non-main) goroutines to complete." Drop `wg.Wait()` from `section12_53` and `main` can print
"Exiting..." and end before any `printRandomNumber` goroutine wakes from its 5-second sleep.

C# differs by thread kind, not by `Task` vs. `Thread`: "Background threads are identical to foreground
threads, except that background threads do not prevent a process from terminating. Once all foreground
threads belonging to a process have terminated, the... runtime ends the process. Any remaining background
threads are stopped and do not complete." Thread-pool threads (most `Task` work) are background by default,
so an un-awaited `Task` can be cut off like a goroutine. An explicit `Thread` defaults to foreground and
*will* keep the process alive, which no goroutine can do.

## 5. Channels, briefly

Channels are Go's other coordination primitive: "a typed conduit through which you can send and receive
values... By default, sends and receives block until the other side is ready. This allows goroutines to
synchronize without explicit locks or condition variables." Nearest C# types: `System.Threading.
Channels.Channel<T>` (async producer/consumer) and the older `BlockingCollection<T>` (blocking, no async).

## 6. `async`/`await` vs. `go`

C#'s `async`/`await` is a compiler transform: the Task-based asynchronous programming docs describe the
compiler handling "the hard parts," tracking what resumes a suspended method at each `await`. This creates
two kinds of methods — `async` and not — called differently ("function coloring").

Go has no such split: no `await` keyword and no second function version. The runtime multiplexes goroutines
onto OS threads, and `printRandomNumber` is called the same way with or without `go`.

See [19 - Producer/consumer with channels](19-producer-consumer-with-channels.md) for the worker-pool
shape built on these primitives.

## Sources

- Go spec, Go statements (goroutine creation, discarded return values): <https://go.dev/ref/spec#Go_statements>
- Go FAQ, Why is there no goroutine ID?: <https://go.dev/doc/faq#no_goroutine_id>
- MS Learn, `Environment.CurrentManagedThreadId`: <https://learn.microsoft.com/en-us/dotnet/api/system.environment.currentmanagedthreadid>
- MS Learn, `Task.CurrentId`: <https://learn.microsoft.com/en-us/dotnet/api/system.threading.tasks.task.currentid>
- Go spec, Program execution (`main` returning exits without waiting): <https://go.dev/ref/spec#Program_execution>
- Effective Go, Goroutines: <https://go.dev/doc/effective_go#goroutines>
- Go FAQ, why goroutines instead of threads (M:N scheduling, stack size): <https://go.dev/doc/faq#goroutines>
- `sync.WaitGroup` (`Add`, `Done`, `Wait`, the Add-before-go rule, `Go` added in 1.25): <https://pkg.go.dev/sync#WaitGroup>
- Go Tour, channels: <https://go.dev/tour/concurrency/2>
- MS Learn, Threads and threading (`Thread`, thread pool): <https://learn.microsoft.com/en-us/dotnet/standard/threading/threads-and-threading>
- MS Learn, Foreground and background threads: <https://learn.microsoft.com/en-us/dotnet/standard/threading/foreground-and-background-threads>
- MS Learn, `Task.WaitAll`: <https://learn.microsoft.com/en-us/dotnet/api/system.threading.tasks.task.waitall>
- MS Learn, `CountdownEvent`: <https://learn.microsoft.com/en-us/dotnet/standard/threading/countdownevent>
- MS Learn, Task-based asynchronous programming: <https://learn.microsoft.com/dotnet/csharp/asynchronous-programming/task-asynchronous-programming-model>

The goroutine ID paragraph was fact-checked 2026-12-04 (its excerpt was not compiled). The rest was
fact-checked 2026-11-25 against the sources above; `WaitGroup.Go` fact-checked 2026-11-26 against
pkg.go.dev/sync — its doc text is confirmed but does not itself spell out that it calls `Add`/`defer Done`
internally. **Unverified:** the exact wording of `Task.WaitAll` blocking the calling thread (confirmed in
Learn Q&A/overview pages, not the API reference page itself); that the C# compiler generates an
`IAsyncStateMachine` struct (sourced from a Microsoft engineering blog post, not an official Learn/spec
page); exact Learn wording for `System.Threading.Channels`/`BlockingCollection` (types and behavior are
correct, but no Learn quote was fetched for them).
