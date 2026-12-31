# Definitions and extensibility

L extends vocabulary through declarations, source actions, descriptors and native-backed definitions. Typed arguments and source ownership constrain each mechanism. Arbitrary English is not executable.

## Create, Define, and Describe

<a id="create"></a>[Create](../reference/word-glossary.md#word-builtin-create) introduces a value or lexical action. <a id="define"></a>[Define](../reference/word-glossary.md#word-builtin-define) supplies a value or native-backed definition. <a id="describe"></a>[Describe](../reference/word-glossary.md#word-builtin-describe) associates an adjective with nominal targets and constructor or wrapper rules. Active/passive grammar and resolved ownership determine the declaration site.

Lyger checks a declaration’s label and both sides of an alias before publishing any binding. Labels can specify ownership and visibility. Negation, actor constructions and Output or Error reads cannot qualify a label or turn an alias into a call. Expansion preserves definition-site identities and spans.

### Declaration roles and identity

In the maintained English grammar, `Define "Word|-s|-like|-ing" as` followed by a complete backtick-delimited `<DEF>…<DEF>` literal declares a noun lexical definition. `Define "Act|-s|-ed|-ing|-or" to` with such a literal declares a verb lexical definition. `Create "Act|-s|-ed|-ing|-or" for ...` declares a source action. These illustrative headers require an appropriate body. The declaration form determines the family: `as` also participates in value bindings and Function construction, so it does not universally mean noun registration. Complete framing alone does not establish that the native body is valid.

A named Function and its five-form verb share one identity. A plain label can store or forward the reference. Calling through a parameter, result, copy or alias requires a complete verb family on that binding. Only [unqualifying the unchanged canonical root](names-and-scope.md#aliases-and-canonical-identity) inherits a family.

Use the verb in a clause. To call a Function by construction, select its objective form (the actor), even without `New`. Shared spelling is valid when the grammar selects that role. A noun alias of the actor needs its own noun family and cannot call the Function. Neither a modifier nor a signature grants invocation permission. Descriptors register nominal targets separately. Passive forms do not become descriptors or actors.

See [registration](../../lyger/registration.go), [Function binding](../../lyger/binding.go), and the [Function identity](../../lyger/function_invocation_words_test.go) and [modifier homonym](../../lyger/word_library_pos_test.go) witnesses. The [authoring convention](../guide/definitions.md#organize-words-by-meaning-and-grammatical-role) governs design choices without changing these rules.

## Source actions

Print uses Process and private Log. Start and Execute remain declared but require unavailable lifecycle effects. Actions check argument count and nominal type. In a Function or a source action, a unary action runs once per coordinated operand in source order. A multi-input action receives its arguments together. Unsupported qualifiers reject before expansion. Explicit and implicit forwarding evaluate each supplied operand once, in order, when the action runs. Two separate calls still run twice. References retain their definition-site bindings and diagnostics identify the call. Cyclic expansion rejects. See [Function calls](applicational-types.md#functions-properties-and-operations).

## Inflection declarations

Every authored noun family requires exactly four bar-separated forms: root, plural, descriptive and active. Every authored verb family requires exactly five: root, active, passive, applicative and objective. Source actions and named Function invocation words are verb families. Missing, empty, malformed or surplus forms reject before publication. No forms are inferred or padded. This applies to public and private declarations, core, imported source and explicitly declared alias families. Configured JSON grammar vocabulary keeps its existing schema and forms.

One leading hyphen appends a suffix. Each additional hyphen removes one trailing root byte before appending. Each expanded form must remain a word: comment delimiters (`***`), possessive endings and trailing commas reject. At least one derived form must differ from the root case-insensitively; other forms may share spellings. Thus `Read|-s|-|-ing|-er` has a valid shape, while `Read|-|-|-|-` is an invalid all-identical family. See [lexical rules](lexical-structure.md#vocabulary-and-inflection) for expansion and lookup.

Ordinary value, parameter and result labels, and names of non-callable applicational values such as Apps, do not declare word families and may remain single names. Their exemption does not make an incomplete noun or verb declaration valid. Function-value storage follows the distinction in [declaration roles](#declaration-roles-and-identity); renaming an invocation or selecting an actor alias requires an explicit complete family under the [alias rules](names-and-scope.md#aliases-and-canonical-identity).

`Start|-s|-ed|-ing|-er` produces Start, Starts, Started, Starting and Starter. `Execute|-s|-d|--ing|--or` trims the final e for Executing/Executor. The requested role must belong to the selected word, including configured operations. In passive position Run admits `Worker is run` and `Worker is Ran`. Runner, Runs and Running reject there. Neither grammatical form permits running a worker in a standalone App.

## Descriptors and constructors

When the selected construction header starts with an unscoped Label, that slot names its result, regardless of spelling. Transparent source forwarding inherits this contract, including zero-operand constructors and descriptor replacements. Multi-stage compositions require explicit results. Scoped pattern and iteration labels keep their binding roles; forwarding preserves App capture rejection.

Descriptors bind nominal identities to construction rules, applied in authored order. A replacement constructs directly from typed formals and fixed operands. A [wrapper](../guide/native-definitions.md#compose-a-wrapper) names the base result and preserves its evaluation. Same-named private declarations remain distinct. Aliases preserve identity. Missing constructors and recursive expansion reject.

The [authoring guide](../guide/definitions.md#compose-a-source-action) describes source actions and grammatical design. <a id="new"></a>[New](../reference/word-glossary.md#word-builtin-new) selects construction, <a id="generic"></a>[Generic](../reference/word-glossary.md#word-builtin-generic) participates in source composition and Public controls visibility. None infers Rust lifetimes or generic arguments.

## Process, Function, and Return

<!-- example:definitions-callable-core -->

[Process](../reference/word-glossary.md#word-builtin-process) composes ordered Syllables through W. Typed Inputs stay inside their pattern or iteration [body](../guide/native-definitions.md#keep-branch-data-inside-its-process). A Process has no callable outputs or capture runtime.

A callable noun defines an operation through FW. Its Func record binds Key, Inputs and Outputs to distinct Text, Props and Texts slots, respectively, with one Process body. Slot names can vary. Descriptors must preserve this structure. An FW fragment alone grants no call permission.

Lyger applies the selected operation through KY. Verb and actor calls evaluate arguments once in order. A zero-input actor takes no operands from its enclosing action. Grouping leaves [required outputs](applicational-types.md#functions-properties-and-operations) unconsumed.

Return ends the current path through a [Results slot](#typed-slots). Lyger checks each transfer against the enclosing signature, including through helpers. An unqualified transfer in a nested action requires the same callable constructor at its declaration and use. Explicit `Function's Returning` keeps its definition even when the action runs in a different callable type. Calling another Function leaves the caller's path open.

Native Function constructors accept explicit generic parameters before the signature. Transparent forwarding inherits remaining parameters and evaluates operands once in order without cloning. Each declaration owns its body and inputs even in a shared sentence. Rust checks moves and borrows.

<!-- example:main-descriptor -->

Each `It describes` refines Main. `New Basic App` selects a Main Service containing an Object with a Function that takes no inputs and supplies no outputs. A standalone Main Service remains structural. Methods, overloads and variadic signatures remain unsupported.

## Framing and escaping

Source definitions use backtick Text with one complete outer `<DEF>…<DEF>` pair. Both markers are spelled `<DEF>`, and neither is an XML closing tag. Interior/incomplete markers remain exact ordinary Text. The [framing helper](../../lyger/definition_bindings.go) inspects quoted/unquoted frames without decoding bodies or validating glyphs. Explicit internal template parsing accepts markerless interiors and rejects malformed, empty or nested definitions. Those internal interfaces do not remove source backticks.

A body may be one expression, a JSON string array representing a word, or an array of word arrays. Expanded display and template parsing decode quote, backslash and backtick escapes once at their respective boundaries. Lexeme storage preserves encoding and quote presence. Native escapes such as `\n` survive, and arguments are not decoded again.

## Typed slots

`<@Name|Type@>` declares a typed slot, and `<@Name@>` references an instantiated definition. Compatible repetitions share one ordered formal. Conflicting declarations reject. Native slot labels use the [internal identifier validator](lexical-structure.md#names-possessives-and-qualification). Its internal dotted forms do not permit dot-qualified authored L names. Target-language identifier validation is separate.

| Binding kind | Data |
| --- | --- |
| Text | Unquoted scalar bytes, safely encoded for native use |
| Number | Finite binary64 with native `f64` typing |
| Truth | Boolean scalar |
| Null | Explicit native display atom, not a null pointer |
| Syllable | Instantiated expression |
| Syllables | Ordered expressions with preserved cardinality |
| Props | Typed native property records |
| Texts | Ordered native type/output text collection |
| Type | Native type atom or selected source type declaration, retaining its dependency |
| Results | The enclosing call’s declared outputs, rendered as `()` for No Outputs, the value for one or an ordered tuple for several |
| Atoms | Ordered scalar/name/reference arguments, never an executable body |
| Label | Validated result identifier, distinct from an assignment target |
| Definition | Instantiated definition with identity and grouping |

A transfer verb takes a single `Results` slot, used once in the Statement of a `BOD^E` leaf. It requires an enclosing callable at expansion. Lyger trusts this declaration for [control flow](control-flow.md#exit-and-return). The leaf must actually return. Rust checks native types.

Thing slots accept Text, Number, Truth and Null without string conversion. Core Log takes Text. Preserve [ownership](values.md#conversion-and-aliasing-boundaries) and keep runtime policy out of native leaves.

Templates with slots require fixed glyph and field names. Grouping preserves slot checks, identity and dependencies. Local results cannot shadow inputs or earlier results, even with explicit native labels.

A [dynamic call](../guide/native-definitions.md#apply-a-selected-native-function) requires a typed binding with a complete verb family. Slots cannot select callees. Raw Rust function pointers can be stored, forwarded or returned to Rust, but cannot authorize calls in L. A fixed host call can use a bare name when no visible binding can capture it. Qualify the path (`self::job`) otherwise. Checked Label slots bind patterns only in their own body and results after initialization.

Definition arguments use a finite binary64 encoder.
It emits the shortest round-trip decimal with an explicit `_f64` suffix,
preserving negative zero and the parsed value's rounding. Integral, leading-plus
and hexadecimal floating-point spellings therefore become valid Rust expressions.
Number in a Thing slot uses the same encoding. Native fragments and integers
remain opaque. Malformed/overflowing definition arguments retain contextual
Syntax errors and native parse causes; stored nonfinite primitives remain Unsupported.

Text scalar encoding protects backend delimiters, metadata separators, repeated
spaces and Lucid openers with Rust escapes. Definition arguments, including Text
in Thing slots, use that boundary. Literal storage, source rendering, raw definitions and
completed AML are not rewritten. Unknown kinds, incompatible types, missing
bindings, invalid native names and malformed compositions reject. Explicit native
fragments retain target-dependent meaning.

## Composition and source ownership

`^` integrates a child, `*` combines siblings and parentheses group compositions. Assembly order does not promise universal runtime evaluation order. Func/Prop/Op records, imports and children retain their source-file owner. Classes cannot inject defaults into Objects.

Glyph-local Lifetimes/GenericTypes accept native String-list interiors only on FW/HY/MY declarations and Y/named-KY applications, with their explicit absence/blank rules. They are not L generics, Func/Prop/Op fields, inferred ownership or inherited settings. Rust rejects Deferred metadata, even false. Scheduling implies neither scope-exit cleanup nor hidden continuations.

Core Objective preserves native-composition grouping. This is not an L collection literal or a general runtime-order guarantee.

## Sources and witnesses

Sources: [core](../../builtins/eng/core.l), [parser/encoder](../../lyger/definition_bindings.go), [argument kinds](../../lyger/definition_kinds.go), [construction](../../lyger/construction.go), [actions](../../lyger/instructions.go), [lexical forms](../../lyger/lexical_types.go), [Rust inputs](../../builtins/README.md). Witnesses: [composition](../../lyger/definition_test.go), [framing](../../lyger/definition_framing_test.go), [slot names](../../lyger/definition_slot_names_test.go), [actions](../../lyger/action_definition_test.go), [descriptor identity](../../lyger/paragraph_descriptor_identity_test.go).
