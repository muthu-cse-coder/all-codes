package main
import "fmt"
func main(){
	data:= big(5,6)
	fmt.Printf("this num %d is big",data)
}
func big(a int ,b int) int{
	if a>b{
		return a
	}else{
		return b
	}
}