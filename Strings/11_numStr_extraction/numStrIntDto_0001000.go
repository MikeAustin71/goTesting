package main

import "sync"

type NumStrIntDto struct {
	mu                    sync.Mutex
	isValid               bool
	numType               NumericValueType
	numericSign           NumericSignType
	intDigitsAbsValue     []rune
	decimalSeparator      []rune
	thousandsSeparator    []rune
	valueIsZero           bool
	valueIsPlusOne        bool
	valueIsMinusOne       bool
	hasLeadingMinusSign   bool
	hasLeadingParenSigns  bool
	hasTrailingParenSigns bool
}
