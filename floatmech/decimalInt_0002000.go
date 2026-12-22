package floatmech

import (
	"strings"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntDtoUtil020 struct{}

func (decIntU20 *decimalIntDtoUtil020) setDecimalIntFromNumString(
	decInt *DecimalInt, numStr string, decimalSeparator string, thousandsSeparator string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0002000.go",
		"decimalIntDtoUtil020",
		"setDecimalIntFromNumString()")

	if decIntU20 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU20 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU20' is 'nil'")
	}

	if decInt == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(

			"decInt == nil", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decInt' is a nil pointer")
	}

	if len(numStr) == 0 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStr",
			"",
			"",
			"",
			"numStr = \"\"",
			"Error: Input parameter 'numStr' is an empty string")
	}

	if len(decimalSeparator) == 0 {
		decimalSeparator = "."
	}

	if len(thousandsSeparator) == 0 {
		thousandsSeparator = ","
	}

	idx := strings.IndexAny(numStr, decimalSeparator)

	if idx == -1 {
		// This is an integer.
	} else {
		// This is a floating point value.
	}

	return nil
}
