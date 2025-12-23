package main
import "fmt"

//We should mention the array size so that the elements in the array should also contain the exact same number. In this case it is 4
func main(){
	var arr [4]int = [4]int {10,20,30,40}
	var arr2 = [3]int {1,2,3}
	names:= [3]string {"ram","sam","ramesh"}

	fmt.Println(arr)
	fmt.Println(arr2,len(arr2))
	fmt.Println(names,len(names))


	//slice
	var scores = []int{100,120,80}
	scores[1]=25
	fmt.Println(scores)

	scores = append(scores,60)
	fmt.Println(scores,len(scores))

	ranger:=scores[1:3]
	ranged:=scores[2:]

	fmt.Println(ranger)
	fmt.Println(ranged)
 
	ranger=append(ranger,1000)
	fmt.Println(ranger)

}