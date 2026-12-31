# Names, scope, and evaluation state

L resolves names before emitting Rust. Source ownership, lexical scope and canonical identity remain distinct from executable support.

## Declarations and definitions

Quoted labels declare names. Grammar and resolved values determine whether a declaration introduces a value, action, native definition or descriptor. A complete declaration batch publishes atomically; rejection leaves existing bindings intact. Forward local declarations reserve names before lookup can bind an outer meaning.

## Paragraph scope

Four spaces before a paragraph's first code line open a private scope. A physical blank line outside comments or literals ends it. Parent bindings remain visible unless shadowed; private sibling bindings do not.

<a id="public"></a>[Public](../reference/word-glossary.md#word-builtin-public) and <a id="publicly"></a>[Publicly](../reference/word-glossary.md#word-builtin-publicly) publish the selected declaration into its source unit's root without exposing other private members or changing canonical identity.

## Pronouns

<a id="it"></a>[It](../reference/word-glossary.md#word-grammar-word-it), <a id="this"></a>[this](../reference/word-glossary.md#word-grammar-word-this) and <a id="that"></a>[that](../reference/word-glossary.md#word-grammar-word-that) bind the last subject defined in their original paragraph. Mentioning an operand does not change the subject. A new paragraph has no inherited antecedent. In the [basic program](../guide/first-program.md), `The App` selects the App just created.

A pronoun can refer to a source action's typed argument or a named result. Forwarding or aliasing it preserves the selected binding's type and scope. Imported occurrences retain their own paragraph provenance.

## Possessives and member lookup

Use grammatical possessives or explicitly scoped aliases. Dot-qualified authored names are invalid in references, declarations and import aliases, including quoted names and forms. This applies to all authored source, including core, private declarations and imports. Dots in Text, comments, numeric literals, import paths, native code, AML, template slots such as `<@Owner.Member@>` and internal compiler identities retain their separate meanings and bytes. Lookup first checks a complete visible binding, then commits to its canonical owner and member tables. A missing member cannot fall through to an unrelated owner. Nested access does not justify deep declaration ownership; prefer one possessive when declaring a word.

## Aliases and canonical identity

An alias preserves its target's identity, members, signature and descriptors. A local App alias can shadow an outer name. Check visibility before following an alias. Conditional aliases stay in their branch, even for global targets. A local parameter cannot redirect a call through an alias. Within a callable, its type's members can resolve without qualification, as in [Return](definitions.md#process-function-and-return). Private dictionary dependencies stay private.

Only removing qualification from an unchanged canonical root inherits its validated family. Renames need a complete local family. Selecting an actor requires an explicit noun family even with the same spelling. These checks follow the entire alias chain.

These rules apply to imports and local aliases. Check the caller's binding before following its target. For a zero-input Function Read, `a New Reader` calls Read through its declared actor. `Use Reader as "Task|-s|-like|-ing".` gives Task a noun family, so `a New Task` cannot call Read. The declaration `Use Read as "Fetch|-es|-ed|-ing|-er".` permits calls through Fetch or Fetcher. A single label can still hold or forward a reference.

## Evaluation and definite assignment

Expansion preserves once-only evaluation and definition-site bindings. Every continuing path to a read must assign the value. Lyger supplies no defaults, implicit clones or runtime captures.

## Diagnostics

Unresolved references, duplicate publication, cycles and incompatible assignments retain original spans and expanded call-site context. Internal unknown state is not a fallback value.

## Sources and witnesses

See [scope planning](../../lyger/scope.go), [lexical scope](../../lyger/lexical_scope.go), [semantic resolution](../../lyger/semantic_resolution.go) and [publication](../../lyger/publication.go).
