# Operations and control flow

Within a standalone App, Functions and expanded actions can sequence calls. Runtime-dependent top-level control flow rejects.

## Sequencing and evaluation order

Each action joined by <a id="and"></a>[and](../reference/word-glossary.md#word-grammar-word-and) <a id="then"></a>[then](../reference/word-glossary.md#word-grammar-word-then) keeps its own statement, prerequisites and source order, including inside reused actions. Arguments evaluate once. A statement sequence cannot supply a single value.

Negated actions, `Print No Text` and actions joined by <a id="or"></a>[or](../reference/word-glossary.md#word-grammar-word-or) reject before lowering, including through aliases and wrappers. Conditions can still use negation, descriptor targets can use `or`, and signatures can declare No Inputs or No Outputs.

## Assignment

The [basic program](../guide/first-program.md) uses <a id="is"></a>[is](../reference/word-glossary.md#word-grammar-word-is) to bind static Text for Print. [Function results](applicational-types.md#functions-properties-and-operations) bind in the caller's scope. Reads require definite assignment. Runtime capture and Output snapshots remain unavailable.

## Comparisons

The grammar recognizes <a id="equal"></a>[Equal](../reference/word-glossary.md#word-grammar-word-equal) for equality, <a id="less"></a>[Less](../reference/word-glossary.md#word-grammar-word-less) and <a id="greater"></a>[Greater](../reference/word-glossary.md#word-grammar-word-greater) for numeric order, and <a id="not"></a>[Not](../reference/word-glossary.md#word-grammar-word-not) for negation. Comparisons require compatible operands. <a id="have"></a>[Have](../reference/word-glossary.md#word-grammar-word-have) does not enable runtime failure inspection.

## Selection

<a id="if"></a>[If](../reference/word-glossary.md#word-grammar-word-if), <a id="else"></a>[Else](../reference/word-glossary.md#word-grammar-word-else) and <a id="otherwise"></a>[Otherwise](../reference/word-glossary.md#word-grammar-word-otherwise) retain paragraph boundaries and clause adjacency through expansion. Calls in a conditional branch execute only when that branch is selected.

## Iteration and collection operations

No bundled Storage traversal or iteration words remain. <a id="while"></a>[While](../reference/word-glossary.md#word-grammar-word-while) recognition and native iteration templates do not establish general source loops, break/continue or runtime collection updates.

## Arithmetic and native calculations

Number literals do not introduce general infix arithmetic syntax. D/E native calculations and G/I selection retain their separate [logeme contracts](../../builtins/README.md). Source words must compose policy explicitly.

## Show and output

Show and captured Output inspection are unavailable. Core Print accepts Text and writes it followed by one newline from the standalone App. See the [first program](../guide/first-program.md).

## Exit and Return

Return supplies the enclosing Function's typed results. Reaching the end of a value-returning Function without returning them rejects. Runtime Exit is unavailable.

## Sources and witnesses

See [grammar](../../lexicon/eng/grammar.json), [instruction construction](../../lyger/instructions.go), [definitions](definitions.md) and [execution](execution.md). Historical runtime tests are outside the temporary gate.
