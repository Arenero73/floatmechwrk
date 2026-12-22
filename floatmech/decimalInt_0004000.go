package floatmech

import (
	"errors"
	"math/big"

	ePref "github.com/MikeAustin71/errpref/v2"
)

type decimalIntUtil040 struct{}

func (decIntU40 *decimalIntUtil040) cloneInto(source *DecimalInt, dest *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0004000.go",
		"decimalIntDtoUtil040",
		"cloneInto()")

	if decIntU40 == nil {
		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU40 == nil", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU40' is 'nil'")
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

	isValid, err := new(decimalIntUtil110).isValidOnErrorDecimalInt(source)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntUtil110",
			"isValidOnErrorDecimalInt",
			"isValidOnErrorDecimalInt(source)",
			"DecimalInt object 'source' is invalid!",
			err)
	}

	if !isValid {

		err = errors.New("isValidOnErrorDecimalInt(source) returned 'false'")

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntUtil070",
			"isValidOnErrorDecimalInt",
			"isValidOnErrorDecimalInt(source)",
			"DecimalInt object 'source' is invalid!",
			err)
	}

	dest = new(decimalIntUtil100).getDecIntZeroAndValid()

	dest.isValid = source.isValid

	dest.isValueZero = source.isValueZero

	dest.isValuePlusOne = source.isValuePlusOne

	dest.absValDecimalInt = big.NewInt(0).Set(source.absValDecimalInt)

	dest.tenToExponent = big.NewInt(0).Set(source.tenToExponent)

	lenSrcRunes := len(source.decimalSeparatorRunes)

	dest.thousandsSeparatorRunes = make([]rune, lenSrcRunes)

	for i := range lenSrcRunes {

		dest.thousandsSeparatorRunes[i] = source.decimalSeparatorRunes[i]
	}

	lenSrcRunes = len(source.thousandsSeparatorRunes)

	dest.thousandsSeparatorRunes = make([]rune, lenSrcRunes)

	for i := range lenSrcRunes {

		dest.thousandsSeparatorRunes[i] = source.thousandsSeparatorRunes[i]
	}

	err = dest.numSignType.CopyIn(source.numSignType)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumericSignType",
			"CopyIn",
			"dest.numSignType.CopyIn(source.numSignType)",
			"",
			err)
	}

	err = dest.numValueType.CopyIn(source.numValueType)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"NumericValueType",
			"CopyIn",
			"dest.numValueType.CopyIn(source.numValueType)",
			"",
			err)
	}

	isValid, err = new(decimalIntUtil110).isValidOnErrorDecimalInt(dest)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntUtil070",
			"isValidOnErrorDecimalInt",
			"isValidOnErrorDecimalInt(dest)",
			"DecimalInt object 'dest' is invalid!",
			err)
	}

	if !isValid {

		err = errors.New("isValidOnErrorDecimalInt(dest) returned 'false'")

		return errGenericCfg.GetErrorFromFunctionCall(
			"decimalIntUtil070",
			"isValidOnErrorDecimalInt",
			"isValidOnErrorDecimalInt(dest)",
			"DecimalInt object 'dest' is invalid!",
			err)
	}

	return nil
}
