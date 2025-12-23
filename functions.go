package main

import(
	"fmt"
	"math"
)


func welcome(n string){
	fmt.Printf("Good morning %v \n",n)
}

func bye(n string){
	fmt.Println("bye bye",n)
}


func cycle(n []string, f func(string)){
	for _,v :=range n{
		f(v)
	}
}



func area(r float64) float64{
	return math.Pi*r*r
}



func main(){
	welcome("Alex")
	welcome("Vikram")
	bye("Arun")
	fmt.Println()
	
	cycle([]string{"amar","vikram","rolex","leo"},welcome)
	fmt.Println()

	a:=area(10.5)
	a2:=area(15)
	fmt.Println(a,a2)
	fmt.Println(area(10))

}