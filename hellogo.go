package main

import "fmt"
//import "math"
//import "secon"

func main() {
	//template to declare variables formula is: 
	// var variableName dataType = value
	//const variableName dataType = value
	// we can also declare variables without the var keyword using the shorthand syntax
	// variableName := value
	number := 42
	fmt.Println("The number is:", number)
	const string1 = "Hello"
	const string2 = "World"

	fmt.Println(string1 + ", " + string2 + "!")
	fmt.Println("Hello, World!")
	fmt.Println("Function example: 5 + 3 =", add(5, 3))

	const x int8 = -128
	const y int8 = 127
	fmt.Println("Minimum int8 value:", x)
	fmt.Println("Maximum int8 value:", y)

	const a int16 = -32768
	const b int16 = 32767
	fmt.Println("Minimum int16 value:", a)
	fmt.Println("Maximum int16 value:", b)

	const c int32 = -2147483648
	const d int32 = 2147483647
	fmt.Println("Minimum int32 value:", c)
	fmt.Println("Maximum int32 value:", d)

	const e int64 = -9223372036854775808
	const f int64 = 9223372036854775807
	fmt.Println("Minimum int64 value:", e)
	fmt.Println("Maximum int64 value:", f)
	const g uint8 = 0
	const h uint8 = 255
	fmt.Println("Minimum uint8 value:", g)
	fmt.Println("Maximum uint8 value:", h)
	const i uint16 = 0
	const j uint16 = 65535
	fmt.Println("Minimum uint16 value:", i)
	fmt.Println("Maximum uint16 value:", j)
	const k uint32 = 0
	const l uint32 = 4294967295
	fmt.Println("Minimum uint32 value:", k)
	fmt.Println("Maximum uint32 value:", l)
	const m uint64 = 0
	const n uint64 = 18446744073709551615
	fmt.Println("Minimum uint64 value:", m)
	fmt.Println("Maximum uint64 value:", n)

	const o float32 = 1.4e-45
	const p float32 = 3.4e+38
	fmt.Println("Minimum float32 value:", o)
	fmt.Println("Maximum float32 value:", p)
	const q float64 = 5.0e-324
	const r float64 = 1.7e+308
	fmt.Println("Minimum float64 value:", q)
	fmt.Println("Maximum float64 value:", r)
	//arrays
	var arr [5]int
	arr[0] = 1
	arr[1] = 2
	arr[2] = 3
	arr[3] = 4
	arr[4] = 5
	fmt.Println("Array:", arr)
	slice1 := arr[1:4]
	fmt.Println("Slice 1:", slice1)
	slice2 := arr[:3]
	slice3 := arr[1:3]
	fmt.Println("Slice 2:", slice2)
	fmt.Println("Slice 3:", slice3)
	var arr2 = [5]string{"Go", "is", "a", "great", "language"}
	fmt.Println("Array 2:", arr2)
	var arr3 [5][5]int = [5][5]int{
	{1, 2, 3, 4, 5},
	{6, 7, 8, 9, 10},
	{11, 12, 13, 14, 15},
	{16, 17, 18, 19, 20},
	{21, 22, 23, 24, 25},
	}
	fmt.Println("Array 3:", arr3)
	var arr4 [3][2]string = [3][2]string {
		{"Hello", "World"},
		{"Go", "Programming"},
		{"Language", "Learning"},
	}
	
	fmt.Println("Array 4:", arr4)
	var as int8 = 2
	fmt.Println("The value of as is:", as)
	//map = object in other languages
	var myDetails = map[string]interface{}{
		"name" : "mahesa",
		"address" : "jakarta",
		"age" : 25,
	}
	
	var aaa string = "This is a constant string using shorthand syntax"
	fmt.Println(aaa)
	aaa = "redeclared variable of aaa"
	fmt.Println(aaa)
	fmt.Println("Map My details:", myDetails)
	fmt.Println("Length of myDetails map:", len(myDetails))
	//fmt.Println("Keys of myDetails map:", mapKeys(myDetails))
	//add key to map
	myDetails["hobby"] = "coding"
	fmt.Println("Added hobby to myDetails map:", myDetails["hobby"])
	fmt.Println("Updated Map My details:", myDetails)
	

	var jobform map[string]interface{} = make(map[string]interface{})
	
		jobform["name"] = "mahesa"
		jobform["position"] = "software engineer"
		jobform["cv_path"] = "/path/to/cv.pdf"
	
	if true {
		fmt.Println("If statement is true")
	}
	
	switch true {
	case true:
		fmt.Println("Switch case  is true")
	default:
		fmt.Println("Switch case is false")
	}
	var boolean1 bool = true
	switch {
	case boolean1  :
		fmt.Println("Switch case boolean1 is true")
	case false:
		fmt.Println("Switch case is false")
		default:
		fmt.Println("Switch case is default")
	}


	//for loops
	for  i := 0; i < 5; i++{
		fmt.Println("For loop iteration:", i)
	}

	var jj int8

	for jj = 0; jj < 5; jj++ {
		fmt.Println("For loop iteration:", jj)
	}


	dbcolumnfetchexamplename := [5]string{"david", "john", "michael", "sarah", "emily",}
	fmt.Println("DB Column Fetch Example Name:", dbcolumnfetchexamplename)
	fmt.Println("fetching row example ")

	for rows := 0; rows < len(dbcolumnfetchexamplename); rows++ {
		fmt.Println("Row index", rows, ":", dbcolumnfetchexamplename[rows])
	}
	fmt.Println("for with statement example")
	//declared initialization outside of the for loop
	var index int = 0
	for index < 5 {
		fmt.Println("For loop iteration:", index)
		index++
	}
	//for loop with underscore _
	for _, value := range dbcolumnfetchexamplename {
		fmt.Println("Value:", value)
	}

	//continue and break statement
	fmt.Println("Continue statement example")
	for jjii := 0 ; jjii < 10; jjii++ {
		if jjii%2 == 0 {
			continue
		}
}


	fmt.Println("success run")
}

func add(a int, b int) int {
	return a + b
}

