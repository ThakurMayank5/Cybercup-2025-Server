package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
)

type App struct {
	Router          *mux.Router
	user_store      map[string]User
	volunteer_store map[string]Volunteer
	victim_store    map[string]Victim
	emergency_store map[string]Emergency
	storeLock       sync.Mutex
}

type Volunteer struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Victim struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type User struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Contact string `json:"contact"`
}

type Emergency struct {
	ID          string      `json:"id"`
	VictimID    string      `json:"victimId"`
	Description string      `json:"description"`
	Coordinates Coordinates `json:"coordinates"`
}

func NewApp() *App {
	a := &App{
		Router:          mux.NewRouter(),
		user_store:      make(map[string]User),
		volunteer_store: make(map[string]Volunteer),
		victim_store:    make(map[string]Victim),
		emergency_store: make(map[string]Emergency),
	}
	a.routes()
	return a
}

func (a *App) routes() {
	a.Router.HandleFunc("/", a.handleRoot).Methods(http.MethodGet)
	a.Router.HandleFunc("/add-user", a.handleAddUser).Methods(http.MethodPost)
	a.Router.HandleFunc("/users", a.handleListUsers).Methods(http.MethodGet)
	a.Router.HandleFunc("/add-volunteer", a.handleAddVolunteer).Methods(http.MethodPost)
	a.Router.HandleFunc("/add-victim", a.handleAddVictim).Methods(http.MethodPost)
	a.Router.HandleFunc("/add-emergency", a.handleAddEmergency).Methods(http.MethodPost)
}

func (a *App) handleAddEmergency(w http.ResponseWriter, r *http.Request) {

	var e Emergency
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&e); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	a.emergency_store[e.ID] = e

}

func (a *App) handleAddVolunteer(w http.ResponseWriter, r *http.Request) {

	var v Volunteer
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&v); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	a.volunteer_store[v.ID] = v

}

func (a *App) handleAddVictim(w http.ResponseWriter, r *http.Request) {

	var v Victim
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&v); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	a.victim_store[v.ID] = v

}

func (a *App) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!"))
}

func (a *App) handleAddUser(w http.ResponseWriter, r *http.Request) {
	var u User
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&u); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	fmt.Printf("Received user: %+v\n", u)

	a.storeLock.Lock()
	a.user_store[u.ID] = u
	a.storeLock.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(u)
}

func (a *App) handleListUsers(w http.ResponseWriter, r *http.Request) {
	a.storeLock.Lock()
	users := make([]User, 0, len(a.user_store))
	for _, u := range a.user_store {
		users = append(users, u)
	}
	a.storeLock.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func main() {
	app := NewApp()
	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, app.Router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
