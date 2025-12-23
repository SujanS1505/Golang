package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')

	return strings.TrimSpace(input), err
}

func createbill() bill {
	reader := bufio.NewReader(os.Stdin)

	//fmt.Print("Enter bill name:")
	//name, _ := reader.ReadString('\n')
	//name = strings.TrimSpace(name)
	name, _ := getInput("Enter bill name: ", reader)

	b := newbill(name)
	fmt.Println("Created the bill for ", b.name)

	return b
}

func promptoptions(b bill) {
	reader := bufio.NewReader(os.Stdin)

	opt, _ := getInput("Choose option(a-add item, s-save bill, t-add tip): ", reader)

	switch opt {
	case "a":
		name, _ := getInput("Enter item name: ", reader)
		price, _ := getInput("Enter item price: ", reader)

		p, err := strconv.ParseFloat(price, 64)
		if err != nil {
			fmt.Println("Invalid price. Please try again.")
			promptoptions(b)
		}
		b.additem(name, p)
		fmt.Println("Item added successfully")
		promptoptions(b)

	case "s":
		b.save()
		fmt.Println("You saved the file", b.name)

	case "t":
		tip, _ := getInput("Enter tip amount: ", reader)

		t, err := strconv.ParseFloat(tip, 64)
		if err != nil {
			fmt.Println("Invalid tip amount. Please try again.")
			promptoptions(b)
		}
		b.updatetip(t)
		fmt.Println("Tip updated successfully")
		promptoptions(b)

	default:
		fmt.Println("Invalid option")
		promptoptions(b)
	}
}

func main() {
	mybill := createbill()
	promptoptions(mybill)
	
}
