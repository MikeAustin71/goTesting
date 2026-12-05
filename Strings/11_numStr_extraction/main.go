package main

import (
	"errors"
	"fmt"
)

func main() {

	rawNumStr01 := " 1 2 3."
	decimalSeparator := "."
	reqFracDigits := uint(3)
	targetFunc := "test02()"

	numStrFloat, err := test02(rawNumStr01, decimalSeparator, reqFracDigits)

	if err != nil {
		fmt.Printf("\n\nFunc: Main()\n"+
			"rawNumStr01: %v\n"+
			"decimalSeparator: %v\n"+
			"reqFracDigits: %v\n"+
			"Error Return From Function: %v\n"+
			"Error= %v\n\n",
			rawNumStr01, decimalSeparator, reqFracDigits, targetFunc, err)
		return
	}

	afterNumStrAbsValue, err := numStrFloat.GetAbsValFloatNumStr()

	if err != nil {
		fmt.Printf("\n\nFunc: Main()\n"+
			"Target Function: %v\n"+
			"Error: %v\n\n", "numStrFloat.GetAbsValFloatNumStr()", err)
		return
	}

	numSign, err := numStrFloat.GetNumSign()

	if err != nil {
		fmt.Printf("\n\nFunc: Main()\n"+
			"Target Function: %v\n"+
			"Error: %v\n\n", "numStrFloat.GetNumSign()", err)
		return
	}

	fmt.Printf("\n\n!!! SUCCESSFUL COMPLETION !!!"+
		"\nFunc: Main()\n"+
		"rawNumStr01: %v\n"+
		"decimalSeparator: %v\n"+
		"reqFracDigits: %v\n"+
		"afterNumStrAbsValue: %v\n"+
		"isPositive: %v\n"+
		"Error Return From Function: %v\n",
		rawNumStr01, decimalSeparator, reqFracDigits, afterNumStrAbsValue, numSign.IsPositive(), targetFunc)

	return
}

/*
func test01(rawNumStr string, decimalSeparator string, reqFracDigits int) (afterPureNumStr string, isPositive bool, err error) {

	if len(decimalSeparator) == 0 {
		decimalSeparator = "."
	}

	idxDecSep := strings.Index(rawNumStr, decimalSeparator)

	isDecSep := false

	if idxDecSep != -1 {

		isDecSep = true
	}

	var tempIntArrayStrs []string

	if isDecSep {

		tempIntArrayStrs = strings.Split(rawNumStr, decimalSeparator)

	} else {

		tempIntArrayStrs[0] = rawNumStr

	}

	if len(tempIntArrayStrs) > 2 {

		err = errors.New("ERROR: rawNumStr has multiple decimal separators")

		return afterPureNumStr, isPositive, err
	}

	rawIntNumStr := tempIntArrayStrs[0]

	pureIntNumStr, hasIntLeadingMinusSign, hasIntLeadingParenSign, _, lenPureIntNumStr, err := normalizeIntNumStr(rawIntNumStr)

	if err != nil {
		return afterPureNumStr, isPositive, err
	}

	rawFracNumStr := tempIntArrayStrs[1]

	pureFracNumStr, hasFracTrailingParenSign, lenPureFracNumStr := normalizeFracNumStr(rawFracNumStr)

	isPositive = true

	if hasIntLeadingMinusSign {
		isPositive = false
	} else if hasIntLeadingParenSign && hasFracTrailingParenSign {
		isPositive = false
	}

	if lenPureIntNumStr == 0 && lenPureFracNumStr == 0 {
		return afterPureNumStr, isPositive, errors.New("ERROR: rawNumStr has no valid numeric digits")
	}

	if reqFracDigits > -1 && lenPureFracNumStr < reqFracDigits {

		delta := reqFracDigits - lenPureFracNumStr

		deltaZeros := strings.Repeat("0", delta)

		pureFracNumStr += deltaZeros

	}

	afterPureNumStr = pureIntNumStr + decimalSeparator + pureFracNumStr

	return afterPureNumStr, isPositive, nil
}
*/

func test02(rawNumStr string, decimalSeparator string, reqFracDigits uint) (normalizedNumStrFloat *NumStrFloatDto, err error) {

	normalizedNumStrFloat, err = normalizeNumStrFloat(rawNumStr, decimalSeparator, reqFracDigits)

	if err != nil {

	}

	return normalizedNumStrFloat, err
}

func normalizeNumStrFloat(rawNumStr string, decimalSeparator string, reqFracDigits uint) (normalizedNumStrFloat *NumStrFloatDto, err error) {

	normalizedNumStrFloat = new(NumStrFloatDto).NewNumStrFloatDto()

	err = normalizedNumStrFloat.NormalizeSetNumStrFloatDto(rawNumStr, decimalSeparator, reqFracDigits)

	return normalizedNumStrFloat, err
}

// normalizeIntNumStr removes leading number signs ('-','+' etc) and classifies
// number string as positive or negative.
//
// It is assumed that 'rawIntNumStr' is an integer number string which does NOT
// contain a decimal separator.
func normalizeIntNumStr(rawIntNumStr string, reqFracDigits uint) (
	pureIntNumStr string, hasIntLeadingMinusSign bool, hasIntLeadingParenSign bool, hasIntTrailingParenSign bool, lenPureNumStr int, err error) {

	hasIntLeadingMinusSign = false

	hasIntLeadingParenSign = false

	lenPureNumStr = 0

	pureIntNumStr = ""

	funcName := "normalizeIntNumStr"

	lastIdxRawIntNumStr := len(rawIntNumStr) - 1

	for idx, char := range rawIntNumStr {

		if char == '(' {

			if len(pureIntNumStr) == 0 {
				hasIntLeadingParenSign = true
			}

			continue
		}

		if char == ')' {

			if idx == lastIdxRawIntNumStr && len(pureIntNumStr) > 0 {
				hasIntTrailingParenSign = true
			}

			continue
		}

		if char == '-' {

			if len(pureIntNumStr) == 0 {
				hasIntLeadingMinusSign = true

				continue
			}

			err = errors.New(fmt.Sprintf("Func: %v\n"+
				"ERROR: rawNumStr has invalid minus sign\n", funcName))

			return pureIntNumStr, hasIntLeadingMinusSign, hasIntLeadingParenSign, hasIntTrailingParenSign, lenPureNumStr, err
		}

		if char == '0' {

			if len(pureIntNumStr) > 0 {
				pureIntNumStr += string(char)
			}
			// Skip leading integer zeros
			continue
		}

		if char >= '1' && char <= '9' {
			pureIntNumStr += string(char)
			continue
		}

	}

	lenPureNumStr = len(pureIntNumStr)

	return pureIntNumStr, hasIntLeadingMinusSign, hasIntLeadingParenSign, hasIntTrailingParenSign, lenPureNumStr, err
}

func normalizeFracNumStr(rawFracNumStr string) (
	pureFracNumStr string, hasFracTrailingParenSign bool, lenPureFracNumStr int) {

	hasFracTrailingParenSign = false

	lenPureFracNumStr = 0

	idxRawFracNumStr := len(rawFracNumStr) - 1

	for idx, char := range rawFracNumStr {

		if char >= '0' && char <= '9' {
			pureFracNumStr += string(char)

			lenPureFracNumStr++

			continue
		}

		if idx == idxRawFracNumStr {
			if char == ')' {
				hasFracTrailingParenSign = true
			}
		}
	}

	return pureFracNumStr, hasFracTrailingParenSign, lenPureFracNumStr
}
