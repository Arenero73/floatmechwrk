package floatmech

import (
	"errors"
	"fmt"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil110 struct{}

func (decIntU110 *decimalIntUtil110) isValidOnErrorDecimalInt(decInt *DecimalInt) (bool, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0011000.go",
		"decimalIntUtil110",
		"isValidOnErrorDecimalInt()")

	if decIntU110 == nil {

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU110 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU110' is 'nil'")
	}

	if decInt == nil {

		return false, errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'decInt' is a nil pointer")
	}

	if decInt.isValid == false {

		return false, errGenericCfg.GetErrorNativeToFunction(
			"decInt.isValid == false",
			"", "", "",
			"isValid flag signals invalid DecimalInt object",
			"Error: This DecimalInt object (decInt) is invalid.\n"+
				"Re-initialize this DecimalInt object.")
	}

	if decInt.absValDecimalInt == nil {

		decInt.isValid = false

		return false, errGenericCfg.GetErrorNativeToFunction(
			"decInt.absValDecimalInt == nil",
			"", "", "",
			"Internal member variable decInt.absValDecimalInt *big.Int == nil",
			"Error: This DecimalInt object (decInt) is invalid.\n"+
				"Re-initialize this DecimalInt object.")

	}

	if decInt.tenToExponent == nil {

		decInt.isValid = false

		return false, errGenericCfg.GetErrorNativeToFunction(
			"decInt.tenToExponent == nil",
			"", "", "",
			"Internal member variable decInt.tenToExponent *big.Int == nil",
			"Error: This DecimalInt object (decInt) is invalid.\n"+
				"Re-initialize this DecimalInt object.")

	}

	// If Decimal Separator Runes are empty,
	// reset to default USA Decimal Separator.
	if decInt.decimalSeparatorRunes == nil ||
		len(decInt.decimalSeparatorRunes) == 0 {

		decInt.decimalSeparatorRunes = make([]rune, 1)

		decInt.decimalSeparatorRunes[0] = '.'
	}

	// If Thousands Separator is empty,
	// reset to default USA Thousands Separator.
	if decInt.thousandsSeparatorRunes == nil ||
		len(decInt.thousandsSeparatorRunes) == 0 {

		decInt.thousandsSeparatorRunes = make([]rune, 1)

		decInt.thousandsSeparatorRunes[0] = ','
	}

	var isIntDtoInvalid bool
	var invalidErrMsg string

	if decInt.numValueType == nil ||
		!decInt.numValueType.IsValidNoError() {

		isIntDtoInvalid = true

		invalidErrMsg = "decInt.numValueType is Invalid!\n" +
			"decInt.numValueType is either nil or 'Is Not Valid'\n" +
			"Error: This DecimalInt object (decInt) is invalid.\n" +
			"Re-initialize this DecimalInt object."

	} else if !decInt.numValueType.IsInteger() &&
		!decInt.numValueType.IsFloatingPoint() {

		isIntDtoInvalid = true

		invalidErrMsg = fmt.Sprintf("decInt.numValueType contains an invalid value!\n"+
			"decInt.numValueType = %v\n"+
			"Error: This DecimalInt object (decInt) is invalid.\n"+
			"Re-initialize this DecimalInt object.",
			decInt.numValueType.String())

	} else if decInt.numSignType == nil ||
		!decInt.numSignType.IsValidNoError() {

		isIntDtoInvalid = true

		invalidErrMsg = "decInt.numSignType is Invalid!\n" +
			"decInt.numSignType is either nil or IsValid() == false\n" +
			"Error: This DecimalInt object (decInt) is invalid.\n" +
			"Re-initialize this DecimalInt object."
	}

	if isIntDtoInvalid {

		var err1 error

		err1 = new(decimalIntUtil080).setDecIntInvalid(decInt)

		return false, errors.Join(errGenericCfg.GetErrorNativeToFunction(
			"",
			"", "", "",
			invalidErrMsg,
			"Error: DecimalInt object is judged 'invalid'.\n"+
				"decInt (DecimalInt object) has been set to Empty and Invalid"), err1)
	}

	return true, nil
}
