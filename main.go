package main

import (
	"fmt"
)

func main() {
	fmt.Println("### TODO APP ###")
	todos := Todos{}
	storage := newStorage[Todos]("todos.json")
	storage.Load(&todos)
	cmdFlags := NewCmdFlags()
	cmdFlags.Execute(&todos)
	storage.Save(todos)
}
