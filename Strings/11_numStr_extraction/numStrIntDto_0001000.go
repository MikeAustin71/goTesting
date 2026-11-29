package main

type NumStrIntDto struct {
	NumType              NumericValueType
	NumericSign          NumericSignType
	NumIntegerDigits     uint
	IntegerStr           string
	ValueIsZero          bool
	ValueIsOne           bool
	ValueIsMinusOne      bool
	HasLeadingMinusSign  bool
	HasLeadingParenSign  bool
	HasTrailingParenSign bool
}
