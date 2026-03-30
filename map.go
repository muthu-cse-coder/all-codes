package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var input string
	fmt.Println("Enter the Key :")
	fmt.Scanln(&input)
	student := map[string]int{
		"Muthu":   1,
		"Selvan":  2,
		"Vasanth": 3,
		"Subash":  4,
		"chandru": 7,
	}

	student["Sudali Muthu"] = 5
	delete(student, "chandru")
	// check key
	check, ok := student[input]
	if !ok {
		fmt.Printf("Not Found Student ")
		return
	}
	fmt.Printf("Roll Number is :%d\n", check)

	for key, value := range student {
		fmt.Printf("Key is: %s  Value is: %d\n", key, value)

	}
	//json convert
	data, _ := json.Marshal(student)
	fmt.Println("===============Json Formate===================")
	fmt.Println(string(data))
}
