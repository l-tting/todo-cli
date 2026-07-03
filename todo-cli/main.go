package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
    var id int
	var done bool
    var variant string
    

	for {

		fmt.Println("Enter task id:")
		fmt.Scanln(&id)
		
		

		fmt.Println("Enter task name:")
		name,_ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		fmt.Println("Enter true or false:")
		fmt.Scanln(&done)

		fmt.Println(id)
		fmt.Println(name)

		StoreTasks(id, name, done)
		fmt.Println(tasks)

		fmt.Println("Add another task (y/n):")
		fmt.Scanln(&variant)

		
	    if strings.ToLower(variant) == "n"{
			break
		}

	}

}
