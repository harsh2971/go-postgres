package middleware

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"go-postgres/models"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type response struct {
	ID      int64  `json:"id,omitempty"`
	Message string `json:"message"`
}

func CreateConnection() *sql.DB {
	// Load .env file
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// Open database connection
	fmt.Println("POSTGRES_URL =", os.Getenv("POSTGRES_URL"))

	db, err := sql.Open("postgres", os.Getenv("POSTGRES_URL"))
	if err != nil {
		log.Println("Error opening database: ", err)
	}
	// Ping database to check connection
	err = db.Ping()
	if err != nil {
		log.Println("Error pinging database: ", err)
	}
	fmt.Println("Successfully connected to the database")

	// Initialize table if it doesn't exist
	InitTable(db)

	return db
}

// InitTable creates the stocks table if it doesn't exist
func InitTable(db *sql.DB) {
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS stocks (
			stock_id BIGSERIAL PRIMARY KEY,
			stock_name VARCHAR(255) NOT NULL,
			stock_price NUMERIC(10, 2) NOT NULL,
			stock_quantity BIGINT NOT NULL,
			company VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`

	_, err := db.Exec(createTableQuery)
	if err != nil {
		log.Printf("Error creating stocks table: %v", err)
		return
	}

	// Create indexes if they don't exist
	indexQueries := []string{
		"CREATE INDEX IF NOT EXISTS idx_stocks_stock_name ON stocks(stock_name);",
		"CREATE INDEX IF NOT EXISTS idx_stocks_company ON stocks(company);",
	}

	for _, query := range indexQueries {
		_, err := db.Exec(query)
		if err != nil {
			log.Printf("Error creating index: %v", err)
		}
	}

	fmt.Println("Stocks table initialized successfully")
}

func GetStockById(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	paramsID := params["id"]
	// Check if stock ID is provided
	if paramsID == "" {
		http.Error(w, "Stock ID is required", http.StatusBadRequest)
		return
	}
	// Convert stock ID to int64
	ID, err := strconv.ParseInt(paramsID, 10, 64)
	if err != nil {
		http.Error(w, "Invalid stock ID", http.StatusBadRequest)
		return
	}
	// create db connection
	db := CreateConnection()
	defer db.Close()
	// get stock by id
	stock := models.Stock{}

	err = db.QueryRow("SELECT stock_id, stock_name, stock_price, stock_quantity, company, created_at, updated_at FROM stocks WHERE stock_id=$1", ID).Scan(&stock.StockID, &stock.StockName, &stock.StockPrice, &stock.StockQuantity, &stock.Company, &stock.CreatedAt, &stock.UpdatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "Stock not found", http.StatusNotFound)
		return
	}

	//return stock data
	json.NewEncoder(w).Encode(stock)

}

func GetStocks(w http.ResponseWriter, r *http.Request) {

	// create db connection
	db := CreateConnection()
	defer db.Close()

	stocks := []models.Stock{}
	rows, err := db.Query("SELECT stock_id, stock_name, stock_price, stock_quantity, company, created_at, updated_at FROM stocks")
	if rows == nil {
		json.NewEncoder(w).Encode(response{Message: "No stocks found"})
		return
	} else if err != nil {
		json.NewEncoder(w).Encode(response{Message: "Error getting stocks"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		stock := models.Stock{}
		err = rows.Scan(&stock.StockID, &stock.StockName, &stock.StockPrice, &stock.StockQuantity, &stock.Company, &stock.CreatedAt, &stock.UpdatedAt)
		if err != nil {
			json.NewEncoder(w).Encode(response{Message: "Error getting stocks"})
			return
		}
		stocks = append(stocks, stock)
	}
	//return stock data
	json.NewEncoder(w).Encode(stocks)

}

/*
Example:

	{
	    "stock_name": "Apple",
	    "stock_price": 145.67,
	    "stock_quantity": 1000,
	    "company": "Apple Inc."
	}

Fields like "created_at", "updated_at", and "stock_id" are not required or expected in the request body; they are set on the server side.
*/
func CreateStock(w http.ResponseWriter, r *http.Request) {
	// get stock data from request body
	stock := models.Stock{}
	// decode request body into stock
	errDecode := json.NewDecoder(r.Body).Decode(&stock)
	if errDecode != nil {
		fmt.Println("Error decoding request body =", errDecode)
		json.NewEncoder(w).Encode(response{Message: "Error decoding request body"})
		return
	}

	if stock.StockName == "" || stock.StockPrice == 0 || stock.StockQuantity == 0 || stock.Company == "" {
		json.NewEncoder(w).Encode(response{Message: "Stock name, price, quantity and company are required"})
		return
	}

	//create stock
	stock.CreatedAt = time.Now()
	stock.UpdatedAt = time.Now()

	//create db connection
	db := CreateConnection()
	defer db.Close()

	//insert stock into db
	lastInsertId, err := insertStock(db, stock)
	if err != nil {
		fmt.Println("Error creating stock =", err)
		json.NewEncoder(w).Encode(response{Message: "Error creating stock", ID: lastInsertId})
		return
	}

	//return success message
	json.NewEncoder(w).Encode(response{ID: lastInsertId, Message: "Stock created successfully"})
}

func UpdateStock(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	paramsID := params["id"]
	if paramsID == "" {
		http.Error(w, "Stock ID is required", http.StatusBadRequest)
		return
	}
	// convert stock ID to int64
	ID, err := strconv.ParseInt(paramsID, 10, 64)
	if err != nil {
		http.Error(w, "Invalid stock ID", http.StatusBadRequest)
		return
	}

	stock := models.Stock{}
	errDecode := json.NewDecoder(r.Body).Decode(&stock)
	if errDecode != nil {
		fmt.Println("Error decoding request body =", errDecode)
		json.NewEncoder(w).Encode(response{Message: "Error decoding request body"})
		return
	}

	// create db connection
	db := CreateConnection()
	defer db.Close()
	// update stock in db
	rowsAffected, err := updateStockRecord(db, ID, stock)
	if err != nil || rowsAffected == 0 {
		fmt.Println("Error updating stock =", err)
		json.NewEncoder(w).Encode(response{Message: "Error updating stock"})
		return
	}

	// return success message
	json.NewEncoder(w).Encode(response{Message: "Stock updated successfully"})
}

func DeleteStock(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	paramsID := params["id"]
	if paramsID == "" {
		http.Error(w, "Stock ID is required", http.StatusBadRequest)
		return
	}
	// convert stock ID to int64
	ID, err := strconv.ParseInt(paramsID, 10, 64)
	if err != nil {
		http.Error(w, "Invalid stock ID", http.StatusBadRequest)
		return
	}

	// delete stock from db
	db := CreateConnection()
	defer db.Close()
	// delete stock from db
	lastDeletedId, err := deleteStockRecord(db, ID)
	if err != nil {
		fmt.Println("Error deleting stock =", err)
		json.NewEncoder(w).Encode(response{Message: "Error deleting stock", ID: lastDeletedId})
		return
	}

	// return success message
	json.NewEncoder(w).Encode(response{ID: lastDeletedId, Message: "Stock deleted successfully"})
}

func insertStock(db *sql.DB, stock models.Stock) (int64, error) {
	query := "INSERT INTO stocks (stock_name, stock_price, stock_quantity, company, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING stock_id"
	var lastInsertId int64
	err := db.QueryRow(query, stock.StockName, stock.StockPrice, stock.StockQuantity, stock.Company, stock.CreatedAt, stock.UpdatedAt).Scan(&lastInsertId)
	if err != nil {
		return 0, err
	}
	return lastInsertId, nil
}

func updateStockRecord(db *sql.DB, id int64, stock models.Stock) (int64, error) {
	query := "UPDATE stocks SET stock_name=$1, stock_price=$2, stock_quantity=$3, company=$4, updated_at=$5 WHERE stock_id=$6 RETURNING stock_id"

	res, err := db.Exec(query, stock.StockName, stock.StockPrice, stock.StockQuantity, stock.Company, stock.UpdatedAt, id)
	if err != nil {
		return 0, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if rowsAffected == 0 {
		return 0, fmt.Errorf("stock not found")
	}
	return rowsAffected, nil
}

func deleteStockRecord(db *sql.DB, id int64) (int64, error) {
	query := "DELETE FROM stocks WHERE stock_id=$1 RETURNING stock_id"
	var lastDeletedId int64
	err := db.QueryRow(query, id).Scan(&lastDeletedId)
	if err != nil {
		return 0, err
	}
	return lastDeletedId, nil
}
