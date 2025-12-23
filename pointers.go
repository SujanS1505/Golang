package main

import "fmt"

func updates (x *string){
	*x="Vikram"
}

func main(){
	name:="rolex"
	//updates(name)
	fmt.Println(name)


	m:=&name
	fmt.Println("memory address of name is:",m)
	fmt.Println("value at memory address is:",*m)

	updates(m)
	fmt.Println(name)


}