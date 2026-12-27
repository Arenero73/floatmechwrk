package floatmech

import "math/big"

type decimalIntUtil100 struct{}

func (decIntUtil100 *decimalIntUtil100) getInvalidDecimalInt() *DecimalInt {

	invalidDecInt := &DecimalInt{
		isValid:                 false,
		absValDecimalInt:        big.NewInt(0),
		tenToExponent:           big.NewInt(0),
		decimalSeparatorRunes:   make([]rune, 0),
		thousandsSeparatorRunes: make([]rune, 0),
		numValueType:            new(NumericValueType),
		numSignType:             new(NumericSignType)}

	invalidDecInt.numValueType.SetInvalidNumericValueType()

	invalidDecInt.numSignType.SetInvalidNumericSign()

	return invalidDecInt
}

func (decIntUtil100 *decimalIntUtil100) getDecIntZeroAndValid() *DecimalInt {

	decInt := new(DecimalInt)

	decInt.absValDecimalInt = big.NewInt(0)

	decInt.tenToExponent = big.NewInt(0)

	decInt.decimalSeparatorRunes = make([]rune, 1)
	decInt.decimalSeparatorRunes[0] = '.'

	decInt.thousandsSeparatorRunes = make([]rune, 1)
	decInt.thousandsSeparatorRunes[0] = ','

	decInt.isValueZero = true

	decInt.isValuePlusOne = false

	decInt.isValueMinusOne = false

	decInt.numSignType = new(NumericSignType)

	decInt.numSignType.SetPositiveSign()

	decInt.numValueType = new(NumericValueType)

	decInt.numValueType.SetInteger()

	decInt.isValid = true

	return decInt
}
