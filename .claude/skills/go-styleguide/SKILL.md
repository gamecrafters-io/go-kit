---
name: go-styleguide
description: >-
  Apply Google's Go style documents when writing, editing, refactoring,
  formatting, or reviewing Go source, tests, runnable examples, and doc
  comments, even when no style guide is mentioned. Covers gofmt formatting,
  MixedCaps and initialism naming, package, receiver, and import names, error
  values and wrapping, doc and package comments, contexts, interfaces,
  receivers, goroutine lifetimes, generics, and tests built on package
  testing. Keeps the canonical Style Guide, the normative Style Decisions, and
  the advisory Best Practices apart. Use it for Go code, including Go snippets
  in documentation; not for C code in cgo preambles, .proto schemas, go.mod
  or go.work files, or text/template and html/template files.
license: CC-BY-3.0
---

# Google Go style guide

Apply Google's [Go Style](https://google.github.io/styleguide/go/) documents,
which build on [Effective Go](https://go.dev/doc/effective_go), to the Go
code being changed. They leave layout to `gofmt` and set no line-length
limit. They pin no Go release: they date `any` to Go 1.18 and `t.Cleanup` to
Go 1.14 but cite `(testing.TB).Context()` and `context.WithoutCancel` without
a version, so check the module's `go` directive before relying on an API.

Explicit user instructions, the project's configuration (formatter, vet and
linter settings, `go` and `toolchain` directives, generated code, interfaces
it must satisfy), and established local conventions take precedence. The
guide itself discourages churn: do not mass-reformat, migrate toolchains, or
rename exported APIs merely to apply it; write new code in the current style
and fix nearby issues over time rather than nit-picking old code. Separate
style-only cleanup from behavior changes; explain material deviations.
Google-specific tooling and processes (Bazel BUILD rules, the internal `log`
and `flag` packages, readability review) are not prerequisites.

## Weigh the documents

