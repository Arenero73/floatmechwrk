package floatmech

import (
	"fmt"
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil030 struct{}

func (decIntU030 *decimalIntUtil030) convertNumStrToIntegerDecInt(
	decInt *DecimalInt,
	numStr string,
	decimalSeparator string,
	thousandsSeparator string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0003000.go",
		"decimalIntUtil030",
		"convertNumStrToInteger()")

	if decIntU030 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU030' is 'nil'")
	}

	if decInt == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decInt' is a nil pointer")
	}

	if len(numStr) == 0 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStr' is an empty string")

	}

	if len(decimalSeparator) == 0 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparator' is an empty string")

	}

	if len(thousandsSeparator) == 0 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			"thousandsSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'thousandsSeparator' is an empty string")

	}

	var err1 error

	numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	err1 = numStrIntDto.SetPureIntDigits(numStr, "", thousandsSeparator)

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"SetPureIntDigits(numStr)",
			"",
			"",
			err1)
	}

	var ok bool

	ok, err1 = numStrIntDto.IsValidOnError()

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"numStrIntDto.IsValidOnError()",
			"numStrIntDto is invalid",
			"numStrIntDto creation from 'numStr' failed",
			err1)
	}

	pureNumStr := string(numStrIntDto.intDigitsAbsValueRunes)

	if len(pureNumStr) == 0 {

		return errGenericCfg.GetErrorNativeToFunction(
			"pureNumStr",
			"", "", "",
			"NumStrIntDto failed to convert\n"+
				"as Pure Number String",
			"Error: numStrIntDto.SetPureIntDigits(numComponents[0])")
	}

	decInt = new(decimalIntUtil100).getDecIntZeroAndValid()

	_, ok = decInt.absValDecimalInt.SetString(pureNumStr, 10)

	if !ok {

		return errGenericCfg.GetErrorNativeToFunction(
			fmt.Sprintf("pureNumStr = '%s'", pureNumStr),
			"",
			"",
			"",
			"decInt.absValDecimalInt.SetString(pureNumStr, 10)\n"+
				"returned ok == false",
			"Error: 'pureNumStr' is invalid")
	}

	// Set tenToExponent to zero, because this is an
	// integer
	decInt.tenToExponent = big.NewInt(0)

	decInt.thousandsSeparatorRunes = []rune(thousandsSeparator)

	decInt.decimalSeparatorRunes = []rune(decimalSeparator)

	decInt.numValueType.SetInteger()

	decInt.numSignType, err1 = numStrIntDto.GetNumericSignType()

	if err1 != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumStrIntDto",
			"numStrIntDto.GetNumericSignType()",
			"",
			"",
			err1)
	}

	return nil
}

func (decIntU030 *decimalIntUtil030) convertNumStrToNumStrFracDto(
	numStr string,
	decimalSeparator string) (*NumStrFracDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0003000.go",
		"decimalIntUtil050",
		"convertNumStrToNumStrFracDto()")

	numStrFracDto := new(NumStrFracDto).NewNumStrFracDto()

	if decIntU030 == nil {
		return numStrFracDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU030' is 'nil'")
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

func (decIntU030 *decimalIntUtil030) convertNumStrToNumStrIntDto(
	numStr string,
	decimalSeparator string,
	thousandsSeparator string) (*NumStrIntDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0005000.go",
		"decimalIntUtil050",
		"convertNumStrToNumStrIntDto()")

	numStrIntDto := new(NumStrIntDto).NewNumStrIntDto()

	if decIntU030 == nil {
		return numStrIntDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU030' is 'nil'")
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

	err2 := numStrIntDto.SetPureIntDigits(numStr, "", thousandsSeparator)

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

func (decIntU030 *decimalIntUtil030) convertNumStrToNumStrFloatDto(
	numStr string, decimalSeparator string, thousandsSeparator string) (*NumStrFloatDto, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0005000.go",
		"decimalIntUtil050",
		"convertNumStrToNumStrIntDto()")

	numStrFloatDto := new(NumStrFloatDto).NewNumStrFloatDto()

	if decIntU030 == nil {
		return numStrFloatDto, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntUtil030' is 'nil'")
	}

	if len(numStr) == 0 {

		return numStrFloatDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"numStr", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'numStr' is an empty string")

	}

	if len(decimalSeparator) == 0 {

		return numStrFloatDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparator' is an empty string")

	}

	if len(thousandsSeparator) == 0 {

		return numStrFloatDto, errGenericCfg.GetErrorInputParameterOutOfRange(
			"decimalSeparator", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decimalSeparator' is an empty string")

	}

	err := numStrFloatDto.SetNumStrFloat(numStr, decimalSeparator, thousandsSeparator)

	if err != nil {
		return numStrFloatDto, errGenericCfg.GetErrorFromFunctionCall(
			"NumStrFloatDto",
			"SetNumStrFloat()",
			fmt.Sprintf("numStr = %s\n"+
				"decimalSeparator = %s\n"+
				"thousandsSeparator = %s\n", numStr, decimalSeparator, thousandsSeparator),
			"",
			err)
	}

	return numStrFloatDto, nil
}
