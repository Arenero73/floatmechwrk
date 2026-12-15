package floatmech

import (
	"errors"
	"fmt"
	"math/big"
	"sync"
)

type DecimalInt struct {
	mu               sync.Mutex
	isValid          bool
	isPopulated      bool
	absValDecimalInt *big.Int
	integerDigits    *NumStrIntDto
	fractionalDigits *NumStrFracDto
	numSignType      *NumericSignType // -1,  or 1
	numValueType     *NumericValueType
}

func (decInt *DecimalInt) CloneNoError() *DecimalInt {

	return &DecimalInt{}
}

func (decInt *DecimalInt) CloneOnError() (*DecimalInt, error) {

	return &DecimalInt{}, nil
}

func (decInt *DecimalInt) CopyIn(source *DecimalInt) error {

	if decInt == nil {
		return errors.New("DecimalInt.CopyIn()\n" +
			"Error: pointer receiver is nil\n")
	}

	err := new(decimalIntDtoUtil040).cloneInto(source, decInt)

	if err != nil {

		return fmt.Errorf("DecimalInt.CloneOnError()"+
			"Error returned by numStrIntDtoUtil040.cloneInto()"+
			"Error: %v", err)
	}

	return nil
}

func (decInt *DecimalInt) CopyOut(destination *DecimalInt) error {

	if decInt == nil {
		return errors.New("DecimalInt.CopyIn()\n" +
			"Error: pointer receiver is nil\n")
	}

	decInt.mu.Lock()

	defer decInt.mu.Unlock()

	destination.mu.Lock()
	defer destination.mu.Unlock()

	return nil
}

func (decInt *DecimalInt) NewDecimalInt() *DecimalInt {

	return &DecimalInt{}
}

func (decInt *DecimalInt) SetDecimalIntNumStr(numStr string, decimalSeparator string, thousandsSeparator string) error {
	return nil
}
