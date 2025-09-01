package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"

	_ "github.com/lib/pq"
)

var donaHost = "http://localhost:9000"
var koperasiHost = "http://localhost:8000"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <command> [args]")
		fmt.Println("Commands:")
		fmt.Println("  resetdb - Reset all database tables")
		fmt.Println("  simulate <count> - Simulate allowance transfers")
		os.Exit(1)
	}

	command := os.Args[1]

	db, err := connectDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	switch command {
	case "resetdb":
		resetDB(db)
	case "refilldeposit":
		refillDeposit(db)
	case "simulate":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go run main.go simulate <count>")
			os.Exit(1)
		}
		count, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatal("Invalid count:", err)
		}
		simulate(db, count)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func connectDB() (*sql.DB, error) {
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=substack_pki sslmode=disable"
	return sql.Open("postgres", connStr)
}

func resetDB(db *sql.DB) {
	queries := []string{
		"DROP TABLE IF EXISTS dona_topup CASCADE",
		"DROP TABLE IF EXISTS dona_members CASCADE",
		"DROP TABLE IF EXISTS dona_partners CASCADE",
		"DROP TABLE IF EXISTS koperasi_members CASCADE",
		"CREATE TABLE dona_partners (partner_id VARCHAR(36) PRIMARY KEY, deposit_balance DECIMAL(15,2) NOT NULL, public_key TEXT NOT NULL, private_key TEXT NOT NULL)",
		"CREATE TABLE dona_members (id VARCHAR(36) PRIMARY KEY, phone_number VARCHAR(20) UNIQUE NOT NULL, balance DECIMAL(15,2) NOT NULL DEFAULT 0)",
		"CREATE TABLE dona_topup (id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(), partner_reference_no VARCHAR(100) NOT NULL, customer_number VARCHAR(20) NOT NULL, amount_value DECIMAL(15,2) NOT NULL, amount_currency VARCHAR(3) NOT NULL, partner_id VARCHAR(36) NOT NULL, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)",
		"CREATE TABLE koperasi_members (id VARCHAR(36) PRIMARY KEY, phone_number VARCHAR(20) UNIQUE NOT NULL, grade VARCHAR(10) NOT NULL, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)",
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			log.Printf("Error executing query: %v\nQuery: %s", err, query)
		}
	}

	fmt.Println("Database reset completed")
}

func refillDeposit(db *sql.DB) {
	queries := []string{
		"UPDATE dona_partners set deposit_balance = 1000000",
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			log.Printf("Error executing query: %v\nQuery: %s", err, query)
		}
	}

	fmt.Println("Deposit refills completed")
}

func simulate(db *sql.DB, count int) {
	fmt.Printf("Starting simulation with %d members...\n", count)

	for i := range count {
		// Step 1: Initialize a member
		fmt.Printf("\n[%d] initializing member %d\n", i, i)
		phoneNumber := fmt.Sprintf("62812000%d", rand.Intn(1000))
		memberData := map[string]any{
			"phoneNumber": phoneNumber,
			"balance":     100000,
		}

		jsonData, _ := json.Marshal(memberData)
		memberResp, err := http.Post(donaHost+"/v1.0/simulation/init-member", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Fatal("Failed to initialize member:", err)
		}
		memberResp.Body.Close()

		// Step 3: Simulate allowance request
		fmt.Printf("[%d] simulate allowance request\n", i)

		allowanceReq := map[string]any{
			"phoneNumber": phoneNumber,
		}
		jsonData, _ = json.Marshal(allowanceReq)

		allowanceResp, err := http.Post(koperasiHost+"/allowance/transfer", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Fatal("Failed to transfer allowance:", err)
		}
		defer allowanceResp.Body.Close()

		fmt.Printf("[%d] response status: %s\n", i, allowanceResp.Status)
		if allowanceResp.StatusCode == http.StatusUnauthorized {
			fmt.Printf("[%d] FAILED due to signature\n", i)
		} else if allowanceResp.StatusCode == http.StatusUnprocessableEntity {
			fmt.Printf("[%d] FAILED due to deposit not enought, rerun simulation with refill-deposit first", i)
			return
		}

		// Step 4: Get member detail
		fmt.Printf("[%d] get member detail\n", i)
		detailResp, err := http.Get(koperasiHost + "/member/" + phoneNumber)
		if err != nil {
			log.Fatal("Failed to get member detail:", err)
		}
		defer detailResp.Body.Close()

		fmt.Printf("[%d] response status: %s\n", i, detailResp.Status)

		// Step 5: Print member detail
		body, err := io.ReadAll(detailResp.Body)
		if err != nil {
			log.Fatal("Failed to read response body:", err)
		}
		fmt.Printf("[%d] member detail : %s\n", i, string(body))
	}

	fmt.Println("\nSimulation completed")
}
