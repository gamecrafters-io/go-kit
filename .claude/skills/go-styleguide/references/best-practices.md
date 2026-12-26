# Go best practices: names, errors, docs (advisory)

**Status: advisory, neither normative nor canonical.** This file condenses the
naming, package-size, imports, error-handling, and documentation sections of
Google's [Go Style Best Practices](https://google.github.io/styleguide/go/best-practices),
which explains how to apply the Style Guide in recurring situations, may not
fit every case, and often weighs alternatives. Present these items as
suggestions with their trade-offs, never as required fixes. The
[Style Guide](https://google.github.io/styleguide/go/guide) and Style
Decisions prevail on any point they cover; notes marked *Applying it* are
this skill's guidance for codebases outside Google. See
[SKILL.md](../SKILL.md) for the rules this file builds on.

Contents: [Naming](#naming), [Package size](#package-size),
[Protocol buffer imports](#protocol-buffer-imports),
[Error handling](#error-handling), [Logging and panics](#logging-and-panics),
[Documentation](#documentation).

## Naming

-   Function and method names can usually omit the types of inputs and
    outputs (unless names would collide), the receiver's type, and whether
    values are pointers.
-   Do not repeat the package name, the receiver's type, parameter names, or
    result names and types: `tomlconf.Load`, not `tomlconf.LoadTOMLConf`.
    Add words only to tell similar functions apart (`EncodeJSON` and
    `EncodeXML` on one type).
-   Give functions that return something noun-like names and functions that
    do something verb-like names; the noun form also rules out a `Get`
    prefix.
-   Variants that differ only by type end with the type (`ParseInt`,
    `ParseInt64`); a clear primary version may omit it.
-   Stomping and shadowing (informal terms): `:=` that reuses an existing
    variable in the same scope assigns it, which is fine once the old value
    is no longer needed, such as tightening a context deadline for the rest
    of a function. Inside a nested block, `:=` declares a new variable that
    shadows the outer one, which is untouched after the block; assign with
    `=` to a pre-declared variable when the outer value must change.
    Deliberate shadowing is fine, though a new name is often clearer.
-   Do not give variables the names of standard packages (`url`) outside very
    small scopes, and do not pick package names that clients will want for
    their variables or will need to rename on import.
-   Avoid packages named only `util`, `helper`, `common`, or similar; such a
    word may be part of a name. Judge a package name by how its call sites
    read, since the name matters more than the import path.

## Package size

-   Keep types in one package when client code needs them together, or when
    their implementations are tightly coupled and benefit from unexported
    access. If users must import two packages to use either meaningfully,
    merging them is usually right; godoc also groups a package's types,
    methods, and constructors on one page.
-   Do not put a whole project in one package. Give a conceptually distinct
    idea its own small package, so the package and exported names combine
    into meaningful identifiers (`strings.Builder`, `list.New`).
-   There is no one-type-per-file rule. Avoid both files with many thousands
    of lines and swarms of tiny files: a maintainer should be able to guess
    which file holds something and find it there. Group related code by file
    as large standard packages do. A `doc.go` for long package documentation
    is optional.
-   Bazel allows several Go packages per directory; give each package its own
    directory if the code may be open-sourced.

## Protocol buffer imports

-   Renamed protobuf imports take a `pb` suffix, and gRPC packages generated
    separately (Google's `go_grpc_library` rule) take a `grpc` suffix.
-   Prefer whole words to cryptic abbreviations. If unsure, take the proto
    package name, cut it before `_go`, and append `pb`. Avoid very short
    names such as `pb` or `xpb` in new code, but existing ones need not
    change.

## Error handling

-   Errors are values with several audiences: people reading diagnostics,
    maintainers, and end users, across logs, dumps, and UIs. Consider
    whether the current function is the best place to handle each one.
-   Ignoring errors is rarely right. One exception: in a group of related
    operations often only the first failure matters, which
    [`errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup) handles.
-   When callers must tell conditions apart, give errors structure instead of
    making callers match strings: package-level sentinel values compared with
    `==`, or with `errors.Is` once wrapping is involved; types with fields
    such as `os.PathError`; or, optionally, a status type with canonical
    codes like gRPC's `status` and `codes`. This applies to tests that care
    about error kinds too.
-   Annotate with information the error lacks, not what it already carries;
    `os` errors include the path, for example. Skip annotations that only
    say something failed and return the error as is.
-   Name the failed action and skip filler like "failed to", "couldn't", or
    "unable to", which piles up along a chain. When a function performs
    several steps, say which one failed.
-   `%v` copies an error's text into a new error and drops its structure. Use
    it to add context for people, when logging or displaying errors, and to
    create fresh errors at system boundaries (RPC, IPC, storage) that map
    domain failures onto a canonical error space.
-   `%w` returns an error with an `Unwrap` method, so `errors.Is` and
    `errors.As` can inspect the chain. Use it inside your application when
    callers may need the cause, and when your API documents and tests the
    wrapped errors it exposes. At system boundaries, translating into
    canonical codes (such as gRPC statuses) usually beats wrapping raw
    errors. `errors.Unwrap` is a poor inspection tool, since it ignores
    multi-errors.
-   Place `%w` at the end (`"open config: %w"`) so the text reads from newest
    to oldest like the chain itself. A sentinel that categorizes the failure
    goes first instead (`"%w: bad header: %v"`), so the category leads.

## Logging and panics

-   Log messages, like test failures, should say what went wrong and include
    what a maintainer needs to diagnose it.
-   If you return an error, usually do not also log it. The caller can log
    it, rate-limit logging (for example with `rate.Sometimes` from
    `golang.org/x/time/rate`), recover, or stop the program, and logspam is
    avoided; the cost is that logs show the caller's line.
-   Keep personal data out of log sinks not meant for it.
-   In glog, `log.Error` flushes and costs more than lower levels; use it
    sparingly, and reserve the error level for actionable problems rather
    than "worse than a warning". Alerting belongs in monitoring (compare
    the standard `expvar`), not in logs someone may notice.
-   Verbose logging (glog's `log.V`) benefits from an agreed convention, for
    example `V(1)` for a little extra, `V(2)` for tracing, and `V(3)` for
    dumping large state. Guard expensive arguments with `if log.V(2) { ... }`,
    because arguments are evaluated even when the level is disabled.
    *Applying it:* the same caution applies to any leveled logger.
-   Initialization errors such as bad flags or configuration propagate to
    `main`, which exits with a message explaining the fix (`log.Exit` in
    glog) rather than a stack trace (`log.Fatal`).
-   Libraries return errors, especially transient ones, instead of aborting.
    When an invariant check shows unrecoverable internal state, Google
    terminates with `log.Fatal`; `panic` is less reliable there because
    deferred functions may deadlock or corrupt state further.
-   Do not recover panics to keep running: state may be corrupt and locks
    still held, causing stranger failures later. Surface failures through
    monitoring and fix them promptly. The `net/http` server's recovery from
    handler panics is widely considered a historical mistake; do not imitate
    it.
-   Panicking is reasonable for API misuse that review and tests should catch
    (as `reflect` and out-of-range indexing do), and as an internal shortcut
    in deeply nested code such as parsers, when a top-level deferred
    `recover` converts the package's own panic type into a returned error
    and re-panics anything else. Such panics never cross package boundaries
    or form part of the API, and that code must still release resources.
-   After a call that never returns, such as `log.Fatal`,
    `panic("unreachable")` satisfies the compiler. glog must not log before
    flags are parsed, so a failing `init` or `Must` function may panic
    instead.

## Documentation

-   Do not enumerate every parameter, field, or option. Document the
    error-prone or non-obvious ones and say why they matter, with the likely
    readers (maintainers, newcomers, external users) in mind.
-   Contexts: cancellation is assumed to interrupt the call, and a returned
    error is conventionally `ctx.Err()`; do not restate that. Document a
    different error on cancellation, other mechanisms that stop the call or
    affect its lifetime, and requirements on the context's deadline,
    lineage, or values. Avoid designing such requirements at all.
-   Concurrency: readers assume that operations which only read may run
    concurrently and that mutating ones need synchronization, so do not
    restate either. Document when
    it is unclear whether an operation mutates (a cache lookup that reorders
    entries), when the API provides synchronization (say so on the type),
    and when an interface's implementations must be safe for concurrent use.
-   Cleanup: state any cleanup the caller owns, such as calling `Stop` or
    closing a response body, and explain how when it is not obvious.
-   Errors: document significant sentinels and error types, and whether a
    type is returned as a pointer, since that affects `errors.Is`,
    `errors.As`, and `cmp`. Keep the declared result type `error`. Put
    conventions that apply to most of a package's errors in its package
    comment.
-   Preview documentation with
    [pkgsite](https://pkg.go.dev/golang.org/x/pkgsite/cmd/pkgsite) before and
    during review to confirm it renders as intended.
-   Godoc formatting: separate paragraphs with a blank comment line; runnable
    examples in test files attach to the matching docs; lines indented by
    two extra spaces render verbatim, which also suits lists and tables,
    though code is often better as a runnable example. A single line that
    starts with a capital letter, has no punctuation other than parentheses
    and commas, and precedes another paragraph renders as a heading.
-   *Applying it:* let `gofmt` normalize doc comments, and check the syntax
    your Go version renders at [go.dev/doc/comment](https://go.dev/doc/comment),
    which the guide links.
-   Signal boosting: when a line resembles a common idiom but differs, such as
    `err == nil` where `err != nil` is the norm, add a comment that draws
    attention to the difference.

Adapted from Google's Go Style Best Practices under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/); see
[SKILL.md](../SKILL.md) for full attribution.
