package main

import "fmt"

func main() {
	test03()
}

func test01() {

	mSlice1 := []string{"Sam", "Adrian", "James", "Roy", "Adam"}

	printSlice("mSlice1", mSlice1)

	mSlice2 := []string{"John", "Joe", "David", "Bill", "Adam"}

	mSlice2a := mSlice2[1:2]

	mSlice3 := mSlice1[2:4] // Stop at 4 do NOT include 4

	XSlice := append(mSlice3, mSlice2a...)

	printSlice("XSlice", XSlice)

	/* Output
	XSlice
	XSlice =
	[James Roy Joe]
	Length of XSlice = 3

	*/

}

func test02() {

	mSlice1 := []string{"Sam", "Adrian", "James", "Roy", "Adam"}

	printSlice("mSlice1", mSlice1)

	mSlice2 := []string{"John", "Joe", "David", "Bill", "Adam"}

	mSlice2a := mSlice2[2:3]

	mSlice3 := mSlice1[4:4] // Stop at 4 do NOT include 4

	XSlice := append(mSlice3, mSlice2a...)

	printSlice("XSlice", XSlice)

	/* Output
	XSlice
	XSlice =
	[David]
	Length of XSlice = 1

	*/
}

func test03() {

	mSlice1 := []string{"Sam", "Adrian", "James", "Roy", "Adam"}

	printSlice("mSlice1", mSlice1)

	mSlice2 := []string{"John", "Joe", "David", "Bill", "Adam"}

	mSlice2a := mSlice2[3:]

	mSlice3 := mSlice1[:2] // Stop at 4 do NOT include 4

	XSlice := append(mSlice3, mSlice2a...)

	printSlice("XSlice", XSlice)

	/* Output
	XSlice
	XSlice =
	[Sam Adrian Bill Adam]
	Length of XSlice = 4

	*/

}

func printSlice(title string, xSlice []string) {

	fmt.Printf("\n\n%v\n"+
		"XSlice = \n%v\n"+
		"Length of XSlice = %v\n\n",
		title,
		xSlice, len(xSlice))

	return
}
