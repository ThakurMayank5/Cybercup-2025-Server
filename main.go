package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type App struct {
	Router               *mux.Router
	emergency_store      map[string]Emergency
	assigned_emergencies map[string]string // emergencyID -> responderID
	responder_store      map[string]Responder
	storeLock            sync.RWMutex // Changed to RWMutex for better read concurrency
	FirebaseAuth         *auth.Client
	FirestoreClient      *firestore.Client
}

type ResponderType string

const (
	Doctor      ResponderType = "Doctor"
	Firefighter ResponderType = "Firefighter"
	Police      ResponderType = "Police"
	NGO         ResponderType = "NGO"
	Volunteer   ResponderType = "Volunteer"
)

type Responder struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Type        ResponderType `json:"type"`
	Email       string        `json:"email"`
	Phone       string        `json:"phone"`
	Radius      float64       `json:"radius"`
	Coordinates Coordinates   `json:"coordinates"`
	HelperIndex int           `json:"helperIndex"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type EmergencyType string

const (
	FireEmergency        EmergencyType = "Fire"
	MedicalEmergency     EmergencyType = "Medical"
	PoliceEmergency      EmergencyType = "Police"
	WomenSafetyEmergency EmergencyType = "WomenSafety"
	NaturalDisaster      EmergencyType = "NaturalDisaster"
	Accident             EmergencyType = "Accident"
)

type User struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Email                 string `json:"email"`
	Contact               string `json:"contact"`
	Address               string `json:"address"`
	DOB                   string `json:"dob"`
	PriorHealthConditions string `json:"priorHealthConditions"`
}

type Condition string

const (
	CriticalCondition       Condition = "Critical"
	HighlyCriticalCondition Condition = "HighlyCritical"
	FatalCondition          Condition = "Fatal"
)

type Emergency struct {
	ID                   string        `json:"id"`
	VictimID             string        `json:"victimId"`
	ResponderID          string        `json:"responderId"`
	Description          string        `json:"description"`
	Type                 EmergencyType `json:"type"`
	Status               string        `json:"status"`
	VictimCoordinates    Coordinates   `json:"victimCoordinates"`
	ResponderCoordinates Coordinates   `json:"responderCoordinates"`
	Condition            Condition     `json:"condition"`
	Distance             float64       `json:"distance"`
}

type CreateUserRequest struct {
	Name                  string `json:"name"`
	Email                 string `json:"email"`
	Contact               string `json:"contact"`
	Address               string `json:"address"`
	DOB                   string `json:"dob"`
	PriorHealthConditions string `json:"priorHealthConditions"`
	Password              string `json:"password"`
	Role                  string `json:"role"` // e.g., "user", "responder", "admin"
}

type CreateUserResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}

type CreateResponderRequest struct {
	Name        string        `json:"name"`
	Email       string        `json:"email"`
	Phone       string        `json:"phone"`
	Type        ResponderType `json:"type"`
	Radius      float64       `json:"radius"`
	Coordinates Coordinates   `json:"coordinates"`
	Password    string        `json:"password"`
}

type CreateResponderResponse struct {
	Responder Responder `json:"responder"`
	Token     string    `json:"token"`
}

type CreateEmergencyRequest struct {
	VictimID      string        `json:"victimId"`
	Description   string        `json:"description"`
	Location      Coordinates   `json:"location"`
	Condition     Condition     `json:"condition"`
	EmergencyType EmergencyType `json:"emergencyType"`
}

func NewApp() *App {
	// Initialize Firebase
	ctx := context.Background()

	// Option 1: Use service account JSON file
	// opt := option.WithCredentialsFile("path/to/serviceAccountKey.json")

	// Option 2: Use default credentials (GOOGLE_APPLICATION_CREDENTIALS env variable)
	opt := option.WithCredentialsFile("serviceAccountKey.json")

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Fatalf("error initializing firebase app: %v\n", err)
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		log.Fatalf("error getting Auth client: %v\n", err)
	}

	firestoreClient, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("error getting Firestore client: %v\n", err)
	}

	a := &App{
		Router:               mux.NewRouter(),
		emergency_store:      make(map[string]Emergency),
		assigned_emergencies: make(map[string]string),
		responder_store:      make(map[string]Responder),
		FirebaseAuth:         authClient,
		FirestoreClient:      firestoreClient,
	}

	// Load responders from Firestore into memory
	log.Println("Loading responders from Firestore...")
	iter := firestoreClient.Collection("responders").Documents(ctx)
	responderCount := 0

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Printf("Error loading responders: %v", err)
			break
		}

		var responder Responder
		if err := doc.DataTo(&responder); err != nil {
			log.Printf("Error converting document to responder: %v", err)
			continue
		}

		a.responder_store[responder.ID] = responder
		responderCount++
	}

	log.Printf("Loaded %d responders from Firestore", responderCount)

	a.routes()
	return a
}

func (a *App) routes() {
	// Remove asyncHandler - Go's http.Server already handles each request in its own goroutine
	a.Router.HandleFunc("/", a.handleRoot).Methods(http.MethodGet)
	a.Router.HandleFunc("/create-user", a.handleCreateUser).Methods(http.MethodPost)
	a.Router.HandleFunc("/users", a.handleListUsers).Methods(http.MethodGet)
	a.Router.HandleFunc("/users/{uid}", a.handleGetUser).Methods(http.MethodGet)
	a.Router.HandleFunc("/create-responder", a.handleCreateResponder).Methods(http.MethodPost)
	a.Router.HandleFunc("/responders", a.handleListResponders).Methods(http.MethodGet)
	a.Router.HandleFunc("/responders/{uid}", a.handleGetResponder).Methods(http.MethodGet)
	a.Router.HandleFunc("/create-emergency", a.handleCreateEmergency).Methods(http.MethodPost)
	a.Router.HandleFunc("/emergencies/{id}", a.handleGetEmergency).Methods(http.MethodGet)
	a.Router.HandleFunc("/check-assigned-emergency/{id}", a.checkAssignedEmergency).Methods(http.MethodGet)
	a.Router.HandleFunc("/update-emergency-responder-location", a.updateEmergencyResponderLocation).Methods(http.MethodPost)
	a.Router.HandleFunc("/update-emergency-victim-location", a.updateEmergencyVictimLocation).Methods(http.MethodPost)
	a.Router.HandleFunc("/cancel-emergency/{id}", a.cancelEmergency).Methods(http.MethodDelete)
	a.Router.HandleFunc("/resolve-emergency/{id}", a.resolveEmergency).Methods(http.MethodDelete)
}

func (a *App) resolveEmergency(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	emergencyID := vars["id"]

	if emergencyID == "" {
		http.Error(w, "emergency ID is required", http.StatusBadRequest)
		return
	}

	a.storeLock.Lock()

	responderID := a.emergency_store[emergencyID].ResponderID

	responder := a.responder_store[responderID]
	responder.HelperIndex += 1
	a.responder_store[responderID] = responder

	a.storeLock.Unlock()

	if responderID == "" {
		http.Error(w, "responder ID not found for this emergency", http.StatusNotFound)
		return
	}

	ctx := context.Background()
	_ = ctx

	_, err := a.FirestoreClient.Collection("responders").Doc(responderID).Update(ctx, []firestore.Update{
		{
			Path:  "helperIndex",
			Value: firestore.Increment(1),
		},
	})

	if err != nil {
		log.Printf("Error updating responder in Firestore: %v", err)
		http.Error(w, fmt.Sprintf("error updating responder in Firestore: %v", err), http.StatusInternalServerError)
		return
	}

	a.storeLock.Lock()
	defer a.storeLock.Unlock()

	delete(a.emergency_store, emergencyID)

	for responderID, assignedEmergencyID := range a.assigned_emergencies {
		if assignedEmergencyID == emergencyID {
			delete(a.assigned_emergencies, responderID)
			break
		}
	}
}

func (a *App) cancelEmergency(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	emergencyID := vars["id"]

	if emergencyID == "" {
		http.Error(w, "emergency ID is required", http.StatusBadRequest)
		return
	}

	a.storeLock.Lock()
	defer a.storeLock.Unlock()

	delete(a.emergency_store, emergencyID)

	for responderID, assignedEmergencyID := range a.assigned_emergencies {
		if assignedEmergencyID == emergencyID {
			delete(a.assigned_emergencies, responderID)
			break
		}
	}
}

func (a *App) updateEmergencyVictimLocation(w http.ResponseWriter, r *http.Request) {

	var req struct {
		EmergencyID string      `json:"emergencyId"`
		Coordinates Coordinates `json:"coordinates"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	newDistance := DistanceBetween(req.Coordinates, a.emergency_store[req.EmergencyID].ResponderCoordinates)

	a.storeLock.Lock()
	defer a.storeLock.Unlock()

	emergency, exists := a.emergency_store[req.EmergencyID]
	if !exists {
		http.Error(w, "emergency not found", http.StatusNotFound)
		return
	}

	emergency.VictimCoordinates = req.Coordinates
	emergency.Distance = newDistance
	a.emergency_store[req.EmergencyID] = emergency

	w.WriteHeader(http.StatusNoContent)
}

