package main

import (
	"errors"
	"sync"
)

// NumStrFloatDto is a data transfer object designed to
// describe the elements of a number string representing a
// floating point numeric value.
type NumStrFloatDto struct {
	mu                              sync.Mutex
	isValid                         bool
	numType                         NumericValueType
	numericSign                     NumericSignType
	intElement                      *IntStrElementFloatDto
	decimalSeparator                string
	fracElement                     *FracStrElementFloatDto
	valueIsZero                     bool
	valueIsPlusOne                  bool
	valueIsMinusOne                 bool
	hasLeadingMinusSign             bool
	hasLeadingAndTrailingParenSigns bool
}

func (nsFloat *NumStrFloatDto) GetAbsValFloatNumStr() (string, error) {

	if nsFloat == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	return nsFloat.intElement.pureIntDigits + nsFloat.decimalSeparator + nsFloat.fracElement.pureFracDigits, nil
}

func (nsFloat *NumStrFloatDto) GetSignedNumStrFloat() (string, error) {

	if !nsFloat.isValid {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	baseStr := nsFloat.intElement.pureIntDigits + nsFloat.decimalSeparator + nsFloat.fracElement.pureFracDigits

	if nsFloat.numericSign.IsNegative() {
		return "-" + baseStr, nil
	}

	return baseStr, nil
}

func (nsFloat *NumStrFloatDto) IsValid() bool {

	if nsFloat == nil {
		return false
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	nsFloat.isValid = false

	if nsFloat.intElement == nil || nsFloat.fracElement == nil {

		return false
	}

	if nsFloat.intElement.IsValid() == false || nsFloat.fracElement.IsValid() == false {
		return false
	}

	nsFloat.isValid = true

	nsFloat.hasLeadingMinusSign = nsFloat.intElement.hasLeadingMinusSign

	if nsFloat.intElement.hasLeadingParenSign && nsFloat.fracElement.hasTrailingParenSign {
		nsFloat.hasLeadingAndTrailingParenSigns = true
	}

	if nsFloat.hasLeadingMinusSign || nsFloat.hasLeadingAndTrailingParenSigns {
		nsFloat.numericSign.IsNegative()
	} else {
		nsFloat.numericSign.IsPositive()
	}

	nsFloat.numType.SetFloatingPoint()

	if nsFloat.fracElement.valueIsZero &&
		len(nsFloat.intElement.pureIntDigits) == 1 &&
		nsFloat.intElement.pureIntDigits == "1" && (nsFloat.hasLeadingMinusSign || nsFloat.hasLeadingAndTrailingParenSigns) {

		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsZero = false
		nsFloat.valueIsMinusOne = true
		nsFloat.intElement.valueIsMinusOne = true
		nsFloat.intElement.valueIsPlusOne = false
		nsFloat.intElement.valueIsZero = false

	}

	if nsFloat.fracElement.valueIsZero &&
		len(nsFloat.intElement.pureIntDigits) == 1 &&
		nsFloat.intElement.pureIntDigits == "1" && !nsFloat.hasLeadingMinusSign && !nsFloat.hasLeadingAndTrailingParenSigns {

		nsFloat.valueIsPlusOne = true
		nsFloat.valueIsMinusOne = false
		nsFloat.intElement.valueIsPlusOne = true
		nsFloat.intElement.valueIsMinusOne = false
	}

	if nsFloat.fracElement.valueIsZero &&
		len(nsFloat.intElement.pureIntDigits) == 1 &&
		nsFloat.intElement.pureIntDigits == "0" {

		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsMinusOne = false
		nsFloat.valueIsZero = true
		nsFloat.intElement.valueIsPlusOne = false
		nsFloat.intElement.valueIsMinusOne = false
		nsFloat.intElement.valueIsZero = true
	}

	return nsFloat.isValid
}

func (nsFloat *NumStrFloatDto) ValueIsZero() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	if nsFloat.fracElement.valueIsZero &&
		len(nsFloat.intElement.pureIntDigits) == 1 &&
		nsFloat.intElement.pureIntDigits == "0" {

		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsMinusOne = false
		nsFloat.valueIsZero = true
		nsFloat.intElement.valueIsPlusOne = false
		nsFloat.intElement.valueIsMinusOne = false
		nsFloat.intElement.valueIsZero = true
	}

	return nsFloat.valueIsZero, nil
}

func (nsFloat *NumStrFloatDto) ValueIsPlusOne() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	if nsFloat.fracElement.valueIsZero &&
		len(nsFloat.intElement.pureIntDigits) == 1 &&
		nsFloat.intElement.pureIntDigits == "1" && !nsFloat.hasLeadingMinusSign && !nsFloat.hasLeadingAndTrailingParenSigns {

		nsFloat.valueIsPlusOne = true
		nsFloat.valueIsMinusOne = false
		nsFloat.intElement.valueIsPlusOne = true
		nsFloat.intElement.valueIsMinusOne = false
	}

	return nsFloat.valueIsPlusOne, nil
}

func (nsFloat *NumStrFloatDto) ValueIsMinusOne() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	if nsFloat.fracElement.valueIsZero &&
		len(nsFloat.intElement.pureIntDigits) == 1 &&
		nsFloat.intElement.pureIntDigits == "1" && (nsFloat.hasLeadingMinusSign || nsFloat.hasLeadingAndTrailingParenSigns) {

		nsFloat.valueIsMinusOne = true
		nsFloat.valueIsPlusOne = false
		nsFloat.valueIsZero = false
		nsFloat.intElement.valueIsMinusOne = true
		nsFloat.intElement.valueIsPlusOne = false
		nsFloat.intElement.valueIsZero = false

	}

	return nsFloat.valueIsMinusOne, nil
}

func (nsFloat *NumStrFloatDto) HasLeadingMinusSign() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	return nsFloat.hasLeadingMinusSign, nil
}

func (nsFloat *NumStrFloatDto) LeadingAndTrailingParenSigns() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	if nsFloat.hasLeadingAndTrailingParenSigns {
		return true, nil
	}

	return false, nil
}

func (nsFloat *NumStrFloatDto) IsNegativeValue() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return false, errors.New("error: NumStrFloatDto object is invalid")
	}

	return nsFloat.numericSign.IsNegative(), nil
}

func (nsFloat *NumStrFloatDto) NumIntegerDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return 0, errors.New("error: NumStrFloatDto object is invalid")
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

func (nsFloat *NumStrFloatDto) NumFractionalDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if !nsFloat.isValid {
		return 0, errors.New("error: NumStrFloatDto object is invalid")
	}

	return nsFloat.fracElement.numFractionalDigits, nil
}

func (nsFloat *NumStrFloatDto) SetDecimalSeparator(decimalSeparator string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if decimalSeparator == "" {
		return errors.New("error: decimalSeparator is an empty string")
	}

	nsFloat.decimalSeparator = decimalSeparator

	return nil
}
func (nsFloat *NumStrFloatDto) SetIntegerPart(integerPart *IntStrElementFloatDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if integerPart == nil {
		return errors.New("error: integerPart	 object is invalid")
	}

	if !integerPart.IsValid() {
		return errors.New("error: integerPart object is invalid")
	}

	nsFloat.intElement = integerPart

	return nil
}

func (nsFloat *NumStrFloatDto) SetFractionalPart(fractionalPart *FracStrElementFloatDto) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if fractionalPart == nil {
		return errors.New("error: fractionalPart object is invalid")
	}

	if !fractionalPart.IsValid() {
		return errors.New("error: fractionalPart object is invalid")
	}

	nsFloat.fracElement = fractionalPart

	return nil
}
