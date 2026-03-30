package main
import "fmt"
func main(){
	var array = []int{1,2,3,4,5,6}
	var slice []int = array[2:3] 
	var s[]int = make([]int, 3)
	s = append(s, 10)
	fmt.Println(slice)
	fmt.Println(s)
	fmt.Println("len:",len(slice),"capcity:",cap(slice))
	fmt.Printf("len = %d",len(s))
}