package main
import(
	"fmt"
)

func main(){
	var menu map[string]float64 = map[string]float64{
		"juice":6.7,
		"rice":3.5,
		"fries":4.8,
		"cake":5.5,
	}
	fmt.Println(menu)
	fmt.Println(menu["juice"])

	for i,j := range menu{
		fmt.Println(i,j)
	}

	std_id := map[int]string{
		1:"rana",
		2:"kamal",
		3:"vikranth",
	}

	fmt.Println(std_id)
	fmt.Println(std_id[2])

	std_id[1]="Rahman"
	fmt.Println(std_id)
}

