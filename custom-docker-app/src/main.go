package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	
	_ "github.com/lib/pq"
)

type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var db *sql.DB

func initDB() {
    connStr := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s sslmode=disable",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASS"),
        os.Getenv("DB_NAME"),
    )

    var err error
    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }

    if err = db.Ping(); err != nil {
        log.Fatal(err)
    }

    fmt.Println("Connected to database")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status":    "ok",
        "container": os.Getenv("HOSTNAME"),
    })
}

func getItemsHandler(w http.ResponseWriter, r *http.Request) {
    rows, err := db.Query("SELECT id, name, description FROM items")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var items []Item
    for rows.Next() {
        var item Item
        err := rows.Scan(&item.ID, &item.Name, &item.Description)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        items = append(items, item)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(items)
}

func getItemHandler(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Path[len("/api/items/"):]

    var item Item
    err := db.QueryRow(
        "SELECT id, name, description FROM items WHERE id = $1", id,
    ).Scan(&item.ID, &item.Name, &item.Description)

    if err == sql.ErrNoRows {
        http.Error(w, "item not found", http.StatusNotFound)
        return
    }
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(item)
}

func createItemHandler(w http.ResponseWriter, r *http.Request) {
    var item Item
    err := json.NewDecoder(r.Body).Decode(&item)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    err = db.QueryRow(
        "INSERT INTO items (name, description) VALUES ($1, $2) RETURNING id",
        item.Name, item.Description,
    ).Scan(&item.ID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(item)
}

func main() {
    initDB()

    http.HandleFunc("/api/health", healthHandler)
    http.HandleFunc("/api/items/", getItemHandler)
    http.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodGet {
            getItemsHandler(w, r)
        } else if r.Method == http.MethodPost {
            createItemHandler(w, r)
        } else {
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        }
    })

    fmt.Println("Server running on port 3000")
    log.Fatal(http.ListenAndServe(":3000", nil))
}