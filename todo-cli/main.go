package main

import (
	"fmt"
	"strings"
)

func main() {
	var id int
	var name string
	var done bool
	var variant string

	for {

		fmt.Println("Enter task id:")
		fmt.Scanln(&id)

		fmt.Println("Enter task name:")
		fmt.Scanln(&name)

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
