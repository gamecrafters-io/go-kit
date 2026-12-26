# Go testing best practices (advisory)

**Status: advisory, neither normative nor canonical.** This file condenses the
test-double naming and testing sections of Google's
[Go Style Best Practices](https://google.github.io/styleguide/go/best-practices).
Present these items as suggestions with their trade-offs, never as required
fixes. The [Style Guide](https://google.github.io/styleguide/go/guide) and the
normative test decisions prevail on any point they cover. See
[SKILL.md](../SKILL.md) for the test rules this file builds on.

Contents: [Test doubles](#test-doubles),
[Keep failures in the Test function](#keep-failures-in-the-test-function),
[Validation packages](#validation-packages),
[Real transports](#real-transports),
[Choosing t.Error or t.Fatal](#choosing-terror-or-tfatal),
[Helpers that fail](#helpers-that-fail), [Table cases](#table-cases),
[Setup scope](#setup-scope).

## Test doubles

-   Put doubles for a package in a new package named by appending `test`:
    doubles for package `mail` go in `mailtest`. Bazel users also mark that
    library `testonly`.
-   With doubles for a single type, use short names such as `mailtest.Stub`
    rather than `StubSender` or `StubMailSender`; the package and its domain
    types already say what is stubbed.
-   With several behaviors, name each double for what it simulates, such as
    `AlwaysDelivers` and `AlwaysBounces`.
-   With doubles for several types, include the type: `StubSender`,
    `StubQueue`.
-   In tests, name a variable holding a double so it stands apart from
    production values, for instance by prefixing the kind of double
    (`spySender` rather than `sender`).
-   The same conventions apply to fakes, mocks, and spies as to stubs.

## Keep failures in the Test function

-   Go separates test helpers, which set up or clean up and whose failures
    mean the environment broke, from assertion helpers, which check behavior
    and fail the test. Assertion helpers are not idiomatic.
-   Fail tests in the `Test` function itself, where the failure message and
    test logic stay clear. Test code is still code, so ordinary engineering
    applies to code that does not touch the testing framework.
-   When many cases need the same validation, inline it even if repetitive,
    fold similar inputs into a table with the checks inside the loop, or
    write a validation function that returns a value or `error` for the test
    to report. Setup boilerplate can still move into test helpers.
-   Keep shared comparison code orthogonal: a `cmp.Option` or
    `cmp.Transformer` for your types, or a function returning an `error`,
    works from any test, including fuzz tests.
-   Code called from tests should stop a test only when continuing is
    pointless, just as library code should rarely panic.

## Validation packages

-   To let users check their own implementations of your interfaces
    (acceptance testing, as `testing/fstest.TestFS` does for `fs.FS`),
    provide a package named with a `test` suffix whose functions take the
    implementation, exercise it as a black box, and return an `error`
    explaining which invariant broke and how.
-   Fail fast, returning at the first violation with simple sentinels or
    error types, when the check runs quickly. Collect every violation into a
    custom error type when it runs slowly, choosing a design that lets you
    or users inspect individual failures.
-   Inside such a function, call `t.Fatal` only for setup failures, never to
    report a broken invariant, and do not use the pattern to slip assertion
    helpers back in. Users report the returned error from their own test,
    for example with `t.Errorf`.

## Real transports

-   For integrations over HTTP or RPC, connect the production client to a
    test double of the backend instead of hand-implementing a client, since
    imitating client behavior correctly is hard.
-   Where one exists, prefer the testing library that the service's own
    authors publish.

## Choosing t.Error or t.Fatal

-   Tests should generally keep going past the first problem. Call `t.Fatal`
    when setup fails, including inside setup helpers, and for setup of a
    whole table-driven test before its loop.
-   For a failure that ends one table entry: without subtests, call `t.Error`
    and `continue`; inside `t.Run`, call `t.Fatal`, which ends only that
    subtest.
-   Package `testing` forbids `t.Fatal`, `t.FailNow`, and similar calls from
    any goroutine other than the one running the test or subtest. In
    goroutines a test starts, report with `t.Error` and return.
-   Helpers rarely signal failure from new goroutines, so they may usually
    call `t.Fatal`; when in doubt, use `t.Error` and return. Calling
    `t.Parallel` does not make `t.Fatal` unsafe.

## Helpers that fail

-   When a setup step fails, a helper should usually call `t.Fatal` with a
    message describing what failed and why, rather than returning an error
    that every caller must check.
-   Call `t.Helper()` so failures point at the caller's line, which matters
    more as helpers grow, call other helpers, and spread across tests.
-   Go 1.14 introduced `t.Cleanup`, which registers teardown to run when the
    test completes; it works from helpers too.
-   A helper that nothing can make fail needs neither `t.Helper()` nor a `t`
    parameter.

## Table cases

-   Name the fields in table-case literals when a table is long (more than
    20-30 lines), when adjacent fields share a type, or when zero-valued
    fields are left out.

## Setup scope

-   Call setup helpers from the tests that need them. Loading shared data in
    `init` or package variables makes every test pay for it, including a
    single unrelated test selected with `go test -run`.
-   Use a custom `TestMain` only when every test in the package needs common
    setup that also needs teardown, typically an expensive resource in
    functional tests, and only after an ordinary helper or amortized setup
    proves insufficient. Run setup in a separate function that returns the
    exit code, so its deferred teardown runs before `os.Exit`.
-   Keep test cases hermetic, and have tests restore any global state they
    change.
-   A `sync.Once` may amortize setup that is expensive, used by only some
    tests, and needs no teardown; shared teardown is hard because there is
    no single place to register it. It also fits poorly when setup depends
    on a context, because a second caller waiting for the first cannot honor
    cancellation.

Adapted from Google's Go Style Best Practices under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/); see
[SKILL.md](../SKILL.md) for full attribution.
