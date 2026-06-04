package main

import (
	"errors"
	"fmt"
	"strings"
)

// Functions
func add(a int, b int) int {
	return a + b
}

func printMessage(message string) {
	fmt.Println(message)
}

func intDivision(a int, b int) (int, int, error) {
	var err error

	if b == 0 {
		err = errors.New("division by zero is not allowed")
		return 0, 0, err
	}
	var result int = a / b
	var remainder int = a % b
	return result, remainder, nil
}

// structs
type gasEngine struct {
	mpg       uint
	gallons   uint
	ownerInfo owner
}

type electricEngine struct {
	mpkwh uint
	kwh   uint
}

type owner struct {
	name string
	age  uint
}

func (e gasEngine) milesLeft() uint {
	return e.mpg * e.gallons
}

func (e electricEngine) milesLeft() uint {
	return e.mpkwh * e.kwh
}

type engine interface {
	milesLeft() uint
}

func canMakeIt(e engine, miles uint) {
	if miles <= e.milesLeft() {
		fmt.Printf("You can make it! You have %v miles left \n", e.milesLeft())
	} else {
		fmt.Printf("You cannot make it! You only have %v miles left \n", e.milesLeft())
	}
}

func main() {
	fmt.Println("Hello World")
	var intNum int = 12333
	fmt.Println(intNum)

	var floatNum float64 = 77.8989
	fmt.Println(floatNum)

	var num1, num2 int = 10, 20
	fmt.Println(num2 / num1)
	fmt.Println(num2 % num1)

	var newString string = "Hellooooo"
	fmt.Println(newString)

	var anotherString string = `This 
is a 
multiline string`
	fmt.Println(anotherString)

	var concString string = "Hello " + "World"
	fmt.Println(concString)

	fmt.Println("The length of the string is:", len(newString))

	var myRune rune = 'A'
	fmt.Println(myRune)

	var myBoolean bool = true
	fmt.Println(myBoolean)

	// Shortcuts
	myInt := 42
	fmt.Println(myInt)

	fmt.Println(num1, num2)

	const Pi float64 = 3.14159
	fmt.Println(Pi)

	fmt.Println(add(13, 45))

	printMessage("Hi this is a message, please reply")

	var quotient, remainder, err = intDivision(10, 3)
	if err != nil {
		fmt.Println("Error:", err.Error())
	}
	fmt.Printf("Quotient: is %v, Remainder is %v \n", quotient, remainder)

	if 1 == 1 && 2 == 2 {
		fmt.Println("Both conditions are true")
	}

	switch {
	case err != nil:
		fmt.Println("Error:", err.Error())
	case remainder == 0:
		fmt.Println("The division is exact")
	default:
		fmt.Println("The division is not exact")
	}

	var intArray [3]int32 = [3]int32{34, 53, 89}
	fmt.Println(intArray)
	fmt.Println(&intArray[1])

	var intSlice []int = []int{1, 2, 4, 5}
	fmt.Println(intSlice)
	intSlice = append(intSlice, 5)
	fmt.Println(intSlice)

	var intSlice2 []int32 = make([]int32, 5, 8)
	fmt.Println(intSlice2)

	var myMap map[string]int = make(map[string]int)
	myMap["Alice"] = 30
	myMap["Bob"] = 34
	fmt.Println(myMap)

	var age, exists = myMap["Alice"]
	if exists {
		fmt.Printf("Alice's age is %v \n", age)
	} else {
		fmt.Println("Alice's age not found")
	}

	for name, age := range myMap {
		fmt.Printf("%v is %v years old \n", name, age)
	}

	for i := 0; i < 10; i++ {
		fmt.Printf("the value of i is: %v \n", i)
	}

	var strSlice = []string{"Go ", "is ", "awesome"}
	var strBuilder strings.Builder
	for i := range strSlice {
		strBuilder.WriteString(strSlice[i])
	}
	fmt.Println(strBuilder.String())

	var myEngine gasEngine = gasEngine{mpg: 45, gallons: 23, ownerInfo: owner{name: "Heidi", age: 34}}
	fmt.Println(myEngine.mpg, myEngine.gallons, myEngine.ownerInfo.name, myEngine.ownerInfo.age)

	canMakeIt(myEngine, 1000)

	//pointers
	var p *int32 = new(int32)
	var i int32 = 43
	fmt.Printf("The value p points to is %v \n", *p)
	fmt.Printf("The value of i is %v \n", i)
	*p = 67
	fmt.Printf("The value p points to now is %v \n", *p)
	fmt.Printf("The address of p is %v \n", p)
}
