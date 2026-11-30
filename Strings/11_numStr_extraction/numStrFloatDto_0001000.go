package main

import (
	"errors"
	"fmt"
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
	decimalSeparator                []rune
	thousandsSeparator              []rune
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

	return string(nsFloat.intElement.pureIntDigits) +
			string(nsFloat.decimalSeparator) +
			string(nsFloat.fracElement.fracDigitsAbsValue),
		nil
}

func (nsFloat *NumStrFloatDto) GetSignedNumStrFloat() (string, error) {

	if !nsFloat.isValid {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	baseStr := string(nsFloat.intElement.pureIntDigits) +
		string(nsFloat.decimalSeparator) +
		string(nsFloat.fracElement.fracDigitsAbsValue)

	if nsFloat.numericSign.IsNegative() {
		return "-" + baseStr, nil
	}

	return baseStr, nil
}

func (nsFloat *NumStrFloatDto) GetThousandsSeparator() (string, error) {

	if nsFloat == nil {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	if !nsFloat.isValid {
		return "", errors.New("error: NumStrFloatDto object is invalid")
	}

	if len(nsFloat.thousandsSeparator) == 0 {
		return "", errors.New("error: NumStrFloatDto object is invalid. Thousands separator is empty")
	}

	return string(nsFloat.thousandsSeparator), nil
}

func (nsFloat *NumStrFloatDto) IsValid() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	nsFloat.isValid = false

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	return nsFloat.isValid, err
}

func (nsFloat *NumStrFloatDto) ValueIsZero() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.valueIsZero, nil
}

func (nsFloat *NumStrFloatDto) ValueIsPlusOne() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.valueIsPlusOne, nil
}

func (nsFloat *NumStrFloatDto) ValueIsMinusOne() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.valueIsMinusOne, nil
}

func (nsFloat *NumStrFloatDto) HasLeadingMinusSign() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.hasLeadingMinusSign, nil
}

func (nsFloat *NumStrFloatDto) LeadingAndTrailingParenSigns() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.hasLeadingAndTrailingParenSigns, nil
}

func (nsFloat *NumStrFloatDto) IsNegativeValue() (bool, error) {

	if nsFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return false, err
	}

	return nsFloat.numericSign.IsNegative(), nil
}

func (nsFloat *NumStrFloatDto) NumIntegerDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.intElement.numIntegerDigits, nil
}

func (nsFloat *NumStrFloatDto) NumFractionalDigits() (uint, error) {

	if nsFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	var err error

	nsFloat.isValid, err = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	if err != nil {
		return 0, err
	}

	return nsFloat.fracElement.numFractionalDigits, nil
}

func (nsFloat *NumStrFloatDto) SetDecimalSeparator(decimalSeparatorStr string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()

	defer nsFloat.mu.Unlock()

	if decimalSeparatorStr == "" {
		return errors.New("error: decimalSeparator is an empty string")
	}

	decSepRunes := []rune(decimalSeparatorStr)

	nsFloat.decimalSeparator = make([]rune, 0, len(decimalSeparatorStr))

	copiedItems := copy(nsFloat.decimalSeparator, decSepRunes)

	if copiedItems == len(decSepRunes) {
		return errors.New("error: copy decimalSeparator failed. 'copied items' does not equal len(decimalSeparator)")
	}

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

	isValid, err := fractionalPart.IsValid()

	if !isValid {
		return fmt.Errorf("error: fractionalPart object is invalid\n"+
			"fractionalPart Error: %s\n", err)
	}

	nsFloat.fracElement = fractionalPart

	if nsFloat.intElement != nil {

		nsFloat.isValid, _ = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	}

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

	isValid, err := integerPart.IsValid()

	if !isValid {
		return fmt.Errorf("error: integerPart object is invalid\n"+
			"integerPart Error: %s\n", err)
	}

	nsFloat.intElement = integerPart

	if nsFloat.fracElement != nil {

		nsFloat.isValid, _ = new(numStrFloatUtil020).isValidNumStrFloatDto(nsFloat)

	}

	return nil
}

func (nsFloat *NumStrFloatDto) SetThousandsSeparator(thousandsSeparatorStr string) error {

	if nsFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsFloat.mu.Lock()
	defer nsFloat.mu.Unlock()

	runes := []rune(thousandsSeparatorStr)
	lenRunes := len(runes)

	if lenRunes == 0 {
		return errors.New("error: thousandsSeparatorStr is an empty string")
	}

	if lenRunes > 5 {
		return fmt.Errorf("error: thousandsSeparatorStr is too long. Length is %d, must be 5 or less", lenRunes)
	}

	nsFloat.thousandsSeparator = runes

	return nil
}
