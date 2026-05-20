package main

import "fmt"
//import "math"
//import "secon"
type Product struct{
	Name string
	Price int
}
func main() {
	fmt.Println("Number 1 problem solved")
	for i := 2; i <= 20; i++ {
		if i%2 == 0 {
			fmt.Println("Even number:", i)
		}
	}
	fmt.Println("end of Number 1 problem")


	fmt.Println("Number 2 problem solved")
	fmt.Println("calculating Result:", calculate(13, 5, "+"))
	fmt.Println("calculating Result:", calculate(20, 5, "-"))
	fmt.Println("calculating Result:", calculate(9, 5, "*"))
	fmt.Println("calculating Result:", calculate(10, 5, "/"))
	fmt.Println("end of Number 2 problem")

	fmt.Println("Number 3 problem solved")
	var arrays = [...]int{10, 20, 30, 40, 50}
	var aaa int
	for ii := 0 ; ii< len(arrays); ii++ {
		aaa += arrays[ii]
	}
	fmt.Println("Sum of all arrays:", aaa)
	fmt.Println("Array:", arrays)
	fmt.Println("Length of Array:", len(arrays))
	fmt.Println("average of arrays is :", float64( aaa/len(arrays)))
	fmt.Println("end of Number 3 problem")

	fmt.Println("Number 4 problem solved")
	var students = map[string]any{
		"name": "Mahesa",
		"age": 25,
		"Alamat": "Jakarta",
		"mahasiswa": true,
	}
	fmt.Println("Student Name:", students["name"])
	fmt.Println("Student Age:", students["age"])
	fmt.Println("end of Number 4 problem")
	
	fmt.Println("Number 5 problem solved")
	var products = []Product{
		{"Laptop", 1000},
		{"Mouse", 50},
		{"Keyboard", 80},
	}
	var slice1 []Product
	slice1 = products[:3]
	fmt.Println("Products in slice1:", slice1)
	fmt.Println("end of Number 5 problem")

}
//function for number 2 problem
func calculate(a int, b int, opr string) int {
	var answer int
	switch opr {
	case "+":
		answer = a + b
	case "-":
		answer = a - b
	case "*":
		answer = a * b
	case "/":
		if b !=0 && a != 0 {
			answer = a / b
		} else {
			fmt.Println("Error: Division by zero")
			answer = 0
		}
	}
	return answer
}
