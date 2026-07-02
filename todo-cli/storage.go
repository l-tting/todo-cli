package main

import (
	// "fmt"
)

var tasks []Task

func StoreTasks(id int, name string,done bool)  []Task{

	task := Task{
		ID: id,
		Name: name,
		Done: done,
	}
	tasks = append(tasks, task)
	return tasks
}
