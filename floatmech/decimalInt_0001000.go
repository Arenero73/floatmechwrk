package floatmech

import (
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type DecimalInt struct {
	mu                      orderedFloatMechMutex
	isValid                 bool
	isValueZero             bool
	isValuePlusOne          bool
	isValueMinusOne         bool
	absValDecimalInt        *big.Int
	tenToExponent           *big.Int
	decimalSeparatorRunes   []rune
	thousandsSeparatorRunes []rune
	numSignType             *NumericSignType  // Negative or Positive
	numValueType            *NumericValueType // IntegerValue or FloatingPointValue
}

func (decInt *DecimalInt) CloneNoError() *DecimalInt {

	invalidDecInt := new(decimalIntUtil100).getInvalidDecimalInt()

	if decInt == nil {
		return invalidDecInt
	}

	decInt.mu.Lock()

	defer decInt.mu.Unlock()

	clonedDecInt := new(DecimalInt)

	err := new(decimalIntDtoUtil040).cloneInto(decInt, clonedDecInt)

	if err != nil {
		return invalidDecInt
	}

	return clonedDecInt
}

func (decInt *DecimalInt) CloneOnError() (*DecimalInt, error) {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"DecimalInt",
		"CloneOnError()")

	invalidDecInt := new(decimalIntUtil100).getInvalidDecimalInt()

	if decInt == nil {
		return invalidDecInt, errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decInt' is 'nil'")
	}

	decInt.mu.Lock()

	defer decInt.mu.Unlock()

	clonedDecInt := new(DecimalInt)

	err := new(decimalIntDtoUtil040).cloneInto(decInt, clonedDecInt)

	if err != nil {

		return invalidDecInt, errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntDtoUtil040",
			"cloneInto(decInt, clonedDecInt)",
			"",
			"Cloning operation failed",
			err)

	}

	return clonedDecInt, nil
}

func (decInt *DecimalInt) CopyIn(source *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"DecimalInt",
		"CopyIn()")

	if decInt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decInt' is 'nil'")
	}

	decInt.mu.Lock()

	defer decInt.mu.Unlock()

	if source == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"source == nil", "", "", "",
			"",
			"Error: Input parameter 'source' is a nil pointer")

	}

	source.mu.Lock()

	defer source.mu.Unlock()

	err := new(decimalIntDtoUtil040).cloneInto(source, decInt)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntDtoUtil040",
			"cloneInto",
			"cloneInto(source, decInt)",
			"Copy operation failed",
			err)
	}

	return nil
}

func (decInt *DecimalInt) CopyOut(destination *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"DecimalInt",
		"CopyIn()")

	if decInt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decInt' is 'nil'")
	}

	decInt.mu.Lock()

	defer decInt.mu.Unlock()

	if destination == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"destination == nil", "", "", "",
			"",
			"Error: Input parameter 'destination' is a nil pointer")

	}

	destination.mu.Lock()

	defer destination.mu.Unlock()

	err := new(decimalIntDtoUtil040).cloneInto(decInt, destination)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntDtoUtil040",
			"cloneInto",
			"cloneInto(decInt, destination)",
			"Copy operation failed",
			err)
	}

	return nil
}

func (decInt *DecimalInt) NewDecimalInt() *DecimalInt {

	return new(decimalIntUtil100).getDecIntZeroAndValid()
}

func (decInt *DecimalInt) SetDecimalIntNumStr(numStr string, decimalSeparator string, thousandsSeparator string) error {

	return nil
}
