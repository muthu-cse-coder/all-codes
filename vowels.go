package main
import (
	"fmt" 
	"strings"
)
func main(){
	var input string
	count := 0 
	fmt.Println("Entre the Charcter")
	fmt.Scanln(&input)
	low :=strings.ToLower(input)
	ch := [] rune(low)
	for _, i := range ch{
		if i =='a' || i =='e' || i =='i' || i =='o' || i =='u'{
			count = count + 1
		fmt.Printf("Entered the character %c : is Vowel", i)
		
	}else{
		fmt.Printf("Entered the character %c : is not Vowel",i)	
	}
		
	}
	fmt.Printf("%d",count)
	
}