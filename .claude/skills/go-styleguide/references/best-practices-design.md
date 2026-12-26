# Go best practices: code and API design (advisory)

**Status: advisory, neither normative nor canonical.** This file condenses the
variable-declaration, function-argument, command-line, string, global-state,
and interface sections of Google's
[Go Style Best Practices](https://google.github.io/styleguide/go/best-practices),
which explains how to apply the Style Guide in recurring situations, may not
fit every case, and often weighs alternatives. Present these items as
suggestions with their trade-offs, never as required fixes. The
[Style Guide](https://google.github.io/styleguide/go/guide) and Style
Decisions prevail on any point they cover. See [SKILL.md](../SKILL.md) for the
rules this file builds on.

Contents: [Variable declarations](#variable-declarations),
[Function arguments](#function-arguments),
[Command-line tools](#command-line-tools), [Strings](#strings),
[Global state](#global-state), [Interfaces](#interfaces).

## Variable declarations

-   Prefer `:=` to `var` for a new variable with a non-zero initial value.
-   Use a zero-value `var` declaration for an empty value that is ready to
    use, such as an unmarshalling target, rather than a literal spelling out
    zeros. For a pointer to a zero value, `new(T)` and `&T{}` both work;
    `new` hints that non-empty values come from constructors or builders.
-   Keep a `sync.Mutex` or other uncopyable field as a value to benefit from
    zero-value initialization; the containing type then travels by pointer
    and uses pointer receivers.
-   A local composite with uncopyable fields may be a value, but declare a
    pointer from the start if it is returned or always addressed. Declare
    protobuf messages as pointers, since only the pointer type implements
    `proto.Message`.
-   Maps must be initialized before writes; reading a nil map is fine.
-   Use a composite literal when initial elements or fields are known.
-   Size hints and preallocation belong with empirical analysis of
    performance-sensitive code. Preallocating a known final size, such as
    when converting a map to a slice, is acceptable but not required, and
    overallocation wastes memory. When in doubt, benchmark, or use a zero
    value or plain literal.
-   Specify channel direction (`<-chan T`, `chan<- T`) where possible: the
    compiler then rejects mistakes such as closing a receive-only channel,
    and the type conveys ownership.

## Function arguments

-   Keep signatures short: many parameters blur their roles, and adjacent
    parameters of one type are easy to swap. Split a highly configurable
    function into simpler ones sharing an unexported implementation, or
    gather inputs into an option struct or variadic options. Choose by how
    calls read across expected uses, hold exported APIs to the higher
    standard, and balance clarity against least mechanism.
-   An option struct is the last parameter and is exported only if an
    exported function uses it. Its fields self-document and are hard to
    swap, defaults can be omitted, callers can share and build it, each field
    gets its own docs, and it can grow without breaking callers. Never put a
    context in it. It fits when all callers set some options, many callers
    set many options, or several functions share the options.
-   Variadic options are exported functions returning closures that adjust an
    unexported options struct. They cost nothing at call sites that need no
    configuration, are values callers can share and combine, may take several
    parameters, can be grouped under a named type in godoc, and let a package
    allow or forbid third-party options. They need much more code, so use
    them only when that pays off: most callers set nothing, options are
    rare, numerous, take arguments, can fail, need long documentation, or
    may come from users.
-   A variadic option takes its value as a parameter instead of signaling by
    its presence (`Compress(enabled bool)` beats `EnableCompression()`), and
    an enumerated option takes an enumerated constant, so callers can choose
    options programmatically. Apply options in order, letting the last win
    on conflicts or repeats, and keep the closure's parameter type
    unexported unless other packages should define options.

## Command-line tools

-   For subcommands, prefer
    [subcommands](https://pkg.go.dev/github.com/google/subcommands) (Go flag
    style, simple, hard to misuse) unless you need features of
    [cobra](https://pkg.go.dev/github.com/spf13/cobra) (getopt-style flags,
    many extras, some pitfalls).
-   In cobra command functions, take the context from `cmd.Context()`
    instead of creating a root context with `context.Background()`;
    subcommands passes the context as a parameter.
-   Subcommands need not live in separate packages. When code serves both as
    a library and a binary, separate the CLI so it is just another client.

## Strings

-   Use `+` to join a few strings, `fmt.Sprintf` when formatting, and
    `fmt.Fprintf` when the destination is an `io.Writer`, rather than
    building a temporary string.
-   For more complex formatting, use `text/template`, or `safehtml/template`
    where HTML safety matters.
-   Build strings piecemeal with `strings.Builder`: repeated `+` or
    `fmt.Sprintf` takes quadratic time overall, a builder amortized linear
    time.
-   Write constant multi-line text as a raw (backquoted) string literal, not
    as concatenated lines.

## Global state

-   Libraries should not make clients depend on package-level state or
    export variables that change behavior for every client. Let clients
    create instances and pass them as explicit dependencies through
    constructors, parameters, or struct fields. This matters most for
    infrastructure libraries shared across teams.
-   Problem forms: top-level variables, exported or not; a global service
    locator; registries of callbacks; and lazily built client singletons for
    backends, storage, or other resources.
-   Such APIs are unsafe when unrelated code interacts through them, when
    independent tests affect each other, when users want to swap the state
    for a test double, or when callers must respect ordering such as `init`
    time or flag parsing. Order-dependent tests break filtering,
    parallelism, and sharding.
-   They are tolerable when the state is logically constant, the observable
    behavior is stateless (a private cache callers cannot detect), the state
    stays inside the process rather than in sidecars or shared files, or no
    predictable behavior is expected (as with `math/rand`). The `image`
    format registry passes these tests.
-   Legacy APIs, including some standard ones, configure through globals;
    they are not precedent for new code.
-   A convenience default instance is acceptable, though not recommended, if
    isolated instances also exist, the package-level functions are thin
    proxies over an instance (as `http.Handle` uses `http.DefaultServeMux`),
    only binaries use them (libraries only while migrating), and the package
    documents and enforces their invariants and offers a reset to known-good
    defaults for tests.

## Interfaces

-   Do not create an interface before there is a real need. A "service" or
    "repository" concept does not require an interface type; start with the
    concrete behavior.
-   Reuse existing interfaces, including generated RPC ones, instead of
    wrapping generated code in new ones; test through real transports.
-   Do not export test-double implementations as back doors. Design APIs to
    be testable through the real implementation's public API, since every
    extra exported type adds reading load. Export an interface for
    substitution only on material need, and isolate test doubles in a
    dedicated package when the real implementation is impractical.
-   Interfaces earn their place for several implementations handled by the
    same logic (defined by the consumer), for breaking an import cycle
    (defined by the producer, though cycles often signal poor package
    structure), and for narrowing a large concrete API to the one or two
    methods a function needs (defined by the consumer).
-   Keep interfaces unexported when used only inside a package; exporting one
    is a maintenance commitment. The consumer normally defines the interface
    with only the methods it uses.
-   A producer exports the interface when it is the product, a protocol many
    implementations follow (`io.Writer`, `hash.Hash`, generated service
    interfaces), possibly from a small implementation-free package; when
    many packages would otherwise duplicate the same interface; or to
    resolve a cycle.
-   Keep interfaces small. Scale documentation with cognitive load rather
    than method count: document a single-method interface's contract, edge
    cases, and errors on the type, every method of a larger one, and
    unexported interfaces too.
-   Return concrete types by default. Return an interface to protect
    invariants when extra methods would let callers bypass safety checks or
    block changing the implementation later (never by reflex); when the
    concrete type is chosen at run time (factory, chaining, strategy,
    command), though one robust concrete type such as `database/sql`'s `DB`
    may suffice; or when a concrete return would create an import cycle.

Adapted from Google's Go Style Best Practices under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/); see
[SKILL.md](../SKILL.md) for full attribution.
