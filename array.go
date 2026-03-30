package main
import "fmt"
func main(){
	// .....sample array.....
	//  array := [5]int{1,2,3,4,5}
	// fmt.Println(array[0])

	// ......user get array......
	var size int
	var array[10] int
	fmt.Println("Enter the Size:")
	fmt.Scanln(&size)
	fmt.Println("Enter the array :")
	for i:=0;i<=size;i++{
		fmt.Scanln(&array[i])
	}
	fmt.Printf("Array :")
	for i:=0;i<=size;i++{
		fmt.Printf(" %d ",array[i])
	}
}
