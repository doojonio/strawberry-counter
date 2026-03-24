package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
)

type StrawberryData struct {
	Buckets             int `json:"buckets"`
	Strawberries        int `json:"strawberries"`
	StrawberriesPerBucket int `json:"strawberriesPerBucket"`
}

type AuthData struct {
	Password string `json:"password"`
}

const (
	dataFile     = "strawberry_data.json"
	authFile     = "auth.json"
	defaultStrawberriesPerBucket = 500
)

func main() {
	initializeFiles()

	http.HandleFunc("/api/strawberry-counter/count", handleGetCount)
	http.HandleFunc("/api/strawberry-counter/count/update", handleUpdateCount)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		http.NotFound(w, r)
	})

	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func initializeFiles() {
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		data := StrawberryData{Buckets: 0, Strawberries: 0, StrawberriesPerBucket: defaultStrawberriesPerBucket}
		saveData(data)
	}

	if _, err := os.Stat(authFile); os.IsNotExist(err) {
		auth := AuthData{Password: "strawberry123"}
		authJSON, _ := json.MarshalIndent(auth, "", "  ")
		ioutil.WriteFile(authFile, authJSON, 0644)
	}
}

func loadData() (StrawberryData, error) {
	var data StrawberryData
	file, err := ioutil.ReadFile(dataFile)
	if err != nil {
		return data, err
	}
	err = json.Unmarshal(file, &data)
	if data.StrawberriesPerBucket == 0 {
		data.StrawberriesPerBucket = defaultStrawberriesPerBucket
	}
	return data, err
}

func saveData(data StrawberryData) error {
	dataJSON, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(dataFile, dataJSON, 0644)
}

func loadAuth() (AuthData, error) {
	var auth AuthData
	file, err := ioutil.ReadFile(authFile)
	if err != nil {
		return auth, err
	}
	err = json.Unmarshal(file, &auth)
	return auth, err
}

func handleGetCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data, err := loadData()
	if err != nil {
		http.Error(w, "Error loading data", http.StatusInternalServerError)
		return
	}

	totalStrawberries := data.Buckets*data.StrawberriesPerBucket + data.Strawberries
	response := map[string]interface{}{
		"buckets":             data.Buckets,
		"strawberries":        data.Strawberries,
		"strawberriesPerBucket": data.StrawberriesPerBucket,
		"totalStrawberries":   totalStrawberries,
	}

	json.NewEncoder(w).Encode(response)
}

func handleUpdateCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Authorization required", http.StatusUnauthorized)
		return
	}

	password := strings.TrimPrefix(authHeader, "Bearer ")
	auth, err := loadAuth()
	if err != nil || auth.Password != password {
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	var request struct {
		Action string `json:"action"`
		Amount int    `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	data, err := loadData()
	if err != nil {
		http.Error(w, "Error loading data", http.StatusInternalServerError)
		return
	}

	switch request.Action {
	case "add_bucket":
		data.Buckets += request.Amount
	case "remove_bucket":
		data.Buckets -= request.Amount
		if data.Buckets < 0 {
			data.Buckets = 0
		}
	case "add_strawberry":
		data.Strawberries += request.Amount
	case "remove_strawberry":
		data.Strawberries -= request.Amount
		if data.Strawberries < 0 {
			data.Strawberries = 0
		}
	case "set_buckets":
		data.Buckets = request.Amount
		if data.Buckets < 0 {
			data.Buckets = 0
		}
	case "set_strawberries":
		data.Strawberries = request.Amount
		if data.Strawberries < 0 {
			data.Strawberries = 0
		}
	default:
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	if err := saveData(data); err != nil {
		http.Error(w, "Error saving data", http.StatusInternalServerError)
		return
	}

	totalStrawberries := data.Buckets*data.StrawberriesPerBucket + data.Strawberries
	response := map[string]interface{}{
		"buckets":             data.Buckets,
		"strawberries":        data.Strawberries,
		"strawberriesPerBucket": data.StrawberriesPerBucket,
		"totalStrawberries":   totalStrawberries,
		"message":             "Count updated successfully",
	}

	json.NewEncoder(w).Encode(response)
}
