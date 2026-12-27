# Working on `l`

L, Lyger and Logiceme are Go implementations. Lyger resolves source semantics and emits AML; Logiceme renders Rust from the selected source definitions and frozen logeme assets. Do not introduce an interpreter or generate replacement L algorithms in Go or Rust.

<a id="current-contract"></a>

## Current reset boundary

The authored standard libraries and all builtin `.l` files except `builtins/eng/core.l` have been removed. Core loads directly. The root `dictionaries.json` has no bundled dictionaries. Do not restore Storage, IO, Formatting, Runtime, prelude, generated runtime AML, or native runtime implementations from history or caches. Runtime will be rebuilt in L in subsequent work.

The CLI compiles one standalone App directly. Basic Apps can call [typed Functions](docs/spec/applicational-types.md#functions-properties-and-operations) over Text, finite Number, Truth and noncapturing Function parameters. Core Print writes Text followed by one newline. Reject unsupported effects explicitly, including orchestration, process lifecycle, capture and output inspection.

Keep core small. Library algorithms belong in authored L. Compiler grammar, typing, binding and control-flow lowering remain Lyger responsibilities and compose through frozen AML interfaces. Native leaves perform one bounded call, operator, projection, constructor, pattern or return. Never hide an algorithm or runtime in Statement, EA, an opaque closure or a native helper. Print's single native output call is not a runtime implementation.

Only logeme templates are protected during this reset: preserve all bytes and interfaces in `builtins/segments/` and `builtins/templates/`, including the frozen hash expectations. Other fixtures, words and tests may be replaced or removed for the authorized reset. Tests that enforce rejected syntax or word designs are not language requirements. Preserve useful behavioral observations by rewriting their source callers when those capabilities are rebuilt. Do not manufacture passing outcomes or retain compatibility implementations for retired words.

## Temporary acceptance

Run `scripts/l-check`. The supervised `hello` stage checks hello-world source and compiler behavior, real standalone App execution including [Greet](demo/greet/main.l), rejection of runtime effects, selected core Print and frozen logemes. Use the pinned tools and existing subprocess deadlines. Report this as the **temporary hello-world gate**.

The old unfiltered, tagged-native, website, and runtime suites are outside this gate. Retained compiler suites may exercise capabilities outside the executable boundary. Do not skip tests inside the selected gate or claim unrun suites passed. `scripts/l-ci acceptance`, `native` and `check` are not completion requirements for this reset. Publication stays disabled; do not push, deploy, publish or dispatch workflows without authorization.

## Source and compiler design

Read scoped instructions in [lyger](lyger/AGENTS.md), [logiceme](logiceme/AGENTS.md), [cmd/l](cmd/l/AGENTS.md), and [builtins](builtins/AGENTS.md) before changing them. The [architecture](docs/architecture.md) and [build guide](docs/cli-build.md) describe the current reset boundary.

Preserve source-unit ownership, lexical scope, typed parameters, once-only evaluation and provenance. Keep explicit imports confined to their selected provider/root. No CWD fallback, mirrored resources or second resolver. The compiler uses embedded assets or one complete `--assets` provider without changing CWD.

Follow the [authored-name and alias contract](docs/spec/names-and-scope.md#possessives-and-member-lookup) and [complete-family contract](docs/spec/definitions.md#inflection-declarations). Dot-qualified authored names reject, including declarations and import aliases. Preserve dots in data, paths, native/template contents and internal identities. Noun families require four forms, verb families five, with at least one expanded derived form different from the root case-insensitively. These rules include private, core and imported source. Aliases inherit only by removing qualification from an unchanged, validated canonical root. Renames and actor selections require explicit families.

Ordinary value, parameter, result and App labels can stay single names. Call Functions through natural verbs or actors. Check visibility and the caller's complete verb family before following aliases, copies or parameters. Consume all outputs in order. Only No Outputs permits a standalone call. Keep [callable roles](docs/spec/definitions.md#process-function-and-return) on the type in L. Never add a separate invocation word.

Use grammatical possessives or explicitly scoped imports. Prefer one possessive for a declaration. Do not replace dotted qualification with unnecessarily deep ownership chains. Classify each meaning and declare its required forms before choosing construction syntax. Existing source or tests do not prove a word design is correct. Keep configured JSON grammar and frozen AML/logeme interfaces unchanged; do not add compatibility paths or exemptions to the authored-source rules.

Use [l-author-word](.agents/skills/l-author-word/SKILL.md) for source vocabulary, [l-review-words](.agents/skills/l-review-words/SKILL.md) for independent review, [l-acceptance](.agents/skills/l-acceptance/SKILL.md) for the current gate, and [l-frontend-trace](.agents/skills/l-frontend-trace/SKILL.md)/[l-logeme-handoff](.agents/skills/l-logeme-handoff/SKILL.md) for compiler diagnosis. Do not restore deleted libraries to satisfy historical examples.
