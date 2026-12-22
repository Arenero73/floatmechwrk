package floatmech

import (
	"fmt"
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil030 struct{}

func (decIntUtil030 *decimalIntUtil030) convertNumStrToIntegerDecInt(
	decInt *DecimalInt,
	numStr string,
	decimalSeparator string,
	thousandsSeparator string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0003000.go",
		"decimalIntUtil030",
		"convertNumStrToInteger()")

	if decIntUtil030 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntUtil030 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntUtil030' is 'nil'")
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

	err1 = numStrIntDto.SetPureIntDigits(numStr)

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
