package floatmech

import (
	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil090 struct{}

func (decIntUtil90 *decimalIntUtil090) setDecIntZeroAndValid(
	decInt *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0009000.go",
		"decimalIntUtil090",
		"setDecIntZeroAndValid()")

	if decIntUtil90 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil90 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntUtil90' is 'nil'")
	}

	if decInt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decInt' is a nil pointer")
	}

	decInt = new(decimalIntUtil100).getDecIntZeroAndValid()

	return nil
}
