package main

import (
	"database/sql"
	"encoding/json"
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
		succesfulFlowForUser := generateSuccessfulFlow(i)
		targets = append(targets, succesfulFlowForUser...)
	}
	return targets
}

type Event struct {
	EventID     string `json:"event_id"`
	OrderID     string `json:"order_id"`
	UserID      string `json:"user_id"`
	OrderStatus string `json:"order_status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (e Event) Byte() []byte {
	b, err := json.Marshal(e)
	if err != nil {
		log.Fatalf("failed to marshal event: %v", err)
	}
	return b
}

func generateSuccessfulFlow(userID int) []vegeta.Target {
	var successfulFlow []vegeta.Target
	createTime := time.Now()
	// cool_order_created
	successfulFlow = append(successfulFlow,
		vegeta.Target{Method: "POST", URL: "http://localhost:8080/webhooks/payments/orders",
			Body: getEvent(userID, "cool_order_created", createTime, createTime.Add(time.Millisecond*1)).Byte()})
	// sbu_verification_pending
	successfulFlow = append(successfulFlow,
		vegeta.Target{Method: "POST", URL: "http://localhost:8080/webhooks/payments/orders",
			Body: getEvent(userID, "sbu_verification_pending", createTime, createTime.Add(time.Millisecond*2)).Byte()})
	// confirmed_by_mayor
	successfulFlow = append(successfulFlow,
		vegeta.Target{Method: "POST", URL: "http://localhost:8080/webhooks/payments/orders",
			Body: getEvent(userID, "confirmed_by_mayor", createTime, createTime.Add(time.Millisecond*3)).Byte()})
	// chinazes
	successfulFlow = append(successfulFlow,
		vegeta.Target{Method: "POST", URL: "http://localhost:8080/webhooks/payments/orders",
			Body: getEvent(userID, "chinazes", createTime, createTime.Add(time.Millisecond*4)).Byte()})
	return successfulFlow
}

func getEvent(userID int, status string, createTime, updateTime time.Time) Event {
	return Event{
		EventID:     fmt.Sprintf("event_%s_%d", status, userID),
		OrderID:     fmt.Sprintf("order_%d", userID),
		UserID:      fmt.Sprintf("%d", userID),
		OrderStatus: status,
		CreatedAt:   createTime.Format(time.RFC3339),
		UpdatedAt:   updateTime.Format(time.RFC3339),
	}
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
