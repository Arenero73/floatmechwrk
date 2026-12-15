package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type decimalIntDtoUtil040 struct{}

func (diDtoU40 *decimalIntDtoUtil040) cloneInto(source *DecimalInt, dest *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0002000.go",
		"decimalIntDtoUtil040",
		"cloneInto()")

	if diDtoU40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"diDtoU40 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver is 'nil'")
	}

	if source == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source == nil", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'source' is a nil pointer")
	}

	if dest == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source == nil", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'source' is a nil pointer")
	}

	return nil
}
