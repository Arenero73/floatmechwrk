package floatmech

import (
	"fmt"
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

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator",
			"",
			"",
			"",
			"decimalSeparator = \"\"",
			"Error: Input parameter 'decimalSeparator' is an empty string")
	}

	if len(thousandsSeparator) == 0 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparator",
			"",
			"",
			"",
			"thousandsSeparator = \"\"",
			"Error: Input parameter 'thousandsSeparator' is an empty string")

	}

	idx := strings.IndexAny(numStr, decimalSeparator)

	var err2 error

	if idx == -1 {
		// This is an integer.
		err2 = new(decimalIntUtil030).convertNumStrToIntegerDecInt(decInt, numStr, decimalSeparator, thousandsSeparator)

		if err2 != nil {

			return errGenericCfg.GetErrorFromFunctionCall(
				"decimalIntUtil030",
				"convertNumStrToIntegerDecInt(decInt, numStr, decimalSeparator, thousandsSeparator)",
				fmt.Sprintf("numStr = '%s'\n"+
					"decimalSeparator = '%s'\n"+
					"thousandsSeparator = '%s'", numStr, decimalSeparator, thousandsSeparator),
				"",
				err2)
		}

		// Done decInt set as integer value
		return nil

	} else {
		// This is a floating point value.

	}

	return nil
}
