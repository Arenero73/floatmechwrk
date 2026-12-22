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

	err := new(decimalIntUtil040).cloneInto(decInt, clonedDecInt)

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

	err := new(decimalIntUtil040).cloneInto(decInt, clonedDecInt)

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

	err := new(decimalIntUtil040).cloneInto(source, decInt)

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

	err := new(decimalIntUtil040).cloneInto(decInt, destination)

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

// NewDecimalInt returns a pointer to an instance of DecimalInt. This
// returned object has a value of zero and is in all respects a valid
// DecimalInt object.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// *DecimalInt
// Returns a pointer to a zero value and valid instance of
// DecimalInt.
func (decInt *DecimalInt) NewDecimalInt() *DecimalInt {

	return new(decimalIntUtil100).getDecIntZeroAndValid()
}

// SetDecimalIntNumStr receives a number string containing integer
// and/or fractional numeric digits. This number string will be
// parsed and converted to a numeric value which will be stored in
// the host instance of DecimalInt.
//
// In order to ensure a successful outcome, the calling function must
// provide both the decimal separator character(s) and the thousands
// separator character(s) which may be present in input parameter,
// 'numStr'.
//
// If input parameter 'decimalSeparator' is an empty string, the
// default USA decimal separator character (the period or decimal
// point '.') will be applied automatically. Inaccurate, invalid or
// misleading entries for 'decimalSeparator' could well lead to an
// invalid or inaccurate numeric value stored in the host DecimalInt
// object.
//
// If the input parameter 'thousandsSeparator' is an empty string,
// the default USA thousands separator (the comma ',') will be
// applied automatically. While an invalid, or inaccurate thousands
// separator will not result in an invalid or inaccurate converted
// numeric value, it may cause formatting problems later.
//
// If the decimal separator character(s) is not found in input
// parameter 'numStr'. 'numStr' is assumed to represent an integer
// numeric value.
//
// # Input Parameters
//
// numStr string
// A number string containing numeric digits. The numeric value may
// either be an integer value or a floating point value. Floating
// point values will be parsed from input parameter 'numStr' based on
// input parameter 'decimalSeparator'.
//
// decimalSeparator string
// The character or characters which will be used to parse input
// parameter 'numStr' into integer and fractional digit components.
//
// If input parameter 'decimalSeparator' is an empty string, the
// default USA decimal separator character (the period or decimal
// point '.') will be applied automatically. Inaccurate, invalid or
// misleading entries for 'decimalSeparator' could well lead to an
// invalid or inaccurate numeric value stored in the host DecimalInt
// object.
//
// thousandsSeparator string
// The character or characters which will be used to separate
// thousands digits in formatted output.
//
// If the input parameter 'thousandsSeparator' is an empty string,
// the default USA thousands separator (the comma ',') will be
// applied automatically. While an invalid, or inaccurate thousands
// separator will not result in an invalid or inaccurate converted
// numeric value, it may cause formatting problems later.
//
// # Return Parameters
//
// error
// If no errors are encountered and this method completes
// successfully, the returned error object is set to 'nil'.
// Otherwise, the returned error object is will contain an
// appropriate error message.
func (decInt *DecimalInt) SetDecimalIntNumStr(numStr string, decimalSeparator string, thousandsSeparator string) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"numStrIntDto_0001000.go",
		"DecimalInt",
		"SetDecimalIntNumStr()")

	if decInt == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decInt == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decInt' is 'nil'")
	}

	return nil
}
