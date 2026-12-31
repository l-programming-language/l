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
Logiceme owns native rendering. Never synthesize Rust calls, bodies, closures
or returns in Go. Preserve frozen interfaces. Never hide executable logic in
Statement, EA or type, name or lifetime atoms.

Keep lexical POS, inflection role, storage category and value type distinct.
Enforce the [complete-family contract](../docs/spec/definitions.md#inflection-declarations)
and [authored-name/alias rules](../docs/spec/names-and-scope.md#possessives-and-member-lookup)
at source registration and binding, including private, core and imported declarations.
Check branch visibility and the binding's complete verb family before following aliases, including actors.
Derive [calls](../docs/spec/definitions.md#process-function-and-return) from FW signatures and grammar.
Preserve selected definitions, distinguish references from calls, sequence actions and consume all outputs in order.
Keep configured grammar, internal identities and literal/native/template bytes intact.
Preserve spans, typed origins, source order and paragraphs through imports and expansion.
Pronouns follow paragraph order regardless of retries. Aliases and descriptors retain
canonical identity and definition-site scope. Allocate typed Process inputs and
intermediates lexically. Never recover them from rendered names or global counters.

Literal pools, semantic memory and ordered instructions have separate ownership.
Publish complete AML views atomically, retaining the full semantic graph. Only
diagnostic views may normalize UUIDs or map order. Explicit file includes remain
confined to the selected provider and dictionary root.

Preserve tests of lexical resolution, imports, assignment, typed construction,
captures and source hierarchy. Never add compatibility aliases, spelling exceptions,
source rewrites or native substitutes to satisfy tests of retired vocabulary.

## Verification

Run the root temporary hello-world gate with pinned tools and existing budgets.
Keep the exact core output, unsupported-effect rejection and frozen logeme bytes.
Native observers must exercise actual generated source without implementing the
operation themselves. Report static checks, generation, native compilation,
execution and unrun suites separately. Recognition alone proves no execution.
