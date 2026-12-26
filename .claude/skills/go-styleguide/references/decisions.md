# Go style decisions: names, comments, imports, errors (normative)

**Status: normative, not canonical.** This file condenses the naming,
commentary, imports, errors, and non-decisions sections of Google's
[Go Style Decisions](https://google.github.io/styleguide/go/decisions), the
settled positions that Google's Go readability mentors apply so that their
advice stays consistent. The document can change with new language features,
libraries, or patterns, and the canonical
[Style Guide](https://google.github.io/styleguide/go/guide) prevails where the
two disagree. Notes marked *Tip* or *Best practice* are the document's own
advisory asides. This file adds detail to [SKILL.md](../SKILL.md) and does not
repeat its summary.

Contents: [Naming](#naming), [Commentary](#commentary), [Imports](#imports),
[Errors](#errors), [Non-decisions](#non-decisions).

## Naming

-   Variable-name length is judgment, not arithmetic. As a rough baseline, a
    small scope spans about 1-7 lines, a medium one 8-15, a large one 15-25,
    and a very large one more than 25 (beyond a page). A name such as `c` for
    a counter can be clear in a small scope and too vague in a large one, and
    scopes crowded with similar values need longer names than their size
    suggests.
-   A specific, unambiguous concept may keep a short name in a large scope:
    `db` stays clear when only one database is in use. A longer `database`
    is acceptable but not required.
-   Start with a single word (`count`, `options`) and add words only to tell
    similar names apart (`userCount`, `projectCount`). Where the context
    already names the subject, as inside a `UserCount` method, a local named
    `count`, `users`, or even `c` reads as well as `userCount`.
-   Short loop names suit short loops (`n` ranging over `nodes`); integer
    indices (`i`) and coordinates (`x`, `y`) may be single letters.
-   Name a local for what it holds and how it is used here, which often
    differs from the struct or protobuf field it came from.
-   When one value exists in two forms, tell them apart with words such as
    `raw` and `parsed`, or by the representation (`limitStr` and `limit`).
-   Several initialisms in one name are each uniform but may differ from one
    another (`XMLAPI`, `xmlAPI`; never `XmlApi` or `xmlapi`). Abbreviations
    that are not initialisms are written as words (`Txn`, not `TXN`).
-   Constants: no `k` or `K` prefixes and no all-caps names. Name a constant
    for what the value denotes; a value with no role beyond itself (a
    constant called `Twelve`) should not be a constant at all.
-   Receivers: never `_`; leave an unused receiver unnamed.
-   Getters: `Get` belongs only in names whose concept involves the word, as
    with an HTTP GET. `Compute` or `Fetch` signals that a call may take time,
    block, or fail.
-   Package names: avoid names that common locals will shadow (`usercount`
    beats `count`). A package whose name contains underscores, usually
    generated or third-party code, must be renamed when imported. The `_test`
    suffix is allowed for black-box tests (`linkedlist_test`, not
    `linked_list_test`), for functional or integration test packages, which
    may also contain underscores, and for package-level documentation
    examples.
-   A package that exports one type named after itself calls its constructor
    `New`, and variants drop the type name too: in package `config`,
    `NewFromFile` rather than `NewConfigFromFile`.
-   Repetition: leave out whatever the package path, type, function, or even
    the file name already supplies, such as `Entry` rather than `CacheEntry`
    in package `httpcache`, or `Size` rather than `BucketSize` on a `Bucket`
    method. Judge a name by how it reads to the symbol's user; many names
    are fine alone but redundant in context.
-   Repetition also covers code: near-identical segments close together
    obscure their differences.

## Commentary

-   Comment conventions serve readers of public API documentation, with
    Effective Go's commentary section as the shared baseline.
    *Best practice:* preview documentation and runnable examples while
    developing and during review.
-   *Tip:* godoc applies little special formatting. Indent lists and code
    snippets so they are not rewrapped, and avoid other decoration.
-   Do not cram a long paragraph onto one comment line; even where some
    viewers wrap it, many readers must scroll.
-   A doc comment documents the declaration that follows it; inside a struct
    it can head a group of related fields, and short end-of-line comments
    can describe individual fields (defaults, units, optionality).
-   *Best practice:* start doc comments on unexported names with the name as
    well, so exporting the symbol later is a mechanical rename of comment and
    code alike.
-   A sentence may begin with a lowercase identifier when the result stays
    clear, ideally only at the start of a paragraph. Sentence fragments need
    no capital letter or final punctuation; doc comments are always complete
    sentences.
-   Runnable examples belong in test files, never in production sources.
    When a runnable example is not feasible, example code in comments follows
    the same formatting as other code and command-line snippets.
-   Named results: consider how the signature reads in godoc, where the
    function name and result types often suffice. Names that only repeat the
    type (`(node *Node)`) add noise; naming two results of one type
    (`(lo, hi int)`) helps; naming a result the caller must act on explains
    the obligation. Naming results to avoid declaring a local trades API
    clarity for minor brevity, and naked returns belong only in small
    functions. *Tip:* a named function type, such as `context.CancelFunc`,
    can explain a result better than a result name.
-   A `main` package comment names the binary exactly as built. Openings such
    as "Binary name ...", "Command name ...", "Program name ...", "The name
    command ...", and "The name program ..." all work. When the name opens
    the sentence, capitalize it even though users type it in lowercase.
-   Package comment tips: indent example command lines and API usage so godoc
    renders them verbatim; use `doc.go`, holding only the comment and the
    package clause, when no file is the natural home for the comment or it
    runs very long; a `/* ... */` block comment suits documentation meant to be
    copied, such as sample command lines or templates.
-   Comments for maintainers that apply to a whole file go after the import
    declarations. Godoc does not show them, and package-comment rules do not
    apply.

## Imports

-   A name collision forces a rename; rename whichever import is more local
    or specific to the project. Good package names should rarely need it.
-   Local import names obey package-name rules: no underscores or capitals.
    Use the same local name for a package wherever it is renamed, especially
    within the same or nearby packages.
-   Imports of generated protobuf packages must be renamed so the local name
    has no underscores and ends in `pb`, as in
    `ordersvcpb "path/to/order_service_go_proto"`.
-   Rename an uninformative, non-generated package (`util`, `v1`) only when
    surrounding code gives too little context; when possible, rename the
    package itself instead.
-   A `pkg`-suffixed rename (`urlpkg`) is needed only when the package must
    stay usable while a same-named local variable is in scope; otherwise the
    local may simply shadow the package.
-   Side-effect imports such as `time/tzdata`, or image decoders such as
    `image/jpeg`, belong in `main` (or in tests that need them). That keeps
    dependencies under control and lets tests import alternatives without
    conflicts or wasted build cost. Avoid them in libraries even when the
    library depends on one indirectly. *Tip:* a library that indirectly needs
    a side-effect import in production should document the intended usage.
-   The only exceptions are a blank import that bypasses the disallowed-import
    check of `nogo` (the static checker in Bazel's rules_go) and a blank
    `embed` import in a file that uses `//go:embed`.
-   Dot imports make it hard to tell where functionality comes from; do not
    use them, including in external `_test` packages.

## Errors

-   In exceptional situations a program may stop with `log.Fatal` or, only as
    a last resort, `panic`. In the decisions, `log` means Google's leveled
    logger, published as [glog](https://pkg.go.dev/github.com/golang/glog),
    not the standard library's `log`.
-   Discarding an error is rare and needs a comment explaining the safety, as
    for `(*bytes.Buffer).Write`, which is documented never to fail.
-   Unchecked in-band values cause bugs and blame the wrong function. An
    extra `ok` or `error` result fixes both: passing a two-result call
    straight into another function no longer compiles. Some standard
    functions, such as those in `strings`, return in-band values to keep
    string code simple; other code should return additional values.
-   The early-return rule applies to any block that tests a condition and
    ends in a terminal statement (`return`, `panic`, `log.Fatal`), not only
    to error checks.
-   *Tip:* `if` with an initializer suits values used briefly. When a value
    is used for more than a few lines, declaring it inside the `if` and
    continuing in an `else` hurts readability.

## Non-decisions

The readability community has debated these without reaching consensus.
Authors may choose either form; a reviewer may at most comment optionally.

-   `var i int` versus `i := 0` for a zero-valued local.
-   `&File{}` versus `new(File)`, and `map[string]bool{}` versus
    `make(map[string]bool)`.
-   The order of `got` and `want` arguments to `cmp.Diff`; stay locally
    consistent and label the diff's direction in the failure message.
-   `errors.New("x")` versus `fmt.Errorf("x")` for a message with no
    formatting.

Matters not covered at all can be raised in review. Adapted from Google's Go
Style Decisions under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/);
see [SKILL.md](../SKILL.md) for full attribution.
