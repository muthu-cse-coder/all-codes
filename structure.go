package main
import "fmt"
type student struct{
		name string
		age int
		dept string
	}
func main(){
	
	var data student
	data.name ="Muthu Selvan E"
	data.age = 22
	data.dept = "CSE"

	fmt.Println(data.name)
	fmt.Println(data.age)
	fmt.Println(data.dept)
}