package Lyger

import "github.com/l-programming-language/l/lerrors"

// ValidateStandaloneApp checks the source boundary supported without process
// supervision. App body definitions have already been composed into its book;
// ordered outer instructions must never be discarded when publishing that App.
func (r *CompilationResult) ValidateStandaloneApp() error {
	program, err := r.buildProgram()
	if err != nil {
		return err
	}
	if len(program.Apps) != 1 {
		return lerrors.Unsupported.Errorf("standalone compilation requires exactly one App")
	}
	semantics := r.Compilation.Semantics
	if semantics == nil {
		return lerrors.Internal.Errorf("standalone compilation requires semantic instructions")
	}
	if owner := semantics.appOwners[program.Apps[0]]; owner != nil {
		site := semantics.Declarations[owner].source
		if r.Compilation.Scope.environment(site).enclosingFunction(nil) != nil {
			return site.Span.wrapError(lerrors.Unsupported.Errorf("a Function-local App cannot be the standalone entry"))
		}
	}
	if err := r.Compilation.checkFunctionBodies(); err != nil {
		return err
	}
	var check func([]*instruction) error
	check = func(instructions []*instruction) error {
		for _, current := range instructions {
			if current.Kind == instructionFunction {
				continue
			}
			if current.Kind == instructionAssign && current.Target != nil && current.Target.Record != nil && current.Target.Record.runtimeFunctionAlias && semantics.Aliases[current.Target.Record] != nil {
				target, err := canonicalRecord(current.Target.Record, semantics.Aliases)
				if err != nil {
					return err
				}
				if target.function != nil {
					continue
				}
			}
			if current.Kind == instructionBlock && current.Block != nil {
				if err := check(current.Block.Body); err != nil {
					return err
				}
				continue
			}
			return current.Source.wrapError(lerrors.Unsupported.Errorf("outer-program %s is unsupported without Runtime; only a standalone App body can execute", current.Kind))
		}
		return nil
	}
	if err := check(semantics.Instructions); err != nil {
		return err
	}
	for _, continuation := range semantics.Continuations {
		if err := check(continuation.Body); err != nil {
			return err
		}
	}
	return nil
}

// Check every body in lexical order without recursively emitting dependencies
// or recording an unused definition as part of the generated program.
func (c Compilation) checkFunctionBodies() error {
	c.contractRecorder = nil
	dynamic, err := c.Semantics.runtimeRecords()
	if err != nil {
		return err
	}
	active := make(map[*record]bool)
	for _, fn := range c.definitionFunctions {
		active[fn.Record] = true
	}
	for _, fn := range c.definitionFunctions {
		if _, err := c.functionDefinition(fn, active, dynamic); err != nil {
			return fn.Header.source.Span.wrapError(err)
		}
		active[fn.Record] = true
	}
	return nil
}
