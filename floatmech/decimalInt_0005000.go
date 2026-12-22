package floatmech

import (
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil050 struct{}

func (decIntU050 *decimalIntUtil050) convertNumStrToNumStrFracDto(
	numStr string,
	decimalSeparator string) (*NumStrFracDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0005000.go",
		"decimalIntUtil050",
		"convertNumStrToNumStrFracDto()")

	numStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	if decIntU050 == nil {
		return numStrFracDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntUtil030' is 'nil'")
	}

	if len(numStr) == 0 {

		return numStrFracDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStr' is an empty string")

	}

	if len(decimalSeparator) == 0 {

		return numStrFracDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparator' is an empty string")

	}

	var err2 error

	err2 = numStrFracDto.SetPureFracDigits(numStr, decimalSeparator)

	if err2 != nil {

		return numStrFracDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"SetPureFracDigits(numStr, decimalSeparator)",
			"",
			"",
			err2)
	}

	var isValid bool

	isValid, err2 = numStrFracDto.IsValidOnError()

	if err2 != nil {

		return numStrFracDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFracDto",
			"IsValidOnError()",
			"numStrFracDto is invalid",
			"",
			err2)
	}

	if !isValid {

		return numStrFracDto, errGenericCfg.GetErrorNativeToFunction(
			"numStrFracDto",
			"",
			"",
			"",
			"numStrFracDto.IsValidOnError() returned 'false'\n"+
				"but no error was returned",
			"numStrFracDto is invalid")
	}

	return numStrFracDto, nil
}

func (decIntU050 *decimalIntUtil050) convertNumStrToNumStrIntDto(
	numStr string,
	decimalSeparator string,
	thousandsSeparator string) (*NumStrIntDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0005000.go",
		"decimalIntUtil050",
		"convertNumStrToNumStrIntDto()")

	numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	if decIntU050 == nil {
		return numStrIntDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntUtil030' is 'nil'")
	}

	if len(numStr) == 0 {

		return numStrIntDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStr' is an empty string")

	}

	if len(decimalSeparator) == 0 {

		return numStrIntDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparator' is an empty string")

	}

	if len(thousandsSeparator) == 0 {

		return numStrIntDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparator' is an empty string")

	}

	err2 := numStrIntDto.SetPureIntDigits(numStr)

	if err2 != nil {

		return numStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetPureIntDigits(numStr)",
			fmt.Sprintf("numStr = '%s'", numStr),
			"numStrIntDto.SetPureIntDigits() failed",
			err2)
	}

	err2 = numStrIntDto.SetThousandsSeparatorStr(thousandsSeparator)

	if err2 != nil {

		return numStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetThousandsSeparatorStr(thousandsSeparator)",
			fmt.Sprintf("thousandsSeparator = '%s'", thousandsSeparator),
			"numStrIntDto.SetThousandsSeparatorStr() failed",
			err2)
	}

	var isValid bool

	isValid, err2 = numStrIntDto.IsValidOnError()

	if err2 != nil {

		return numStrIntDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"numStrIntDto.IsValidOnError()",
			fmt.Sprintf("numStrIntDto was created from input parameter"+
				"'numStr' = '%s'", numStr),
			"numStrIntDto is invalid",
			err2)
	}

	if !isValid {

		return numStrIntDto, errGenericCfg.GetErrorNativeToFunction(
			"numStrDto.IsValidOnError() = 'false'",
			"",
			"",
			"",
			fmt.Sprintf("numStrIntDto was created from input parameter"+
				"'numStr' = '%s'", numStr),
			"numStrIntDto is invalid")
	}

	return numStrIntDto, nil
}
