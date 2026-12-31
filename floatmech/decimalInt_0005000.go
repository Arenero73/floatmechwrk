package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type decimalIntUtil050 struct{}

func (decIntU050 *decimalIntUtil050) convertNumStrFloatDtoToDecInt(
	decInt *DecimalInt, numStrFloatDto *NumStrFloatDto) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0005000.go",
		"decimalIntUtil050",
		"convertNumStrFloatDtoToDecInt()")

	if decIntU050 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU050 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU050' is 'nil'")
	}

	if decInt == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decInt' is a nil pointer")
	}

	if numStrFloatDto == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"numStrFloatDto", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStrFloatDto' is a nil pointer")
	}

	// convertedDecInt := new(decimalIntUtil100).getDecIntZeroAndValid()

	return nil
}
