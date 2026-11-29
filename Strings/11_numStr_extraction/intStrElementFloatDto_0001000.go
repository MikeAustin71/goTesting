package main

import (
	"errors"
	"fmt"
	"sync"
)

type IntStrElementFloatDto struct {
	mu                  sync.Mutex
	isValid             bool
	numIntegerDigits    uint
	pureIntDigits       []rune
	valueIsZero         bool
	valueIsOne          bool
	hasLeadingMinusSign bool
	hasLeadingParenSign bool
}

func (iseFloat *IntStrElementFloatDto) GetHasLeadingMinusSign() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return false, err
	}

	return iseFloat.hasLeadingMinusSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetHasLeadingParenSign() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return false, err
	}

	return iseFloat.hasLeadingParenSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetNumIntegerDigits() (uint, error) {

	if iseFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return 0, err
	}

	return iseFloat.numIntegerDigits, nil
}

func (iseFloat *IntStrElementFloatDto) GetPureIntDigits() (string, error) {

	if iseFloat == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	_, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if err != nil {
		return "", err
	}

	return string(iseFloat.pureIntDigits), nil
}

func (iseFloat *IntStrElementFloatDto) GetValueIsOne() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	isValid, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if !isValid || err != nil {
		return false, err
	}

	return iseFloat.valueIsOne, nil
}

func (iseFloat *IntStrElementFloatDto) GetValueIsZero() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	isValid, err := new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)

	if !isValid || err != nil {
		return false, err
	}

	return iseFloat.valueIsZero, nil
}

func (iseFloat *IntStrElementFloatDto) IsValid() (bool, error) {

	if iseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	return new(intStrElementFloatUtil020).isValidIntStrElement(iseFloat)
}

// SetPureIntDigits receives a string of integer digits and proceeds to store
// validated numeric digits as data element in the IntStrElementFloatDto structure.
func (iseFloat *IntStrElementFloatDto) SetPureIntDigits(pureIntDigitsStr string) error {

	if iseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	iseFloat.mu.Lock()

	defer iseFloat.mu.Unlock()

	lenPureIntDigitsStr := len(pureIntDigitsStr)

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsOne = false
	iseFloat.valueIsZero = true

	if lenPureIntDigitsStr == 0 {

		iseFloat.pureIntDigits = make([]rune, 0)

		return errors.New("error: Input parameter 'pureIntDigits' is empty an empty string")

	}

	iseFloat.pureIntDigits = make([]rune, 0, lenPureIntDigitsStr)

	isFirstNonZeroDigit := false

	var err error

	for char := range pureIntDigitsStr {

		if char == '-' {

			if len(iseFloat.pureIntDigits) == 0 && iseFloat.hasLeadingParenSign == false {

				iseFloat.hasLeadingMinusSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid minus sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

				goto errExit
			}
		}

		if char == '(' {

			if len(iseFloat.pureIntDigits) == 0 && iseFloat.hasLeadingMinusSign == false {

				iseFloat.hasLeadingParenSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid parenthesis sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))
				goto errExit
			}
		}

		if char == '0' {

			if isFirstNonZeroDigit == true {
				iseFloat.pureIntDigits = append(iseFloat.pureIntDigits, rune(char))
			}
			// else skip leading zeros
			continue

		}

		if char >= '1' && char <= '9' {

			isFirstNonZeroDigit = true

			iseFloat.pureIntDigits = append(iseFloat.pureIntDigits, rune(char))

			continue

		}

		err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' is invalid\n"+
			"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

		goto errExit
	}

	iseFloat.numIntegerDigits = uint(len(iseFloat.pureIntDigits))

	if iseFloat.numIntegerDigits == 1 && iseFloat.pureIntDigits[0] == '1' {
		iseFloat.valueIsOne = true
		iseFloat.valueIsZero = false
	}

	if iseFloat.numIntegerDigits == 1 && iseFloat.pureIntDigits[0] == '0' {
		iseFloat.valueIsOne = false
		iseFloat.valueIsZero = true
	}

	iseFloat.isValid = true

	return nil

errExit:

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.pureIntDigits = make([]rune, 0)
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsOne = false
	iseFloat.valueIsZero = true

	return err
}
