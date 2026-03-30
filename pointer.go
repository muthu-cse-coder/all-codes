package main
import "fmt"
func main(){
	// pointer
	var i int = 0
	 var ptr *int =&i
	 var ptrr **int = &ptr
	fmt.Println(ptr)
	fmt.Println(ptrr)

}