package main
import "fmt"

func main(){
	x:=0

	//Like While Loop
	for x<5{
		fmt.Println("value of x is:",x)
		x++
	}
	fmt.Println("")

	//for loop
	for i:=0; i<5; i++{
		fmt.Println("value of i is:",i)
	}
	fmt.Println("")

	//looping through an array slice
	names:=[]string{"ronaldo","messi","neymar","ramos"}

	for i:=0;i<len(names);i++{
		fmt.Println("Values of i is:",names[i])
	}


	for idx,val := range names{
		fmt.Printf("the value at index %v is %v \n",idx,val)

	}

}