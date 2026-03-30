package main
import "fmt";
func main(){
	
		var num int
		   prime := "fale"
		fmt.Println("Entre the Number :")
		fmt.Scanln(&num)
		for i:=2;i<=num;i++{
			if i%2==0{
				prime = "true"
			}
		}
		if(prime == "true"){
			fmt.Println("It is Prime Numer")
		}else{
			fmt.Println("It is not Prime Numer")
		}
	}
