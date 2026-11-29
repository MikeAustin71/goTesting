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
	pureFracDigits       []rune
	valueIsZero          bool
	hasTrailingParenSign bool
}

func (fseFloat *FracStrElementFloatDto) GetHasTrailingParenSign() (bool, error) {

	if fseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return false, err
	}

	return fseFloat.hasTrailingParenSign, nil
}

func (fseFloat *FracStrElementFloatDto) GetNumberOfFracDigits() (uint, error) {

	if fseFloat == nil {
		return 0, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return 0, err
	}

	return fseFloat.numFractionalDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetPureFracDigits() ([]rune, error) {

	if fseFloat == nil {
		return make([]rune, 0), errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	_, err := new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	if err != nil {
		return make([]rune, 0), err
	}

	outDigits := make([]rune, len(fseFloat.pureFracDigits))

	numDigits := copy(outDigits, fseFloat.pureFracDigits)

	if numDigits != len(fseFloat.pureFracDigits) {
		return make([]rune, 0), errors.New("'copy failed' - FracStrElementFloatDto digits not equal")
	}

	return outDigits, nil
}

func (fseFloat *FracStrElementFloatDto) GetValueIsZero() (bool, error) {

	if fseFloat == nil {
		return false, errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	var err error

	fseFloat.isValid, err = new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)

	return fseFloat.valueIsZero, err
}

func (fseFloat *FracStrElementFloatDto) IsValid() (bool, error) {

	if fseFloat == nil {

		return false, errors.New("nil FracStrElementFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	return new(fracStrEleFloatUtil020).isValidFracStrElementFloatDto(fseFloat)
}

func (fseFloat *FracStrElementFloatDto) SetPureFracDigits(pureFracDigits string) error {

	if fseFloat == nil {
		return errors.New("nil NumStrFloatDto")
	}

	fseFloat.mu.Lock()

	defer fseFloat.mu.Unlock()

	fseFloat.numFractionalDigits = 0
	fseFloat.isValid = false
	fseFloat.valueIsZero = true
	fseFloat.hasTrailingParenSign = false

	var err error
	var lastIdx int

	if pureFracDigits == "" {

		fseFloat.pureFracDigits = make([]rune, 0)

		err = errors.New("PureFracDigits is an empty string")

		goto errExit
	}

	fseFloat.pureFracDigits = make([]rune, 0, len(pureFracDigits))

	lastIdx = len(pureFracDigits) - 1

	for idx, char := range pureFracDigits {

		if char == '0' {
			fseFloat.pureFracDigits = append(fseFloat.pureFracDigits, rune(char))
			continue
		}

		if char >= '1' && char <= '9' {
			fseFloat.valueIsZero = false
			fseFloat.pureFracDigits = append(fseFloat.pureFracDigits, rune(char))
			continue
		}

		if idx == lastIdx {
			if char == ')' {
				fseFloat.hasTrailingParenSign = true
				continue
			}
		}

		err = errors.New(fmt.Sprintf("PureFracDigits contains invalid character %s\n"+
			"pureFracDigits= %s\n", string(char), pureFracDigits))

		goto errExit
	}

	fseFloat.numFractionalDigits = uint(len(fseFloat.pureFracDigits))

	fseFloat.isValid = true

	return nil

errExit:

	fseFloat.pureFracDigits = make([]rune, 0)
	fseFloat.numFractionalDigits = 0
	fseFloat.isValid = false
	fseFloat.valueIsZero = true
	fseFloat.hasTrailingParenSign = false

	return err
}
