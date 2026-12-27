# Write native-backed definitions

Compose library algorithms in L and keep each native leaf to one bounded call, operator, projection, constructor, pattern or return. Lyger lowers grammatical control flow and bindings through frozen AML interfaces. These compiler instructions do not require library implementations.

## Start from the existing foundation

[Core](../../builtins/eng/core.l) supplies Process, Function, Main, Basic and Print. Return belongs to the selected Function constructor. Print composes a Process using its private Log action, whose native body performs one `println!` call.

Before adding a leaf, identify the missing target operation, the typed inputs and result, and the policy that remains in L. Inspect any native callee: a single call to a new helper can conceal an entire algorithm.

## Keep branch data inside its Process

A Process supplies a composition body. Typed inputs and intermediate labels belong to that body and must remain distinct through repeated and nested use. Preserve once-only operand evaluation and definition-site binding. A Process is not a callable output or a capture runtime.

## Compose a wrapper

A wrapper retains its canonical base, operands and result. State moves, borrows, evaluation order and failure behavior. Never clone implicitly or rely on fixed generated names.

## Typed slots cross an encoding boundary

Native definitions use a complete backtick-delimited `<DEF>…<DEF>` frame. [Typed slots](../spec/definitions.md#typed-slots) carry checked values, names, types and selected compositions through existing AML fields. A Label, a native Type and a Process body are different roles.

Text is encoded safely for native use, and Number uses finite binary64 encoding. Keep source bytes, source provenance and explicit ownership. Native syntax does not become authored L syntax.

## Apply a selected native Function

Read takes one native `f64`. Exercise calls it and returns the result.

<!-- example:native-function -->

As bare operands, `Read` and `Reader` pass a reference. Both `a New Reader of 7` and `Reader of 7` call Read. Construction requires the actor, so `a New Read of 7` and `Read of 7` reject here. A [renamed verb](../spec/names-and-scope.md#aliases-and-canonical-identity) needs its own five forms. The selected type supplies the [call template](../spec/definitions.md#typed-slots).

## Read a complete backend witness

The [declaration/evaluation witness](../../logiceme/testdata/lucid/declaration-evaluation.aml.txt) illustrates the backend interface. [Alphabet and composition](../reference/logemes/alphabet.md) explains the glyphs. Generation, native compilation and execution are distinct observations; a retained witness does not establish a fresh test result.

## Stay inside the approved surface

The eighteen Rust segments and four logeme templates are frozen. Preserve their bytes and interfaces. Lifetime/generic inputs are glyph-local native inputs, not new Func/Prop/Op fields or inherited defaults. Deferred metadata rejects.

Do not hide executable algorithms or Function bodies in Statement, EA, opaque closures or native helpers. The [builtin](../../builtins/CONTRACTS.md), [Rust](../../builtins/README.md) and [AML](../../logiceme/AML.md) contracts define the retained surface. Runtime reconstruction is separate work in L.