| Document | Status | How to apply it |
| --- | --- | --- |
| [Style Guide](https://google.github.io/styleguide/go/guide) | Canonical and normative | Enduring principles all code should follow; prevails in any conflict. |
| [Style Decisions](https://google.github.io/styleguide/go/decisions) | Normative, not canonical | Settled reviewer positions on specific points; may change as Go evolves. |
| [Best Practices](https://google.github.io/styleguide/go/best-practices) | Neither | Advisory patterns for common situations, often with alternatives. |

Unmarked rules below come from the Guide or the Decisions; items marked
*Best practice* are advisory suggestions, never violations. No document is
exhaustive or absolute; where all are silent, prefer the idiomatic pattern.

## Core guidelines (Style Guide)

-   Weigh readability in this order: clarity, simplicity, concision,
    maintainability, consistency. Consistency only breaks ties.
-   Write for the reader: let names carry meaning, comment on why rather than
    what, do not bury critical logic or edge cases in helpers, and make
    subtle details explicit or call them out (an `err == nil` check, a buried
    `!`, `=` versus `:=`). Use one name per concept throughout.
-   Use the least mechanism: a core language construct, then the standard
    library, then a library already in use, before a new dependency or your
    own code. A `map[string]bool` usually suffices as a set.
-   Format every file with `gofmt`; generated code should generally be
    formatted too, for example with `format.Source` from `go/format`.
-   Use `MixedCaps` or `mixedCaps` for multi-word names, never underscores,
    even constants (`MaxLength`, not `MAX_LENGTH`); locals count as unexported.
-   No line length is fixed: refactor rather than split a long line, and leave
    it long when it is as short as practical. Never break just before an
    indentation change (a signature, a condition) or within a long string.
-   Where the guide is silent, follow nearby code (the file or package,
    sometimes the team's directory): `%s` versus `%v` for errors or buffered
    channels instead of mutexes are valid local choices; line-length limits
    and assertion-based test libraries are not. Where a project already
    mandates one of those, this skill follows it and notes the deviation.
-   Local consistency stops excusing a deviation once a change would worsen
    it, spread it to more APIs or files, or cause a bug: fix it in the same
    change, refactor first, or pick an approach that does not make it worse.

## Naming

| Kind | Use | Avoid |
| --- | --- | --- |
| Package | Short, lowercase letters and digits, unbroken: `tabwriter`, `oauth2` | Underscores or capitals; `util`, `common`, `helper`, `model`; names a common local would shadow, such as `count` |
| Receiver | One or two letters abbreviating the type, the same on all its methods; no name if unused | `this`, `self`, `_`, whole words |
| Constant | MixedCaps named for its role: `MaxFrameSize` | `MAX_FRAME_SIZE`, `kMaxFrameSize`, names that restate the value |
| Accessor | The noun: `Counts`; `Compute` or `Fetch` for slow or remote work | A `Get` prefix, unless the concept is an HTTP GET |
| Aborting setup helper | `MustParse` or `mustParse`, called at startup or in test setup | Calling it where an error should be handled |

-   Keep each initialism in one case: `URL` or `url` (never `Url`), `ID`,
    `xmlAPI`. One containing a lowercase letter keeps its prose form unless
    exportedness changes its first letter, which makes it uniform: `DDoS` and
    `ddos`, `IOS` and `iOS`, `GRPC` and `gRPC`.
-   Underscores appear only in package names imported solely by generated
    code, in `Test`, `Benchmark`, and `Example` names in `_test.go` files, and
    in rare OS or cgo interop identifiers. File names may use them.
-   Size a variable name to its scope and inversely to its use count. Single
    letters suit tiny scopes, loop indices, coordinates, `r` for an
    `io.Reader` or `*http.Request`, and `w` for writers.
-   Leave types out of names (`users`, not `userSlice`; `userCount`, not
    `numUsers`) unless one value has two forms (`limitRaw`, `limit`). Name a
    local for what it holds, and do not drop letters (`Sandbox`, not `Sbx`).
-   Drop context the reader already has: the package from exported names
    (`report.New`, not `report.NewReport`), the receiver type from method
    names, and enclosing names from locals. Judge names where they are used.

## Documentation

-   Doc-comment every exported top-level name, and unexported types and
    functions whose behavior is not obvious, in full sentences that start
    with the name (optionally after "A", "An", or "The"). End-of-line field
    comments may be phrases.
-   Write one package comment per package, directly above `package` with no
    blank line. In a `main` package the binary's name (Google's BUILD target
    name) replaces the package name: "Command report_mailer ..." or "The
    report_mailer command ...". A long one may sit alone in `doc.go`.
-   Comments have no fixed width: wrap long ones (80 or 100 columns are
    common), keep long URLs whole, and be consistent within a file.
-   Put runnable `Example` functions in test files. Name results when that
    helps (several of one type, one the caller must act on such as `cancel`,
    one a deferred closure sets), not to skip a local or allow naked returns,
    which suit only small functions.
-   *Best practice:* document what readers cannot assume (error-prone
    parameters, returned sentinels and error types, caller-owned cleanup,
    unusual concurrency or context behavior) and preview docs with `pkgsite`.

## Imports

-   Group imports with blank lines between: standard library, other project
    and third-party packages, protocol buffers, then side-effect (`_`) ones.
-   Rename an import only to resolve a collision (rename the most local
    package), to give a generated protobuf package an underscore-free name
    ending in `pb`, or sparingly when its name is uninformative (`util`,
    `v1`). Local names follow package-name rules and match across files; a
    `pkg` suffix (`urlpkg`) resolves a clash with a variable name you need.
-   Only `main` packages and tests may import for side effects. Libraries may
    not, except a blank `embed` import for `//go:embed` or one that bypasses
    the disallowed-import check of Bazel's `nogo`. Never use dot imports.

## Errors

-   Return `error` last (`nil` on success); exported functions declare the
    `error` type, not a concrete one, since a nil concrete pointer becomes a
    non-nil `error`. Other results are unspecified on error unless
    documented; a function taking a context should usually return an error.
-   Error strings are lowercase (unless they start with an exported name,
    proper noun, or acronym) without trailing punctuation; full messages for
    logs, test failures, or UIs are usually capitalized.
-   Handle each error deliberately: address it, return it, or in exceptional
    cases stop the program; never `panic` for ordinary errors. Discard one
    with `_` only beside a comment saying why that is safe.
-   Signal missing results with an extra final `ok bool` or `error`, not
    in-band values such as `-1`, `""`, or `nil`.
-   Handle errors first and return early, leaving the normal path unindented
    rather than in an `else`. Declare a value used for more than a few lines
    before the `if`, not in its initializer.
-   *Best practice:* add only context the error lacks, without filler such as
    "failed to". Wrap with `%w`, placed last (`"...: %w"`), when callers
    should inspect the cause with `errors.Is` or `errors.As`; use `%v` for
    human-oriented context and at RPC, IPC, or storage boundaries. A
    categorizing sentinel goes first. Never make callers match error text,
    and usually leave logging a returned error to the caller.

## Core language decisions

-   Prefer composite literals. Name the fields of other packages' struct
    types (optional for local types, expected when there are many), and omit
    zero-value fields unless the zero matters. Close a multi-line literal at
    its opening indentation, after a trailing comma; cuddle braces only when
    that holds and the elements are literals.
-   Declare an empty local slice as `var s []T`, test emptiness with `len`,
    and never make an API distinguish nil from empty slices.
-   Keep signatures and `if`, `for`, `switch`, and `case` lines whole; extract
    locals or an option struct instead. Break a call only to group arguments
    by meaning, never split a long string literal, and put the variable on
    the left of a comparison (`x == "foo"`).
-   Do not copy values whose methods use pointer receivers or that hold a
    `sync.Mutex` or `bytes.Buffer`.
-   Make goroutine exits obvious (synchronization kept within one function,
    context cancellation, `sync.WaitGroup`), document any that are not, and
    prefer synchronous functions; callers can add concurrency.
-   Create interfaces only for a real need, in the consuming package, with
    just the methods it uses; accept interfaces, return concrete types, and
    do not wrap RPC clients or export test doubles for tests. Use generics
    only for real requirements, starting concrete when one type suffices.
-   Choose receivers for correctness: pointers to mutate, for uncopyable
    fields, for large structs, or when in doubt; values for maps, functions,
    channels, unmodified built-in types, small immutable structs, and slices
    that are not resliced. Prefer one kind per type. Do not pass pointers just
    to save bytes, but pass large structs and protobuf messages by pointer.
-   Pass `context.Context` first (before `*testing.T` in helpers). Do not
    store it in a struct unless an interface you do not control forces it,
    and never define a custom context type. Only entry points such as `main`
    and `init` call `context.Background()`; HTTP handlers use the request's
    context and tests prefer `t.Context()`.
-   Prefer `any` to `interface{}` in new code and `%q` for human-facing
    strings that may be empty; omit a redundant `break` ending a `switch`
    case; keep type aliases rare, mainly for migrations; generate keys with
    `crypto/rand`, never `math/rand`; define flags only in `package main`, in
    snake_case with camelCase variables.

## Tests

-   Use package `testing` and plain Go, not assertion libraries or frameworks;
    compare with `cmp.Equal` or `cmp.Diff`, not `reflect.DeepEqual`.
-   Make failures readable without the source: name the function and inputs,
    print got before want (`Parse(%q) = %v, want %v`), and key diffs with
    their direction, such as `(-want +got)`.
-   Prefer `t.Error` so a run reports every mismatch; use `t.Fatal` when later
    checks would be meaningless, and only on the test's own goroutine. Call
    `t.Helper()` in setup helpers that take a `*testing.T`.
-   Use tables when cases share logic and separate tests when logic differs;
    identify rows by name or input, never index, and keep subtest names short,
    without slashes or spaces. Identify errors by presence, `errors.Is`, or
    `cmpopts.EquateErrors`, not by comparing message text.

## Reference files

-   Read [decisions](references/decisions.md) (normative) when naming,
    writing doc or package comments, renaming imports, or handling errors.
-   Read [language decisions](references/decisions-language.md) (normative)
    when touching literals, line breaks, receivers, panics, goroutines,
    interfaces, generics, contexts, flags, or logging.
-   Read [test decisions](references/decisions-testing.md) (normative) when
    writing or reviewing tests.
-   Read [best practices](references/best-practices.md) (advisory) when naming
    functions or packages, wrapping or logging errors, or writing docs.
-   Read [design best practices](references/best-practices-design.md)
    (advisory) when declaring variables, designing signatures or options,
    building strings or CLIs, or weighing global state or interfaces.
-   Read [testing best practices](references/best-practices-testing.md)
    (advisory) when writing test doubles, test helpers, or shared setup.

## Check the change

Run the project's configured formatter, linters, build or `go vet`, and the
affected tests (such as `go test ./...`). Without other configuration,
`gofmt -l` lists unformatted files, `gofmt -s` drops redundant composite
literal types, and `pkgsite` previews docs. Do not add tooling solely for this
skill; formatting does not prove correctness. For a review-only request,
report each finding's location, rule and layer (Guide, Decisions, or Best
Practices), and a minimal fix, without editing files.

## Source and attribution

Adapted and condensed from the overview, Style Guide, Style Decisions, and
Best Practices of Google's [Go Style](https://google.github.io/styleguide/go/)
documents, checked on 2026-11-03 at commit `ab89e73` of the `gh-pages` branch
of [google/styleguide](https://github.com/google/styleguide). It condenses and
reorganizes that material and adds guidance for applying it; it is not an
official Google publication. As the repository's
[README](https://github.com/google/styleguide/blob/gh-pages/README.md) states,
the guides are licensed under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) and their code
samples under [Apache 2.0](https://www.apache.org/licenses/LICENSE-2.0).
