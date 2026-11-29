package main

import (
	"errors"
	"fmt"
	"sync"
)

// FracStrElementFloatDto encapsulates the fractional digits component
//
//	of a floating point number string value.
type FracStrElementFloatDto struct {
	mu                   sync.Mutex
	isValid              bool
	numFractionalDigits  uint
	pureFracDigits       string
	valueIsZero          bool
	hasTrailingParenSign bool
}

func (fseFloat *FracStrElementFloatDto) GetHasTrailingParenSign() (bool, error) {

	if fseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	if !fseFloat.isValid {
		return false, errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.hasTrailingParenSign, nil
}

func (fseFloat *FracStrElementFloatDto) GetNumberOfFracDigits() (uint, error) {

	if fseFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	if !fseFloat.isValid {
		return 0, errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.numFractionalDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetPureFracDigits() (string, error) {

	if fseFloat == nil {
		return "", errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	if !fseFloat.isValid {
		return "", errors.New("FracStrElementFloatDto object is not valid")
	}

	return fseFloat.pureFracDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetValueIsZero() (bool, error) {

	if fseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	if !fseFloat.isValid {
		return false, errors.New("FracStrElementFloatDto object is not valid")
	}

	if len(fseFloat.pureFracDigits) == 0 {

		fseFloat.isValid = false

		return false, errors.New("FracStrElementFloatDto object is not valid")
	}

	for _, char := range fseFloat.pureFracDigits {

		if char != '0' {
			fseFloat.valueIsZero = false
			return false, nil
		}

	}

	fseFloat.valueIsZero = true

	return fseFloat.valueIsZero, nil
}

func (fseFloat *FracStrElementFloatDto) IsValid() bool {

	if fseFloat == nil {
		return false
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	return fseFloat.isValid
}

func (fseFloat *FracStrElementFloatDto) SetPureFracDigits(pureFracDigits string) error {

	if fseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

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

	if fseFloat == nil {
		return
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	fseFloat.hasTrailingParenSign = hasTrailingParenSign
}
