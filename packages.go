package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	greeting := "Hello Guyzz"

	fmt.Println(strings.Contains(greeting, "Hello"))
	fmt.Println(strings.Contains(greeting, "hi"))
	fmt.Println(strings.ReplaceAll(greeting, "Hello", "hi"))
	fmt.Println(strings.ToUpper(greeting))
	fmt.Println(strings.Index(greeting, "ll"))
	fmt.Println(strings.Split(greeting, " "))

	marks := []int{23, 67, 34, 98, 17, 6}
	sort.Ints(marks)
	fmt.Println(marks)


	idx:=sort.SearchInts(marks,34)
	fmt.Println(idx)
	

	names:=[]string {"luffy","zoro","sanji","roger","messi"}
	sort.Strings(names)
	fmt.Println(names)
	fmt.Println(sort.SearchStrings(names,"sanji"))

}
