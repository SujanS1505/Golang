 package main

 import(
	"fmt"
	"strings"
 )

func getinitials(n string) (string,string){
	s:=strings.ToUpper(n)
	names:= strings.Split(s," ")

	var initials []string
	for _, v := range names{
		initials=append(initials,v[:1])
	}

	if len(initials)>1{
		return initials[0],initials[1]
	}

	return initials[0],"_"
}


 func main(){
	fn,sn := getinitials("Iron Man")
	fmt.Println(fn,sn)
	fn2,sn2 := getinitials("Captain")
	fmt.Println(fn2,sn2)
 }