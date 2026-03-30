package main
import "fmt" 
func main(){
	var num int
	// -------type 1-------
	fmt.Println("Enter the Number")
	fmt.Scanln(&num)
	if num % 2 == 0 {
		fmt.Printf("Give Number is %d is: even\n",num)
	} else {
		fmt.Printf("Give Number is %d is: odd",num)
	}

	// --------type 2-------

	// result := "odd"
	// if num%2==0{
	// 	result ="Even"
	// }
	// fmt.Println("Given Number ",num,"is",result)
}