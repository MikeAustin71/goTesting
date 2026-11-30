package main

import (
	"errors"
	"fmt"
	"sync"
)

type NumStrIntDto struct {
	mu                   sync.Mutex
	isValid              bool
	numType              NumericValueType
	numericSign          NumericSignType
	intDigitsAbsValue    []rune
	thousandsSeparator   []rune
	valueIsZero          bool
	valueIsPlusOne       bool
	valueIsMinusOne      bool
	hasLeadingMinusSign  bool
	hasLeadingParenSign  bool
	hasTrailingParenSign bool
}

func (nsIntDto *NumStrIntDto) SetPureIntDigits(pureIntDigitsStr string) error {

	if nsIntDto == nil {
		return errors.New("nil NumStrFloatDto")
	}

	nsIntDto.mu.Lock()

	defer nsIntDto.mu.Unlock()

	nsIntDto.isValid = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType.SetInteger()
	nsIntDto.numericSign.SetInvalid()

	var err, err2 error

	isFirstNonZeroDigit := false

	inputRunes := []rune(pureIntDigitsStr)

	lenPureIntDigitsStr := len(inputRunes)

	if lenPureIntDigitsStr == 0 {
		return errors.New("error: NumStrFloatDto object is invalid. 'pureIntDigitsStr' is an empty string")
	}

	nsIntDto.intDigitsAbsValue = make([]rune, lenPureIntDigitsStr)

	for _, char := range inputRunes {

		if char == '-' {

			if !isFirstNonZeroDigit && nsIntDto.hasLeadingParenSign == false {

				nsIntDto.hasLeadingMinusSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid minus sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))

				goto errExit
			}
		}

		if char == '(' {

			if !isFirstNonZeroDigit && nsIntDto.hasLeadingMinusSign == false {

				nsIntDto.hasLeadingParenSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid parenthesis sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr))
				goto errExit
			}
		}

		if char == ')' {
			if isFirstNonZeroDigit && nsIntDto.hasLeadingParenSign == true {
				nsIntDto.hasTrailingParenSign = true
			}
		}

		if char == '0' {

			if isFirstNonZeroDigit == true {
				nsIntDto.intDigitsAbsValue = append(nsIntDto.intDigitsAbsValue, char)
			}
			// else skip leading zeros
			continue

		}

		if char >= '1' && char <= '9' {

			isFirstNonZeroDigit = true

			nsIntDto.intDigitsAbsValue = append(nsIntDto.intDigitsAbsValue, char)

			continue

		}

		err = fmt.Errorf("error: Input parameter 'pureIntDigits' is invalid\n"+
			"The value of 'pureIntDigits' is '%s'", pureIntDigitsStr)

		goto errExit
	}

	nsIntDto.isValid, err2 = new(numStrIntDtoUtil020).isValidNumStrIntDto(nsIntDto)

	if err2 != nil {
		err = fmt.Errorf("Error returned by IsValid.\n"+
			"Error: %v", err2)
		goto errExit
	}

	return nil

errExit:

	nsIntDto.isValid = false
	nsIntDto.valueIsZero = false
	nsIntDto.valueIsPlusOne = false
	nsIntDto.valueIsMinusOne = false
	nsIntDto.numType.SetInteger()
	nsIntDto.numericSign.SetInvalid()

	return err
}
