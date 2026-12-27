# Working on Lyger

Read root [instructions](../AGENTS.md), [architecture](../docs/architecture.md),
[definition semantics](../docs/spec/definitions.md) and
[development guidance](../docs/development-harness.md). Use frontend tracing for
compiler diagnosis and word authoring/review for vocabulary design.

Core loads directly from `builtins/<language>/core.l`. The bundled dictionary
registry is empty. Preserve selected-provider isolation and source ownership;
do not restore Storage, prelude or other removed libraries to satisfy old tests.
The CLI builds one standalone App with core Print and [typed Functions](../docs/spec/applicational-types.md#functions-properties-and-operations).

## Frontend boundaries

Lyger owns grammar, bindings, types, paragraph activation, definite assignment,
captures and source composition. Grammatical instructions such as If/Else and
Create lower through frozen AML interfaces; they need no library implementation.
Authored words retain their selected definitions.
Logiceme owns native rendering. Do not generate Function bodies, closures,
invocations or returns in Go strings, Statement or EA. Native type/name/lifetime
atoms contain no executable body. Preserve approved logeme interfaces.

Keep lexical POS, inflection role, storage category and value type distinct.
Enforce the [complete-family contract](../docs/spec/definitions.md#inflection-declarations)
and [authored-name/alias rules](../docs/spec/names-and-scope.md#possessives-and-member-lookup)
at source registration and binding, including private, core and imported declarations.
Check branch visibility and the caller's verb family before following aliases,
including actor construction. Use the selected type's [callable roles](../docs/spec/definitions.md#process-function-and-return).
Keep references distinct from calls, sequence action steps and consume every output in order.
Preserve configured JSON grammar, literal/native/template bytes and internal identities;
do not add spelling-specific exceptions or source rewrites.
Preserve original spans, source order, literal bytes, typed origins and paragraph
identity through imports and expansion. Pronouns follow source order within their
paragraph, independently of resolution retry order. Aliases and descriptors
retain canonical identity and definition-site scope. Explicit typed Process
inputs and intermediates use lexical allocation, never rendered-name recovery or
global temporary counters.

Literal pools, semantic memory and ordered instructions have separate ownership.
Publish complete AML views atomically, retaining the full semantic graph. Only
diagnostic views may normalize UUIDs or map order. Explicit file includes remain
confined to the selected provider and dictionary root.

Preserve generic compiler coverage for lexical resolution, imports, assignment,
typed construction, captures and source hierarchy. Static framing and grammatical
role checks do not establish generation, native compilation or execution. Recognition does not prove a
construct can execute without removed support. Tests of deleted vocabulary are
not requirements for rebuilding it. Do not retain compatibility aliases, source
rewrites or hardcoded native substitutes to make them pass.

## Verification

Run the root temporary hello-world gate with pinned tools and existing budgets.
Keep the exact core output, unsupported-effect rejection and frozen logeme bytes.
Native observers must exercise actual generated source without implementing the
operation themselves. Report source analysis, generation, compilation and runtime
execution separately, including unrun suites.
