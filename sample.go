package main

import "fmt"

func main() {
	var name1 string="Hi World"
	var name2  = "Hello Go"
	var name3 string
	fmt.Println(name1,name2,name3)


	name1="Black"
	name2="white"
	fmt.Println(name1,name2,name3)

	//we can use this only inside a  function
	name4:="Strong"
	fmt.Println(name4 )


	var age1 int = 18
	var age2 int8 = 20
	var age3 int16=2000
	fmt.Println(age1,age2,age3)

	var mark1 float32=89.5
	var mark2 float64=99.99
	fmt.Println(mark1,mark2)
}