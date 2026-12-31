package Lyger

import (
	"errors"
	"strings"
	"testing"

	"github.com/l-programming-language/l/lerrors"
)

// A distinct source constructor has the same Rust signature but owns different
// Return compositions. Its marker must survive every accepted transfer.
func functionContractSource() string {
	return strings.Replace(alternateConstructor, "Alternate", "Routine", 1) +
		"Define any Routine's \"Return|-s|-ed|-ing|-er\" to `<DEF>BOD^E{|Statement: ~return /* selected Routine */ <@Statement|Results@>;~|}<DEF>`.\n\n" + identityFunction +
		"    Publicly create \"Respond|-s|-ed|-ing|-er\" as a New Routine with Inputs of \"Value\" as Text and Outputs of Text.\nReturn Value.\n\n"
}

func TestFunctionConstructorContractRejectsStaticSubstitution(t *testing.T) {
	prefix := functionContractSource()
	for name, source := range map[string]string{
		"callback": functionSource("Apply|--ies|--ied|-ing|--ier", "\"Replay|-s|-ed|-ing|-er\" as Echo", "Text", "Replay `value` as \"Result\".\nReturn Result.") + "Apply Respond as \"Selected\".\n",
		"return":   "    Publicly create \"Select|-s|-ed|-ing|-or\" as a New Function with No Inputs and Outputs of Echo.\nReturn Respond.\n",
		"List":     "Define \"callbacks\" as a New List of Echo.\nPut Respond in callbacks.\n",
		"Map":      "Define \"callbacks\" as a New Map of Echo.\nPut Respond in callbacks as `key`.\n",
		"Pointer":  "Define \"saved\" as a New Pointer of Echo.\nPut Respond in saved.\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := compileFunctionPlan(t, prefix+source); !errors.Is(err, lerrors.TypeMismatch) {
				t.Fatalf("different Function constructor contract accepted: %v", err)
			}
		})
	}
}

func TestFunctionReturnRejectsDifferentConstructorContract(t *testing.T) {
	prefix := functionContractSource()
	index := strings.LastIndex(prefix, "Return Value.")
	source := prefix[:index] + "Publicly create \"Finish|-es|-ed|-ing|-er\" for Returning any Text.\n" + prefix[index:] +
		"    Publicly create \"Relay|-s|-ed|-ing|-er\" as a New Function with Inputs of \"Value\" as Text and Outputs of Text.\nFinish Value.\n"
	if _, err := compileFunctionPlan(t, source); !errors.Is(err, lerrors.TypeMismatch) || !strings.Contains(err.Error(), "Return belongs to a different Function constructor contract") {
		t.Fatalf("word expansion substituted its caller's Return definition: %v", err)
	}
}
