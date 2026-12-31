# Applicational Types

These categories describe source and generated-code organization. One standalone App can use core Print and typed Functions.

| Category | Meaning |
| --- | --- |
| App | Application source selected for standalone native compilation |
| Service | Source structure; core Main supplies the App's entry composition |
| Class | Group of generated modules |
| Object | Source-file owner |
| Function | Typed callable composition |
| Attribute, Definition | Compiler construction and implementation records |
| Property, Operation | Native representation records |

Internal categories do not automatically supply source constructors or a runtime.

## Apps

[App](../reference/word-glossary.md#word-type-app) is the standalone compilation target.

### Create and execute an App

Follow the [first program](../guide/first-program.md). Build it with `l build`, then invoke the resulting executable. Do not add source-level lifecycle actions.

## Services

[Service](../reference/word-glossary.md#word-type-service) participates in source organization. The current CLI rejects additional Service libraries; a retained Service declaration does not create a process.

## Classes and Objects

### Class

[Class](../reference/word-glossary.md#word-type-class) groups source modules without introducing a running lifetime.

### Object

[Object](../reference/word-glossary.md#word-type-object) owns file content and its metadata.

### Compose an Object inside nested Classes

Preserve canonical ownership through construction and native projection. Classes cannot inject defaults into file-owned Object metadata. The current tutorial does not claim arbitrary nested compositions are covered by the temporary gate.

## Attributes and Definitions

### Attribute

[Attribute](../reference/word-glossary.md#word-type-attribute) is a retained construction category.

### Definition

[Definition](../reference/word-glossary.md#word-type-definition) records a selected implementation. Its identity is distinct from its word's grammatical role.

## Functions, Properties, and Operations

Declaring a [Function](../reference/word-glossary.md#word-builtin-function) defines a verb with typed inputs, outputs and a Process body. Only a call executes that body. A [Basic App](../guide/definitions.md#call-a-function) can call Functions over Text, finite Number and Truth and pass noncapturing Functions with matching signatures.

For example, suppose Echo accepts and returns Text. Apply can declare `"Replay|-s|-ed|-ing|-er" as Echo` and `"Message" as Text` as its inputs. Given Echo and a message, `Replay Message as "Nested".` calls the supplied Function. `Return Nested.` forwards its result. A single label can hold a Function reference. Calling it requires a [verb family on the selected binding](names-and-scope.md#aliases-and-canonical-identity).

Declare both Inputs and Outputs. Use `No Inputs` or `No Outputs` for an empty side. Headers are checked even for unused Functions. Types and result labels cannot contain runtime reads. Use active or imperative calls. Passive Function calls reject even after `and then`. In actor constructions, every operand supplied by `of` or `using` must match the signature. Each output needs a consumer, including through aliases, callbacks and wrappers. Binding a name consumes one output. A discard pattern or compiler temporary does not.

| Declared outputs | Call in a compatible body |
| --- | --- |
| No Outputs | Use the call as an action. |
| One Number | For a zero-input Read, `Read as "Result".` binds it and `Return a New Reader.` forwards it. `Read.` rejects. |
| Text and Number | For Pair returning its two inputs, ``Pair `hello` and 7 as "Message" and "Count".`` binds both results of one call. `Return Message and Count.` forwards both in declaration order. |

Supply one distinct label per result in order. Copying or aliasing a result preserves its type and reads the stored value once per use without repeating the call. In the same statement, a later clause can forward that result or name it with `Use`. Calling a returned Function requires a complete verb family on the result label or the selected alias. Write ordinary `Create` and `Define` declarations in a preceding statement. Branch locals remain inside their branch. Only a single output can feed one operand. A native tuple or explicit unit counts as one output when declared as such. Every continuing path must return the declared count and types. See [native records](../../builtins/README.md) for Func, Prop and Op.

### Construct a Function in an Object

Core Main composes a Function inside an Object inside a Service, while Basic composes the App. A nested entry calls the selected Main once in its owning module. Main takes no inputs, declares No Outputs and receives the selected Process body. See [core](../../builtins/eng/core.l) and [definitions](definitions.md).

## Sources and witnesses

See [application structures](../../lyger/application_types.go), [construction](../../lyger/construction.go), [workspace projection](../../lyger/workspace_units.go) and the [temporary hello-world gate](../development-harness.md).