func (a *App) updateEmergencyResponderLocation(w http.ResponseWriter, r *http.Request) {

	var req struct {
		EmergencyID string      `json:"emergencyId"`
		Coordinates Coordinates `json:"coordinates"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	newDistance := DistanceBetween(req.Coordinates, a.emergency_store[req.EmergencyID].VictimCoordinates)

	a.storeLock.Lock()
	defer a.storeLock.Unlock()

	emergency, exists := a.emergency_store[req.EmergencyID]
	if !exists {
		http.Error(w, "emergency not found", http.StatusNotFound)
		return
	}

	emergency.ResponderCoordinates = req.Coordinates
	emergency.Distance = newDistance
	a.emergency_store[req.EmergencyID] = emergency

	log.Println("Distance between responder and victim updated to:", math.Round(newDistance*100)/100, "km")

	w.WriteHeader(http.StatusNoContent)
}

func (a *App) getNearestResponder(emergency Emergency) *Responder {
	a.storeLock.RLock() // Use read lock for concurrent reads
	defer a.storeLock.RUnlock()

	var nearestResponder *Responder

	for _, responder := range a.responder_store {
		distance := DistanceBetween(emergency.VictimCoordinates, responder.Coordinates)
		if distance <= responder.Radius {
			if nearestResponder == nil || distance < DistanceBetween(emergency.VictimCoordinates, nearestResponder.Coordinates) {
				nearestResponder = &responder
			}
		}

	}
	return nearestResponder

}

func (a *App) handleCreateEmergency(w http.ResponseWriter, r *http.Request) {
	var e CreateEmergencyRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&e); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	eID := uuid.New().String()

	emergency := Emergency{
		ID:                eID,
		VictimID:          e.VictimID,
		Description:       e.Description,
		Type:              e.EmergencyType,
		Status:            "Pending",
		VictimCoordinates: e.Location,
		Condition:         e.Condition,
	}

	a.storeLock.Lock()
	a.emergency_store[eID] = emergency
	a.storeLock.Unlock()

	// requestResponder := func() {
	// 	log.Printf("Requesting responder for emergency ID: %s", eID)
	// 	time.Sleep(60 * time.Second)
	// }

	// go requestResponder()

	nearestResponder := a.getNearestResponder(emergency)
	if nearestResponder == nil {
		http.Error(w, "no responder found", http.StatusNotFound)
		return
	}

	// Assign to nearest responder
	a.AssignEmergency(eID, nearestResponder.ID)

	emergency.ResponderID = nearestResponder.ID
	emergency.Distance = DistanceBetween(emergency.VictimCoordinates, nearestResponder.Coordinates)
	emergency.ResponderCoordinates = nearestResponder.Coordinates

	// Update emergency in store with responder info
	a.storeLock.Lock()
	a.emergency_store[eID] = emergency
	a.storeLock.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(emergency)

}

func (a *App) AssignEmergency(emergencyID, responderID string) {
	a.storeLock.Lock()
	defer a.storeLock.Unlock()

	a.assigned_emergencies[responderID] = emergencyID

}

func (a *App) checkAssignedEmergency(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	// Use read lock for better concurrency on frequent reads
	a.storeLock.Lock()
	emergencyID := a.assigned_emergencies[id]
	emergency, emergencyExists := a.emergency_store[emergencyID]
	a.storeLock.Unlock()

	if emergencyID == "" || !emergencyExists {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"emergency": nil})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"emergency": emergency})
}

func (a *App) handleGetEmergency(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	a.storeLock.RLock() // Use read lock
	emergency, exists := a.emergency_store[id]
	a.storeLock.RUnlock()

	if !exists {
		http.Error(w, "emergency not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(emergency)
}

func (a *App) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	// Create user in Firebase Auth
	params := (&auth.UserToCreate{}).
		Email(req.Email).
		Password(req.Password).
		DisplayName(req.Name)

	userRecord, err := a.FirebaseAuth.CreateUser(ctx, params)
	if err != nil {
		http.Error(w, fmt.Sprintf("error creating user in Firebase: %v", err), http.StatusInternalServerError)
		return
	}

	// Build custom claims from user details
	customClaims := map[string]interface{}{
		"dob":                   req.DOB,
		"contact":               req.Contact,
		"address":               req.Address,
		"priorHealthConditions": req.PriorHealthConditions,
		"role":                  "user",
	}

	// Set custom claims
	err = a.FirebaseAuth.SetCustomUserClaims(ctx, userRecord.UID, customClaims)
	if err != nil {
		http.Error(w, fmt.Sprintf("error setting custom claims: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate custom token with custom claims
	token, err := a.FirebaseAuth.CustomTokenWithClaims(ctx, userRecord.UID, customClaims)
	if err != nil {
		http.Error(w, fmt.Sprintf("error creating custom token: %v", err), http.StatusInternalServerError)
		return
	}

	// Create user object for local storage
	user := User{
		ID:                    userRecord.UID,
		Name:                  req.Name,
		Email:                 req.Email,
		Contact:               req.Contact,
		Address:               req.Address,
		DOB:                   req.DOB,
		PriorHealthConditions: req.PriorHealthConditions,
	}

	// Store user in Firestore at users/[uid]
	_, err = a.FirestoreClient.Collection("users").Doc(userRecord.UID).Set(ctx, user)
	if err != nil {
		http.Error(w, fmt.Sprintf("error storing user in Firestore: %v", err), http.StatusInternalServerError)
		return
	}

	// Prepare response
	response := CreateUserResponse{
		User:  user,
		Token: token,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

func (a *App) handleCreateResponder(w http.ResponseWriter, r *http.Request) {
	var req CreateResponderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	// Create responder in Firebase Auth
	params := (&auth.UserToCreate{}).
		Email(req.Email).
		Password(req.Password).
		DisplayName(req.Name)

	userRecord, err := a.FirebaseAuth.CreateUser(ctx, params)
	if err != nil {
		http.Error(w, fmt.Sprintf("error creating responder in Firebase: %v", err), http.StatusInternalServerError)
		return
	}

	// Build custom claims from responder details
	customClaims := map[string]interface{}{
		"name":        req.Name,
		"phone":       req.Phone,
		"type":        req.Type,
		"radius":      req.Radius,
		"coordinates": req.Coordinates,
		"role":        "responder",
		"isResponder": true,
	}

	// Set custom claims
	err = a.FirebaseAuth.SetCustomUserClaims(ctx, userRecord.UID, customClaims)
	if err != nil {
		http.Error(w, fmt.Sprintf("error setting custom claims: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate custom token with custom claims
	token, err := a.FirebaseAuth.CustomTokenWithClaims(ctx, userRecord.UID, customClaims)
	if err != nil {
		http.Error(w, fmt.Sprintf("error creating custom token: %v", err), http.StatusInternalServerError)
		return
	}

	// Create responder object
	responder := Responder{
		ID:          userRecord.UID,
		Name:        req.Name,
		Email:       req.Email,
		Phone:       req.Phone,
		Type:        req.Type,
		Radius:      req.Radius,
		Coordinates: req.Coordinates,
		HelperIndex: 0,
	}

	// Store responder in Firestore at responders/{uid}
	_, err = a.FirestoreClient.Collection("responders").Doc(userRecord.UID).Set(ctx, responder)
	if err != nil {
		http.Error(w, fmt.Sprintf("error storing responder in Firestore: %v", err), http.StatusInternalServerError)
		return
	}

	// Store responder in in-memory map
	a.storeLock.Lock()
	a.responder_store[userRecord.UID] = responder
	a.storeLock.Unlock()

	// Prepare response
	response := CreateResponderResponse{
		Responder: responder,
		Token:     token,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

func (a *App) handleListResponders(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Fetch responders from Firestore
	iter := a.FirestoreClient.Collection("responders").Documents(ctx)
	responders := make([]Responder, 0)

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Printf("Error iterating documents: %v", err)
			http.Error(w, fmt.Sprintf("error fetching responders: %v", err), http.StatusInternalServerError)
			return
		}

		var responder Responder
		if err := doc.DataTo(&responder); err != nil {
			log.Printf("Error converting document to responder: %v", err)
			continue
		}
		responders = append(responders, responder)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(responders)
}

func (a *App) handleGetResponder(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)
	uid := vars["uid"]

	if uid == "" {
		http.Error(w, "uid is required", http.StatusBadRequest)
		return
	}

	// Fetch responder from Firestore
	doc, err := a.FirestoreClient.Collection("responders").Doc(uid).Get(ctx)
	if err != nil {
		http.Error(w, fmt.Sprintf("responder not found: %v", err), http.StatusNotFound)
		return
	}

	var responder Responder
	if err := doc.DataTo(&responder); err != nil {
		http.Error(w, fmt.Sprintf("error converting document: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(responder)
}

func (a *App) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Emergency Response System API"))
}

func (a *App) handleListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Fetch users from Firestore
	iter := a.FirestoreClient.Collection("users").Documents(ctx)
	users := make([]User, 0)

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Printf("Error iterating documents: %v", err)
			http.Error(w, fmt.Sprintf("error fetching users: %v", err), http.StatusInternalServerError)
			return
		}

		var user User
		if err := doc.DataTo(&user); err != nil {
			log.Printf("Error converting document to user: %v", err)
			continue
		}
		users = append(users, user)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func (a *App) handleGetUser(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)
	uid := vars["uid"]

	if uid == "" {
		http.Error(w, "uid is required", http.StatusBadRequest)
		return
	}

	// Fetch user from Firestore
	doc, err := a.FirestoreClient.Collection("users").Doc(uid).Get(ctx)
	if err != nil {
		http.Error(w, fmt.Sprintf("user not found: %v", err), http.StatusNotFound)
		return
	}

	var user User
	if err := doc.DataTo(&user); err != nil {
		http.Error(w, fmt.Sprintf("error converting document: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(user)
}

func main() {
	app := NewApp()

	// Ensure Firestore client is closed on exit
	defer app.FirestoreClient.Close()

	// Configure CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Allow all origins
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	// Wrap router with CORS middleware
	handler := c.Handler(app.Router)

	// Configure HTTP server with optimized settings for high-frequency requests
	server := &http.Server{
		Addr:           ":42069",
		Handler:        handler,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	log.Printf("starting optimized server on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func DistanceBetween(c1, c2 Coordinates) float64 {
	const earthRadius = 6371.0 // Earth's radius in kilometers

	// Convert latitude and longitude from degrees to radians
	lat1 := c1.Latitude * math.Pi / 180
	lat2 := c2.Latitude * math.Pi / 180
	deltaLat := (c2.Latitude - c1.Latitude) * math.Pi / 180
	deltaLon := (c2.Longitude - c1.Longitude) * math.Pi / 180

	// Haversine formula
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}
