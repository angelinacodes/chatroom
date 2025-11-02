package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type Todo struct {
	Title string
	Completed bool
}

var (
	store = map[string]interface{}{
		"todos": []Todo{},
		"clients": []*websocket.Conn{},
		"users": make(map[string]bool),
	}
	mu sync.Mutex
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Allow all origins
}

func handleHome(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello, World!")
}

func handleWs(w http.ResponseWriter, r *http.Request) {
	conn, _ := upgrader.Upgrade(w, r, nil) //upgrade from http to ws

	// add the new client
	mu.Lock()
	currentClients := store["clients"].([]*websocket.Conn)
	store["clients"] = append(currentClients, conn)
	mu.Unlock()

	defer func() {
		//remove on disconnect (this runs when ws connect is disconnected on client's end?)
		mu.Lock()
		currentClients := store["clients"].([]*websocket.Conn)
		for i, c := range currentClients {
			if(c == conn){
				store["clients"] = append(currentClients[:i], currentClients[i+1:]...)
				break
			}
		}
		mu.Unlock()
		conn.Close()
	}()

	//broadcasting message
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		mu.Lock()
		clients := store["clients"].([]*websocket.Conn)
		mu.Unlock()

		for _, client := range clients {
			client.WriteMessage(websocket.TextMessage, msg)
		}
	}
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

func handleAddUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var body map[string]string
	json.NewDecoder(r.Body).Decode(&body) 

	mu.Lock()
	currentUsers := store["users"].(map[string]bool)
	nameToCheck := body["name"]
	_, exists := currentUsers[nameToCheck]
	if !exists {
		currentUsers[nameToCheck] = true
		store["users"] = currentUsers
	}
	mu.Unlock()
	
	if !exists {
		json.NewEncoder(w).Encode(map[string]string{"message": "success"})
	} else {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "already exists"})	
	}
}

func main() {
    http.HandleFunc("/", handleHome)
	http.HandleFunc("/todos", getTodos)
	http.HandleFunc("/todos/add", addTodos)
	http.HandleFunc("/ws", handleWs)
	http.HandleFunc("/user/new", handleAddUser)

    fmt.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
