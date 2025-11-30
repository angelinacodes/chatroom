package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type elevatorState struct {
	Id int64 
	AtFloor int64
	Occupents []int64 //filled with user ID
}

// type user struct {
// 	Id int64
// 	InElevator int64 //elevator id or empty
// 	AtFloor int64 //floor number or empty when in elevator
// }

type Store struct {
	Clients   []*websocket.Conn
    Users     map[string]bool
    Elevators []elevatorState
}

var (
	store = Store{
		Clients: []*websocket.Conn{},
		Users: make(map[string]bool),
		Elevators: make([]elevatorState, 4),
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
	currentClients := store.Clients
	store.Clients = append(currentClients, conn)
	mu.Unlock()

	defer func() {
		//remove on disconnect (this runs when ws connect is disconnected on client's end?)
		mu.Lock()
		currentClients := store.Clients
		for i, c := range currentClients {
			if(c == conn){
				store.Clients = append(currentClients[:i], currentClients[i+1:]...)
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
		clients := store.Clients
		mu.Unlock()

		for _, client := range clients {
			client.WriteMessage(websocket.TextMessage, msg)
		}
	}
}

func handleAddUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var body map[string]string
	json.NewDecoder(r.Body).Decode(&body) 

	mu.Lock()
	currentUsers := store.Users
	nameToCheck := body["name"]
	_, exists := currentUsers[nameToCheck]
	if !exists {
		currentUsers[nameToCheck] = true
		store.Users = currentUsers
	}
	mu.Unlock()

	if !exists {
		json.NewEncoder(w).Encode(map[string]string{"message": "success"})
	} else {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "already exists"})	
	}
}

func handleGetElevators(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	mu.Lock()
	elevators := store.Elevators
	mu.Unlock()

	json.NewEncoder(w).Encode(map[string][]elevatorState{"elevators": elevators})

}

func handleGetUsers (w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	mu.Lock()
	users := store.Users
	mu.Unlock()

	json.NewEncoder(w).Encode(map[string]map[string]bool{"users": users})

}

func main() {
    http.HandleFunc("/", handleHome)
	http.HandleFunc("/ws", handleWs)
	http.HandleFunc("/user/new", handleAddUser)
	http.HandleFunc("/elevators", handleGetElevators)
	http.HandleFunc("/users", handleGetUsers)

    fmt.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
