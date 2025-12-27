package main

import "fmt"

func main() {
	fmt.Println("GO Ahead GO")
	var fileName string = "test.go"
	fmt.Println(fileName)
	var nameLessValue string

	fmt.Println(`nameLessValue is: `, nameLessValue)
	fmt.Printf("type for this value is : %T \n", nameLessValue)

	defineNameWithoutVarKeyword := "Go Lang is Differnet"
	fmt.Printf("type for this value is : %T \n", defineNameWithoutVarKeyword)
	fmt.Println(defineNameWithoutVarKeyword)
	fmt.Println("-----------------------------------")
	// Numbers
	var num1 int = 8813789721398 //This depends on our pc . If our pc is 32 then this is 32 bit or 64 then 64 bit
	var num2 int8 = -128         // Numbers range is -128 to 128
	var num3 int32 = -32183129
	var num4 uint = 5 //only positive numbers
	num5 := 989898989

	var float32 float32 = 32
	fmt.Println(num1, num2, num3, num4, num5, float32)
	fmt.Println("-------------------Interesting--------------")
	// ! logs
	name := "The Real J"
	age := 15.27
	fmt.Printf("My name is %v and i am %-10f \n", name, age)

	log := "[%s] Chek line %d \n"
	fmt.Printf(log, "Error", 45)

	savedStr := fmt.Sprintf(log, "Xeta", 67)
	savedStr2 := fmt.Sprintf("[%s]=> You have warn in %q line", "LOG", "127")
	fmt.Println(savedStr)
	fmt.Println(savedStr2)
	print("i can print. Not Recommended using in Production")
	println("------------------------------Arrays------------------")
	println("------------------------------Arrays------------------")
	println("------------------------------Arrays------------------")
	var ages [3]int = [3]int{5, 7, 9}
	fmt.Println(ages)

	var random = [5]int{7, 9, 11, 0, 0}
	channels := [4]string{"a.com", "b.com", "c.com", "d.com"}
	fmt.Println(random, "\nlength : ", len(random))
	fmt.Println(channels)

	var scores = []int{10, 12, 55}
	scores[1] = 0
	fmt.Println(scores)
	scores = append(scores, 192)
	fmt.Println(scores)

	var arrayVia3Elem [3]int = [3]int{10, 42}
	fmt.Println("you cant do this: append(arrayVia3Elem[31])")
	fmt.Println("Append working with slices not arrays")
	//you can do this:
	arrayVia3Elem[2] = 32

	fmt.Println(arrayVia3Elem)

	var interestingArr []any = []any{"x", "px", 12312}

	fmt.Println(interestingArr)

	var array = [...]any{"px", "tx", "qx", 15000}
	fmt.Println(array)

	var liquids [3]string = [3]string{"cola", "cola2"}
	var placs [3]int = [3]int{7, 8}

	fmt.Println(liquids)
	fmt.Println(placs)
	println("------------------------------Ranges------------------")
	println("------------------------------Ranges------------------")
	println("------------------------------Ranges------------------")
	var stringArray [7]string = [7]string{"yoshi", "dumba", "rakterz", "limat", "rimtov", "xqwet", "foopita"}
	from1To3 := stringArray[0:3]
	from1ToEnd := stringArray[0:]
	fromStartTo5 := stringArray[:3]
	from2To5 := stringArray[1:5]
	fmt.Println(from1To3)
	fmt.Println(from1ToEnd)
	fmt.Println(fromStartTo5)
	fmt.Println(from2To5)
	arraychanged := append(from2To5, "timay")
	fmt.Println(arraychanged)

}
