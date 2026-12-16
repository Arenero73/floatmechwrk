package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil080 struct{}

func (decIntUtil80 *decimalIntUtil080) setDecIntInvalid(decInt *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0008000.go",
		"decimalIntUtil080",
		"setDecIntInvalid()")

	if decIntUtil80 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil80 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntUtil80' is 'nil'")
	}

	if decInt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decInt' is a nil pointer")
	}

	err := new(decimalIntUtil090).setDecIntZeroAndValid(decInt)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntUtil090",
			"setDecIntZeroAndValid(decInt)",
			"",
			"",
			err)
	}

	decInt.isValid = false

	return nil
}
