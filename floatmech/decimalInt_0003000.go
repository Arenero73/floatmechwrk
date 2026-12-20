package floatmech

import (
	"fmt"
	"math/big"
	"strings"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil030 struct{}

func (decIntUtil030 *decimalIntUtil030) setDecimalIntFromNumStr(
	decInt *DecimalInt,
	numStr string,
	decimalSeparator string,
	thousandsSeparator string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0003000.go",
		"DecimalInt",
		"CloneOnError()")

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

	numComponents := strings.Split(numStr, decimalSeparator)

	if len(numComponents) == 0 || len(numComponents) > 2 {

		return errGenericCfg.GetErrorInputParameterOutOfRange(
			fmt.Sprintf("numStr = %s", numStr),
			"", "", "",
			"Invalid method input parameter 'numStr'",
			"Error: 'numStr' contains more than one decimal separator!")

	}

	var err1 error

	if len(numComponents) == 1 {

		numStrIntDto := new(NumStrIntDto)

		err1 = numStrIntDto.SetPureIntDigits(numComponents[0])

		if err1 != nil {
			return errGenericCfg.GetErrorFromFunctionCall(
				"NumStrIntDto",
				"SetPureIntDigits(numComponents[0])",
				"",
				"",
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

		decInt = new(decimalIntUtil100).getInvalidDecimalInt()

		decInt.absValDecimalInt = big.NewInt(0)

		decInt.absValDecimalInt.SetString(pureNumStr, 10)

		decInt.tenToExponent = big.NewInt(0)

		decInt.thousandsSeparatorRunes = []rune(thousandsSeparator)

		decInt.decimalSeparatorRunes = []rune(decimalSeparator)

		decInt.numValueType.SetInteger()

		decInt.numSignType.SetInvalidNumericSign()

		// TODO Fix Numeric Sign
	}

	// TODO Add processing for

	return nil
}
