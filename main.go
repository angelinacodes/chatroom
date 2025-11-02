package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Todo struct {
	Title string
	Completed bool
}

var (
	store = map[string]interface{}{
		"todos": []Todo{},
		"others": "",
	}
	mu sync.Mutex
)


func handleHome(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello, World!")
}

func getData(w http.ResponseWriter, r *http.Request) {

}

func getTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	mu.Lock()
	result := store["todos"]
	mu.Unlock()

	json.NewEncoder(w).Encode(result)
}

func addTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var body map[string]string
	json.NewDecoder(r.Body).Decode(&body) //decodes POST request body
	
	mu.Lock()
	currentTodo := store["todos"].([]Todo)
	store["todos"] = append(currentTodo, Todo{Title: body["value"], Completed: false})
	result := store["todos"]
	mu.Unlock()

	json.NewEncoder(w).Encode(result)
}

func main() {
    http.HandleFunc("/", handleHome)
	http.HandleFunc("/todos", getTodos)
	http.HandleFunc("/todos/add", addTodos)

    fmt.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
