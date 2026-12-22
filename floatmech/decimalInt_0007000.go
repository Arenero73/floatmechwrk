package floatmech

import ePref "github.com/MikeAustin71/errpref/v2"

type decimalIntUtil070 struct{}

func (decIntU070 *decimalIntUtil070) lockPairDecimalIntTypes(
	a *DecimalInt, b *DecimalInt) error {

	errGenericCfg := new(ePref.ErrorGenericFactory).NewErrorGenericConfig(
		"decimalInt_0007000.go",
		"decimalIntUtil070",
		"lockPairDecimalIntTypes()")

	if decIntU070 == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"decIntU070", "", "", "",
			"Invalid method pointer receiver",
			"Error: Pointer receiver 'decIntU070' is 'nil'")
	}

	if a == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"a", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'a' (*DecimalInt) is a nil pointer")
	}

	if b == nil {

		return errGenericCfg.GetErrorInputParameterNilPointer(
			"b", "", "", "",
			"Invalid method input parameter",
			"Error: Input parameter 'b' (*DecimalInt) is a nil pointer")
	}

	err := new(lockOpsFloatMechMutex).lockOrderedFloatMechMutexPair(&a.mu, &b.mu)

	if err != nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"lockOpsFloatMechMutex",
			"lockOrderedFloatMechMutexPair(&a.mu, &b.mu)",
			"",
			"",
			err)

	}

	return nil
}
