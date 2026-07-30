# CLI To Do Manager

A lightweight, terminal-based todo list application built in Go. It allows you to manage tasks directly from your command line, storing your tasks locally in a JSON file.

## Features
- Add tasks: Easily queue up new todo items.
- List tasks: View pending and completed tasks right in your terminal.
- Mark complete: Cross items off your list when finished.
- Persistent storage: Tasks are saved locally in ```todos.json```.

## Installation

Clone the repository and build it locally.

```
git clone https://github.com/literallyrounak/cli-todo.git
cd cli-todo
go build cli-todo -o todo
```

## Project Structure

```
|
|-main.go
|-todo.go
|-storage.go
|-cmd.go
|_todos.json
```

## How to Use

```./todo -add "Task1"``` - Add any task

```./todo -list ``` - List out all the tasks

```./todo -toggle 0``` - Toggle Done/Not any task by their index

```./todo -edit 0:"NewTask1"``` - Edit any task by in format: index:"New Title"

```./todo -delete 0``` - Delete any task by their index
