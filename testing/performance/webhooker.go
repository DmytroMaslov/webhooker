package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	vegeta "github.com/tsenart/vegeta/lib"
)

func main() {
	err := cleanDB()
	if err != nil {
		log.Fatalf("failed to clean db: %v", err)
	}

	targets := generateNtargets(6000)

	attacker := vegeta.NewAttacker()
	rate := vegeta.Rate{Freq: 100, Per: time.Second}
	duration := 60 * time.Second

	var metrics vegeta.Metrics
	for res := range attacker.Attack(vegeta.NewStaticTargeter(targets...), rate, duration, "Big Bang") {
		metrics.Add(res)
	}
	metrics.Close()
	fmt.Printf("Latencies: \n - 99: %v \n - 95(!): %v \n - 50: %v\n Total: %v\n Max: %v\n Mean: %v\n",
		metrics.Latencies.P99,
		metrics.Latencies.P95,
		metrics.Latencies.P50,
		metrics.Latencies.Total,
		metrics.Latencies.Max,
		metrics.Latencies.Mean)

	fmt.Println(metrics.StatusCodes)
	fmt.Println(metrics.Errors)
	fmt.Println(fmt.Print("--- "))
}

func generateNtargets(n int) []vegeta.Target {
	var targets []vegeta.Target
	for i := 0; i < n; i++ {
		body := []byte(fmt.Sprintf(`{
	"event_id": "%d",
	"order_id": "%d",
	"user_id": "10",
	"order_status": "cool_order_created",
	"created_at": "2019-01-01T00:00:00Z",
	"updated_at":"2019-01-01T00:00:00Z"
}`, i+10, i+10))
		targets = append(targets, vegeta.Target{Method: "POST", URL: "http://localhost:8080/webhooks/payments/orders", Body: body})
	}
	return targets
}

func cleanDB() error {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	user := os.Getenv("PG_USER")
	pass := os.Getenv("PG_PASS")
	//host := os.Getenv("PG_HOST")
	host := "localhost"
	dbName := os.Getenv("PG_DB_NAME")

	connectionStr := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=%s", user, pass, host, dbName, "disable")
	db, err := sql.Open("postgres", connectionStr)
	if err != nil {
		return fmt.Errorf("failed to connect to db: %w", err)
	}

	truncateOrders := `TRUNCATE TABLE orders`
	_, err = db.Exec(truncateOrders)
	if err != nil {
		return fmt.Errorf("failed to truncate orders: %w", err)
	}

	truncateEvents := `TRUNCATE TABLE events`
	_, err = db.Exec(truncateEvents)
	if err != nil {
		return fmt.Errorf("failed to truncate events: %w", err)
	}

	vacuum := `VACUUM FULL`
	_, err = db.Exec(vacuum)
	if err != nil {
		return fmt.Errorf("failed to vacuum: %w", err)
	}
	return nil
}
