package main

import (
	"errors"
	"fmt"
)

type IntStrElementFloatDto struct {
	isValid             bool
	numIntegerDigits    uint
	pureIntDigits       string
	valueIsZero         bool
	valueIsMinusOne     bool
	valueIsPlusOne      bool
	hasLeadingMinusSign bool
	hasLeadingParenSign bool
}

func (iseFloat *IntStrElementFloatDto) GetHasLeadingMinusSign() (bool, error) {

	if !iseFloat.isValid {
		return false, errors.New("error: IntStrElementFloatDto object is invalid")
	}

	return iseFloat.hasLeadingMinusSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetHasLeadingParenSign() (bool, error) {

	if !iseFloat.isValid {
		return false, errors.New("error: IntStrElementFloatDto object is invalid")
	}

	return iseFloat.hasLeadingParenSign, nil
}

func (iseFloat *IntStrElementFloatDto) GetNumIntegerDigits() (uint, error) {

	if !iseFloat.isValid {
		return 0, errors.New("error: IntStrElementFloatDto object is invalid")
	}

	return iseFloat.numIntegerDigits, nil
}

func (iseFloat *IntStrElementFloatDto) GetPureIntDigits() (string, error) {

	if !iseFloat.isValid || iseFloat.pureIntDigits == "" {
		return "", errors.New("error: IntStrElementFloatDto object is invalid")
	}

	return iseFloat.pureIntDigits, nil
}

func (iseFloat *IntStrElementFloatDto) GetValueIsOne() (bool, error) {

	if !iseFloat.isValid {

		return false, errors.New("error: IntStrElementFloatDto object is invalid")

	}

	return iseFloat.valueIsPlusOne, nil
}

func (iseFloat *IntStrElementFloatDto) GetValueIsZero() (bool, error) {

	if !iseFloat.isValid {
		return false, errors.New("error: IntStrElementFloatDto object is invalid")
	}

	return iseFloat.valueIsZero, nil
}

func (iseFloat *IntStrElementFloatDto) IsValid() bool {

	return iseFloat.isValid
}

func (iseFloat *IntStrElementFloatDto) SetIsValid() error {

	lenIntDigits := len(iseFloat.pureIntDigits)

	if lenIntDigits == 0 {

		iseFloat.isValid = false

		return errors.New("error: IntStrElementFloatDto object is invalid")
	}

	iseFloat.isValid = true

	return nil
}

func (iseFloat *IntStrElementFloatDto) SetPureIntDigits(pureIntDigits string) error {

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.pureIntDigits = ""
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsPlusOne = false
	iseFloat.valueIsMinusOne = false
	iseFloat.valueIsZero = true

	if pureIntDigits == "" {
		return errors.New("error: Input parameter 'pureIntDigits' is empty an empty string")
	}

	var err error

	for char := range pureIntDigits {

		if char == '-' {

			if len(pureIntDigits) == 0 {

				iseFloat.hasLeadingMinusSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid minus sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigits))

				goto errExit
			}
		}

		if char == '(' {

			if len(pureIntDigits) == 0 && iseFloat.hasLeadingMinusSign == false {

				iseFloat.hasLeadingParenSign = true

				continue

			} else {

				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains an invalid parenthesis sign."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigits))
				goto errExit
			}
		}

		if char == '0' {

			if len(pureIntDigits) > 0 {

				pureIntDigits += string(rune(char))

				continue

			} else {
				err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' contains leading zero."+
					"The value of 'pureIntDigits' is '%s'", pureIntDigits))

				goto errExit
			}
		}

		if char >= '1' && char <= '9' {

			pureIntDigits += string(rune(char))

			iseFloat.valueIsZero = false

			continue

		}

		err = errors.New(fmt.Sprintf("error: Input parameter 'pureIntDigits' is invalid\n"+
			"The value of 'pureIntDigits' is '%s'", pureIntDigits))

		goto errExit
	}

	iseFloat.pureIntDigits = pureIntDigits
	iseFloat.numIntegerDigits = uint(len(pureIntDigits))

	if iseFloat.numIntegerDigits == 1 && iseFloat.pureIntDigits == "1" {

		if iseFloat.hasLeadingMinusSign == true {
			iseFloat.valueIsMinusOne = true
		} else {
			iseFloat.valueIsPlusOne = true
		}
	}

	iseFloat.isValid = true

	return nil

errExit:

	iseFloat.isValid = false
	iseFloat.hasLeadingMinusSign = false
	iseFloat.hasLeadingParenSign = false
	iseFloat.pureIntDigits = ""
	iseFloat.numIntegerDigits = 0
	iseFloat.valueIsPlusOne = false
	iseFloat.valueIsMinusOne = false
	iseFloat.valueIsZero = true

	return err
}
