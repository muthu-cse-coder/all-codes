package main
import "fmt"
func main(){
	// -----sample -----

	// for i:=0;i<=10;i++{
	// 	fmt.Println(i)
	// }

	// -----suppose using while alternative ----

	// i:=1
	// for i<=10 {
	// 	fmt.Println(i)
	// 	i++
	// }

	// ------Peroblem statment Reverse Number
	
	var num int
	fmt.Println("Entre the Number")
	fmt.Scanln(&num)
	// reverse :=0
	// for 0<num{
	// 	a:=num%10
	// 	reverse =reverse* 10 +a
	// 	num /= 10 
	// }
	// fmt.Println(reverse)

	// ------Peroblem statment find Factorial Num
	fact :=1
	for num >0{
		fact = fact* num
		num--
	}
	fmt.Printf("Factorial %d is",fact)


}