# Go style decisions: language and libraries (normative)

**Status: normative, not canonical.** This file condenses the language and
common-libraries sections of Google's
[Go Style Decisions](https://google.github.io/styleguide/go/decisions), the
settled positions that Google's Go readability mentors apply consistently.
The document can change over time, and the canonical
[Style Guide](https://google.github.io/styleguide/go/guide) prevails where the
two disagree. Notes marked *Tip* are the document's own advisory asides;
notes marked *Applying it* are this skill's guidance for codebases outside
Google, not rules of the guide. This file adds detail to
[SKILL.md](../SKILL.md) and does not repeat its summary.

Contents: [Literals](#literals), [Line breaks](#line-breaks),
[Values, copies, and receivers](#values-copies-and-receivers),
[Panics and Must functions](#panics-and-must-functions),
[Concurrency](#concurrency),
[Interfaces and generics](#interfaces-and-generics),
[Smaller decisions](#smaller-decisions),
[Flags and logging](#flags-and-logging), [Contexts](#contexts).

## Literals

-   Field names are required for struct types defined outside the current
    package: field order and the complete field set are not normally part of
    a type's API, so positional literals create needless coupling.
-   Matching braces: the closing brace sits at the indentation of the line
    that opened the literal, as with functions and `if` statements. Typical
    mistakes are closing on the same line as the last value, and putting a
    nested literal's fields on new lines but closing it after the last one.
-   Cuddled braces (`{{` and `}, {`) are allowed in slice and array literals
    only when the indentation still matches and every element is a literal
    or protobuf builder, not a variable or other expression.
-   Repeated element and key types may be dropped from slice and map literals
    (`gofmt -s` removes them). Spelling them out can help with a complex type
    that is uncommon in the project when the repetitions are far apart.
-   Omitting zero-value fields draws attention to the options that matter,
    and well-designed APIs rely on zero-value construction. In table tests,
    omit fields unrelated to a case (successful cases leave out error
    fields), but write field names and zero values when the zero is the
    point, as when testing zero or `nil` inputs.

## Line breaks

-   Indentation confusion: avoid a break that aligns the continuation with
    the indented block below it; if one is unavoidable, leave space that sets
    the block apart from the wrapped line.
-   Function and method signatures stay on one line. Shorten call sites by
    factoring out locals or adopting an option struct, and avoid inline
    comments on individual arguments; document the parameters instead.
-   A call may simply stay long; do not break it for length alone. If the API
    cannot change or the call is unusual, breaks are always allowed when they
    aid understanding, grouping arguments by meaning (one coordinate set per
    line, say) rather than at a column.
-   Do not split long string literals to fit a width. Break after the format
    string and group the remaining arguments semantically.
-   Do not wrap `if` conditions. When short-circuit evaluation is not needed,
    move operands into well-named boolean locals; also extract a value the
    condition computes repeatedly. An `if` that contains a closure or a
    multi-line struct literal keeps its braces matched.
-   Do not force breaks into `for` headers either: let the line run long, or
    move part of the condition into the body as an early `break`.
-   Keep `switch` and `case` statements on one line. If a case list is
    excessively long, put each value on its own indented line below `case`
    and leave a blank line before the body.
-   When comparing a variable with a constant, put the variable on the left;
    "Yoda" conditions (`"foo" == x`) read less clearly.

## Values, copies, and receivers

-   Nil slices: `len`, `cap`, `range`, and `append` all behave normally on a
    nil slice. Prefer the nil form for empty locals, especially ones that may
    be returned, and do not document different meanings for nil and empty
    results.
-   Copying: a copied `bytes.Buffer` may alias the original's internal byte
    array, and a `sync.Mutex` must never be copied. Value receivers and value
    parameters copy silently, so APIs for structs with such fields take and
    return pointers. *Tip:* a type's godoc says whether copying it is safe.
-   Pass values: if a function only ever reads its argument as `*x`, it
    should take `x`; `*string` and `*io.Reader` gain nothing. The advice
    excludes large structs and small ones that may grow. Protocol buffer
    messages go by pointer, since the pointer type implements
    `proto.Message` and messages tend to grow.
-   Receivers, case by case, with correctness ahead of speed or simplicity:
    -   Value: a slice receiver that is not resliced or reallocated; a map,
        function, or channel; an unmodified built-in type such as a string
        or integer; a small struct or array that is naturally a value, with
        no mutable fields or pointers (like `time.Time`).
    -   Pointer: a method that mutates the receiver; a struct with fields
        that must not be copied; a large struct or array, where a pointer
        may be cheaper; a struct or array whose elements point to mutable
        data, so mutability is evident.
    -   For a method that runs concurrently with code modifying the
        receiver, pick a value when the method should not observe those
        changes and a pointer when it should.
    -   If unsure, choose a pointer, and prefer that a type's methods either
        all take pointer receivers or all take values.
-   Value-versus-pointer performance claims need a realistic benchmark of
    both. The compiler decides how values actually move, so readability and
    correctness usually come first.

## Panics and Must functions

-   Report ordinary failures through an `error` result, never with `panic`.
-   In `main` and initialization code, `log.Exit` suits errors that should end
    the program, such as invalid configuration, where a stack trace would not
    help. It calls `os.Exit`, so deferred functions do not run.
-   Conditions that should be impossible, bugs that review and tests ought
    to catch, may be handled by returning an error or calling `log.Fatal`.
-   `MustXYZ` helpers let setup code produce a value inside an expression: a
    package-level variable set at package initialization (as with
    `template.Must` and `regexp.MustCompile`), or a table-test struct field,
    which cannot receive an error result.
-   Test versions take a `*testing.T`, call `t.Helper()`, and fail with
    `t.Fatal`. Tests then catch malformed constant arguments early and can
    check that variable inputs lead to errors being handled or passed on.
-   Do not call `Must` helpers where an error must be checked, such as in
    many request handlers, or where ordinary error handling works, even
    after some refactoring.

## Concurrency

-   For every goroutine started, readers should be able to tell when it
    stops, or whether it ever does.
-   Blocking on a channel operation is a common leak: the garbage collector
    does not reclaim such a goroutine even when the channel is otherwise
    unreachable.
-   Goroutines left running after they are needed cause subtler trouble:
    sending on a closed channel panics, modifying inputs still in use races,
    and long-lived stragglers make memory use unpredictable.
-   Fire-and-forget goroutines may make production behavior undefined, keep
    the program from terminating cleanly, leak resources, and resist
    meaningful testing.
-   Keep synchronization within a function's scope and factor work into
    synchronous functions. Waiting with `sync.WaitGroup`, signal channels
    such as `chan struct{}`, condition variables, and similar tools are all
    fine if the end is evident; otherwise document when and why goroutines
    exit.
-   A synchronous function hands back its results itself and completes any
    callbacks or channel work before it returns. That keeps goroutines
    local, which eases reasoning about lifetimes, leaks, and races, and
    makes testing simple. Callers can add concurrency; removing it is hard.

## Interfaces and generics

-   Design interfaces around required behavior, not names like "service" or
    "repository". An RPC client needs no hand-made interface around it, for
    abstraction or for tests; test against a real transport instead.
-   Keep test-only back doors and exported test doubles out of the API, and
    exercise the real implementation through its public API. When that is
    impractical, isolate test doubles or test configurations in a dedicated
    package.
-   Small interfaces are easier to implement and compose. Document each
    one's contract, edge cases, and expected errors, and leave interfaces
    used only inside a package unexported.
-   The consumer defines an interface with only the methods it uses. A
    producer may export one that is itself the product, a shared protocol,
    to stop consumers from redefining it.
-   Return concrete types so callers keep every method and field. Returning
    an interface suits encapsulation (as with `error`) and command, chaining,
    factory, and strategy designs.
-   Generics are allowed where they meet requirements, but beware premature
    use: slices, maps, and interfaces often serve as well with less
    complexity. Document exported generic APIs, ideally with runnable
    examples.
-   Do not reach for generics just because an algorithm ignores element
    types; with one instantiated type, write concrete code first, since
    adding polymorphism later is easier than removing it.
-   Do not use generics to build domain-specific languages, error-handling
    frameworks, or assertion libraries.
-   When several types share a useful interface, consider solving the
    problem with it; generics may be unnecessary. Otherwise consider generics
    over `any` combined with heavy type switching.

## Smaller decisions

-   `switch`: cases do not fall through without `fallthrough`, so a final
    `break` is redundant; comment an intentionally empty case instead. A
    `break` in a `switch` inside a `for` exits only the `switch`; use a
    labeled `break` to leave the loop.
-   Type declarations: `type T1 T2` defines a new type, while the alias form
    `type T1 = T2` only refers to an existing one. Aliases are rare, mainly
    for moving types to new package locations; do not alias without need.
-   `%q` also replaces hand-written single quotes around `%s`. In output for
    people it makes an empty string or control characters obvious.
-   Go 1.18 introduced `any` as an alias for `interface{}`. They are
    interchangeable, at most needing an explicit conversion, so prefer `any`
    in new code.
-   `crypto/rand`: never use `math/rand` for keys, even throwaway ones. Read
    random bytes from `crypto/rand` and encode them as hex or base64 when
    text is needed. *Applying it:* `math/rand/v2` is no more suitable.

## Flags and logging

-   Google's flag library is an internal relative of the standard
    [`flag`](https://pkg.go.dev/flag) package; its conventions carry over.
    Flag names use snake_case (`poll_interval`), the variables holding them
    use camelCase (`pollInterval`), and flags are defined only in
    `package main` or its equivalent.
-   General-purpose packages are configured through Go APIs: explicit
    arguments or struct fields, and only rarely, under strict scrutiny,
    exported variables. Importing a library must not register flags as a
    side effect; if one ever truly must, its name has to identify the
    package it configures.
-   Global flag variables go in their own `var` group after the imports.
-   Google's leveled `log` package is published as
    [glog](https://pkg.go.dev/github.com/golang/glog). Its `log.Fatal`
    aborts with a stack trace, `log.Exit` stops without one, and there is
    no `log.Panic`. *Tip:* prefer the non-formatting call (`log.Info(v)`)
    when there is nothing to format.
-   *Applying it:* with the standard `log`, `log/slog`, or another logger,
    keep the intent rather than the function names: an actionable message
    and exit for configuration errors, an abort with diagnostics for broken
    invariants.

## Contexts

-   Contexts carry credentials, tracing data, deadlines, and cancellation
    across API and process boundaries. Go passes them explicitly along the
    whole call chain instead of relying on thread-local storage.
-   The context-first rule has exceptions: HTTP handlers use `req.Context()`;
    streaming RPC methods use the stream's context (gRPC's generated server
    types expose `Context()`); test, benchmark, and fuzz functions use
    `(testing.TB).Context()`; other entry points use `context.Background()`,
    namely `main` in binaries and `init` in general-purpose code.
-   Mid-chain code should almost never create a base context; take the
    caller's unless it is the wrong one. Server frameworks create a fresh
    context per request, filled from the incoming request and canceled when
    it finishes; other library code should not call `context.Background()`.
-   Do not add a context field to a struct; give each method that needs one
    a context parameter. The one exception is a method that has to satisfy
    an interface from the standard library or another party you do not
    control, which is very rare.
-   Google requires a discussion with its Go style group before either
    exception (a base context outside entry points, a stored context).
    *Applying it:* elsewhere, treat both as exceptions that need reviewer
    agreement.
-   Test helpers also take the context first: `ctx`, then `t`, then the rest.
    In tests, prefer the innermost `t.Context()` to `context.Background()`
    and pass contexts explicitly to helpers, test doubles, and setup. That
    context is canceled before `t.Cleanup` callbacks run, so cleanup uses
    `context.Background()` or `context.WithoutCancel`.
-   For background work that must outlive its parent's cancellation, Google
    uses an internal detachment package and points to Go issue 40221 for a
    public alternative. *Applying it:* the standard library's
    `context.WithoutCancel` drops the parent's cancellation while keeping
    its values.
-   Contexts are immutable, so calls that share a deadline, cancellation
    signal, credentials, and trace may share one context.
-   Custom context types, or interfaces other than `context.Context` in
    signatures, are forbidden with no exceptions: every pair of packages
    would need conversions, and tools that thread new context parameters
    through code automatically would barely work.
-   Pass application data as a parameter, through the receiver, in globals,
    or as a context value when it truly belongs there.

Adapted from Google's Go Style Decisions under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/); see
[SKILL.md](../SKILL.md) for full attribution.
