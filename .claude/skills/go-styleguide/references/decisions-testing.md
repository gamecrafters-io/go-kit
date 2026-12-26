# Go test decisions (normative)

**Status: normative, not canonical.** This file condenses the "Useful test
failures" and "Test structure" sections of Google's
[Go Style Decisions](https://google.github.io/styleguide/go/decisions). The
canonical [Style Guide](https://google.github.io/styleguide/go/guide) prevails
where they disagree. Notes marked *Tip* or *Best practice* are the document's
own advisory asides; notes marked *Applying it* are this skill's guidance for
codebases outside Google, not rules of the guide. This file expands the test
rules in [SKILL.md](../SKILL.md).

Contents: [Failure messages](#failure-messages),
[Comparisons and diffs](#comparisons-and-diffs), [Keep going](#keep-going),
[Error checks](#error-checks), [Assertion libraries](#assertion-libraries),
[Subtests and tables](#subtests-and-tables),
[Helpers and packages](#helpers-and-packages).

## Failure messages

-   A maintainer should be able to diagnose a failure without reading the
    test: what went wrong, with which inputs, what came back, and what was
    expected.
-   Name the function that failed even when the test name implies it; the
    standard shape is `YourFunc(%v) = %v, want %v`, not a bare
    `got %v, want %v`.
-   Include the inputs when they are short. When they are large or opaque,
    give each case a descriptive name and print that instead.
-   Print the actual value before the expected one, and say "got" and "want"
    rather than "actual" and "expected".
-   Match the detail to the test. When one function is called several times,
    say which call failed, and include any system state needed to understand
    the failure, at least in logs. For large structs full of boilerplate,
    show the important parts without hiding the data. Setup failures need
    less: a message naming the failed setup step and its error is usually
    enough.
-   `%q` makes empty or odd strings stand out, `%+v` can help with small
    structs, and a diff helps when large values differ.
-   *Tip:* trigger each failure mode during development and check that the
    message would let a maintainer act.

## Comparisons and diffs

-   `==` compares scalars by value and pointers by identity, and only some
    structs and interfaces support it. For other data, such as slices, use
    [`cmp`](https://pkg.go.dev/github.com/google/go-cmp/cmp): `cmp.Equal` to
    test equality and `cmp.Diff` for a readable difference.
-   `cmp` is maintained by the Go team, is configurable, and should give
    stable results. It compares protocol buffer messages only with the
    `protocmp.Transform()` option.
-   `cmp` is designed for tests, not production: it can panic when it
    detects a likely misuse, to push tests toward sturdier comparisons, and
    such a panic could take down a server.
-   Compare whole results against a constructed expected value instead of
    checking fields by hand, unless irrelevant fields would obscure the
    test's intent. For approximate equality, or fields that cannot be
    compared (an `io.Reader`, say), adjust `cmp.Equal` or `cmp.Diff` with
    [`cmpopts`](https://pkg.go.dev/github.com/google/go-cmp/cmp/cmpopts)
    options such as `cmpopts.IgnoreInterfaces`.
-   Multiple return values need no wrapping struct; compare and print each
    one.
-   Do not use `reflect.DeepEqual` to check equality: it depends on
    unexported fields and other implementation details. Update code that
    uses it.
-   Existing code may keep the older
    [`pretty`](https://pkg.go.dev/github.com/kylelemons/godebug/pretty)
    package for consistency. It treats values that print alike as equal
    (missing nil-versus-empty slice differences and interface implementations
    with identical fields), serializes whole values before diffing, which
    suits large values poorly, and compares unexported fields by default, so
    it is unsuitable for protobuf messages. Prefer `cmp` in new code and
    consider migrating older code when practical.
-   For large outputs, print a diff rather than both values. `cmp.Diff` is
    preferred, especially in new code; `pretty.Compare` also works, and the
    [`diff`](https://pkg.go.dev/github.com/kylelemons/godebug/diff) package
    compares multi-line strings or lists of strings.
-   Always state the diff's direction, since existing code disagrees on the
    order. `(-want +got)` matches the line prefixes when `(want, got)` is
    passed to `cmp`, `pretty`, or `diff`; with `(got, want)` the key is
    `(-got +want)`. For arrow-style output such as the `messagediff`
    package's, `(want -> got)` fits when it is given `(want, got)`.
-   A diff spans several lines, so print a newline before it.
-   Do not compare output whose exact form depends on a package you do not
    own, such as formatted strings or serialized bytes. `json.Marshal` output
    has changed before; parse it and compare the meaning instead.

## Keep going

-   Let a test report as many failures as possible in one run, so fixing
    one bug does not reveal the next only on a rerun.
-   Prefer `t.Error` for mismatches, with one call per property when several
    properties of a result are compared.
-   Use `t.Fatal` for unexpected conditions, such as an error or a mismatch,
    after which later checks would be meaningless or misleading; for
    example, do not try to decode output that already encoded wrongly.
-   In table-driven tests, prefer subtests with `t.Fatal` to `t.Error`
    followed by `continue`.

## Error checks

-   Do not compare error strings to learn which kind of error came back;
    rewording a message would break the test, turning it into a change
    detector. Checking a property of a message from the package under test,
    such as whether it names the bad parameter, is permitted.
-   Errors carry text for people and semantics for control flow; test the
    semantics. If a dependency's errors lack usable semantics, ask its
    owners to improve the API instead of parsing messages.
-   Often only the presence of an error matters, and checking `err != nil` is
    enough. To match a specific error, use `errors.Is`, or `cmp` with
    `cmpopts.EquateErrors`.
-   If every expected error in a test is `nil` or `cmpopts.AnyError`, `cmp`
    is needless mechanism: store a `wantErr bool` and compare it with
    `err != nil`.

## Assertion libraries

-   Do not create assertion libraries, helpers that combine checking with
    producing the failure message.
-   They either stop the test early (when they call `t.Fatal` or panic) or
    omit what the test got right, and they rarely produce useful messages.
    Many competing libraries fragment the experience and burden whoever must
    fix breakages across a codebase.
-   Write checks in plain Go with `cmp` and `fmt`. For domain-specific
    comparisons, return a value or an `error` that the test puts into its
    own message, instead of passing `*testing.T` into the helper.
-   *Best practice:* a non-trivial comparison helper deserves its own direct
    tests.

## Subtests and tables

-   Subtests help with setup, cleanup, parallelism, and filtering, but are
    not mandatory. Each must pass or fail without depending on other cases,
    because `go test -run` (or a Bazel test filter) can select it alone.
-   Name subtests for readable logs and easy filtering, more like
    identifiers than prose. The test runner turns spaces into underscores
    and escapes non-printing characters, and slashes separate filter levels,
    so avoid all three. Keep a longer description in a separate field, to
    print with `t.Log` or in failure messages.
-   Put inputs in failure messages, where the runner does not escape them,
    even when subtest names identify the case.
-   Use table-driven tests when many cases share checking logic: comparing
    each output with an expected value, or checking that every output meets
    the same invariants. Authors may rename the parts or add subtests and
    setup or teardown functions, as long as failures stay useful.
-   When cases need different checking logic, write separate test functions.
    A simple extra case, such as basic error checking, may share a table if
    it adds no conditional flow to the loop body, but such tables tend to
    grow into something unmaintainable.
-   Complex logic driven by row values, such as per-row error handling based
    on setup differences, is hard to follow. If cases differ in logic but
    share setup, a sequence of subtests in one test function may read
    better; a test helper can also simplify setup.
-   Approaches combine: for example, one table for normal outputs and a
    second table for invalid inputs that must return errors.
-   Do not let a row field choose between setups, such as a fake versus a
    real dependency, through a switch in the loop. Write one test function
    per setup that shares the case type, accepting the duplication.
-   Never identify a failing row only by its index. Add a name or
    description field and print it, or rely on subtest names, and still
    print the inputs.

## Helpers and packages

-   A test helper performs setup or cleanup. Its failures signal a broken
    environment, such as a test database that cannot start, not a bug in
    the code under test.
-   A helper that takes a `*testing.T` calls `t.Helper()` so failures point
    at the caller. Put `t` after any `context.Context` and before the other
    parameters. Do not use `t.Helper()` to build assertion helpers, and do
    not use helpers in ways that hide what led to a failure. The same advice
    mostly applies to benchmark and fuzz helpers.
-   Same-package tests live in `foo_test.go`, declare `package foo`, and do
    not import `foo`. They can reach unexported identifiers, which may allow
    better coverage and shorter tests, but their examples lack the package
    qualifier users need.
-   Use an external package with the `_test` suffix (an allowed underscore)
    when a test has no obvious library to belong to, such as an integration
    test, or when same-package tests would create an import cycle.
-   Package `testing` is the only test framework Google permits, and
    assertion libraries and third-party frameworks are excluded. It offers
    tests and benchmarks, runnable examples, subtests, logs, and plain or
    fatal failures, and it pairs with composite literals and `if`
    initializers for clear tests. *Applying it:* where a project already
    standardizes on another library, follow the project and note the
    deviation rather than migrating unrelated tests.
-   Contexts in tests: prefer the innermost `t.Context()` to
    `context.Background()`, and pass a context explicitly to helpers and
    setup that need one. It is canceled before `t.Cleanup` functions run, so
    cleanup code uses `context.Background()` or `context.WithoutCancel`.

Adapted from Google's Go Style Decisions under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/); see
[SKILL.md](../SKILL.md) for full attribution.
