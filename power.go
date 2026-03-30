package main
import "fmt"
func main(){
	var base int 
	var exp int
	 mul := 1
	fmt.Println("Enter the base and Exponent :")
	fmt.Scanln(&base,&exp)
	fmt.Println(base,exp)
	for exp >0{
		mul *= base 
		exp --
	}
	fmt.Println(mul)

}