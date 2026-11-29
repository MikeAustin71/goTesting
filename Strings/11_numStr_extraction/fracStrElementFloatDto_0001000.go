package main

import (
	"errors"
	"fmt"
)

// FracStrElementFloatDto encapsulates the fractional digits component
//
//	of a floating point number string value.
type FracStrElementFloatDto struct {
	isValid              bool
	numFractionalDigits  uint
	pureFracDigits       string
	valueIsZero          bool
	hasTrailingParenSign bool
}

func (fseFloat *FracStrElementFloatDto) GetHasTrailingParenSign() (bool, error) {

	if !fseFloat.isValid {
		return false, errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.hasTrailingParenSign, nil
}

func (fseFloat *FracStrElementFloatDto) GetNumberOfFracDigits() (uint, error) {

	if !fseFloat.isValid {
		return 0, errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.numFractionalDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetPureFracDigits() (string, error) {

	if !fseFloat.isValid {
		return "", errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.pureFracDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetValueIsZero() (bool, error) {

	if !fseFloat.isValid {
		return false, errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.valueIsZero, nil
}

func (fseFloat *FracStrElementFloatDto) IsValid() bool {

	return fseFloat.isValid
}

func (fseFloat *FracStrElementFloatDto) SetPureFracDigits(pureFracDigits string) error {

	fseFloat.pureFracDigits = ""
	fseFloat.numFractionalDigits = 0
	fseFloat.isValid = false
	fseFloat.valueIsZero = true
	fseFloat.hasTrailingParenSign = false

	var err error

	if pureFracDigits == "" {
		err = errors.New("PureFracDigits is an empty string")
		goto errExit
	}

	for _, char := range pureFracDigits {

		if char == '0' {
			fseFloat.pureFracDigits += string(rune(char))
			continue
		}

		if char >= '1' && char <= '9' {
			fseFloat.valueIsZero = false
			fseFloat.pureFracDigits += string(rune(char))
			continue
		}

		err = errors.New(fmt.Sprintf("PureFracDigits contains invalid character %s\n"+
			"pureFracDigits= %s\n", string(char), pureFracDigits))

		goto errExit

	}

	fseFloat.numFractionalDigits = uint(len(pureFracDigits))

	fseFloat.isValid = true

	return nil

errExit:

	fseFloat.pureFracDigits = ""
	fseFloat.numFractionalDigits = 0
	fseFloat.isValid = false
	fseFloat.valueIsZero = true
	fseFloat.hasTrailingParenSign = false

	return err
}

func (fseFloat *FracStrElementFloatDto) SetHasTrailingParenSign(hasTrailingParenSign bool) {
	fseFloat.hasTrailingParenSign = hasTrailingParenSign
}
