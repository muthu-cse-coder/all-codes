package main
import (
	"bufio" 
	"fmt" 
	"os")
func main(){
	// const  a int = 10
	// fmt.Println(a)
	// var Number,b int
	// fmt.Println("Enter the Name")
	// fmt.Scanln(&Number,&b)
	// fmt.Println(Number+b)
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the Full Name :")
	name,_ := reader.ReadString('\n')
	fmt.Println("Your Name Is :",name)


}