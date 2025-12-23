package main

import "fmt"


func main(){
	age:=45

	fmt.Println(age<=50)
	fmt.Println(age>=50)
	fmt.Println(age==50)
	fmt.Println(age!=50)
	fmt.Println()

	if age<30{
		fmt.Println("age is less than 30")
	}else if age<40{
		fmt.Println("age is less than 40")
	}else{
		fmt.Println("age is greater than 40")
	}
	fmt.Println()


	fruits:=[]string{"apple","mango","orange","banana"}
	for idx,val := range fruits{
		if idx==1{
			fmt.Println("counting at pos",idx)
			continue
		}
		if idx>2{
			fmt.Println("Breaking at pos",idx)
			break
		}
		fmt.Printf("the value at pos %v is %v \n",idx,val)
	}
}