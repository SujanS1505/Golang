package main
import "fmt"

//Normal Print function would print the statements in the same line but whereas Println would print the upcoming statements in the next line
func main(){
	age:=18
	name:="Ram"

	fmt.Print("hello")
	fmt.Print("world \n")
	fmt.Print("Mate \n")

	fmt.Println("My name is",name, "and my age is",age)

	fmt.Printf("my name is %v and my name is %v \n",name,age)
	fmt.Printf("my name is %q and my name is %v \n",name,age)
	fmt.Printf("The type of age is %T \n",age)
	//In the above example,%q is used to give quotes to string,%v is used to directly display the string an %T is used to give type of the string

	fmt.Printf("The point is %f points \n",22.56)
	fmt.Printf("The point is %0.2f points \n",22.56)


	//We can save formatted string using Sprintf
	var happy = fmt.Sprintf("my name is %v and my name is %v \n",name,age)
	fmt.Println("The string is :",happy)
}
