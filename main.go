package main

import (
	"fmt"
	"os"
)



func main() {
	def := "\033[0m"
	red := "\033[31m"
	megenta:="\033[35m"
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	files , error := os.ReadDir(dir)
	
	if error != nil {
		fmt.Println("Error ", error)
		return
	}

	for _,file  := range files {
		if file.IsDir(){
			fmt.Println("📁" ,red + file.Name() + def)
		}else {
			fmt.Println("📄" ,  megenta+ file.Name() + def)
		}
	} 
}