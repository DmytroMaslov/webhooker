package services

import (
	"context"
	"fmt"
	"testing"
	"time"
	"webhooker/config"
	"webhooker/internal/queue/inmemory"
	"webhooker/internal/schedule/delay"
	"webhooker/internal/services/models"
	"webhooker/internal/storage/posgres"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// go test -bench=BenchmarkSaveEvent -benchmem -memprofile memprofile.out -cpuprofile profile.out
// go tool pprof profile.out

// go test -bench=BenchmarkSaveEventInTX$ ./internal/services -benchmem -memprofile memprofile.prof -cpuprofile profile.prof
// go test -bench=BenchmarkSaveEventInTX$ ./internal/services -benchmem -memprofile ./tmp_test/memprofile_nopool.prof -cpuprofile ./tmp_test/profile_nopool.prof
func BenchmarkSaveEventInTX(b *testing.B) {
	creds := &config.PgConf{
		User:     "test",
		Password: "test",
		Host:     "localhost",
		DbName:   "stream_data",
	}

	dbClient, err := posgres.NewPgClient(creds)
	if err != nil {
		b.Fatal("failed to create db client %w", err)
	}

	truncateOrders := `TRUNCATE TABLE orders`
	_, err = dbClient.Client.Exec(truncateOrders)
	require.NoError(b, err)

	truncateEvents := `TRUNCATE TABLE events`
	_, err = dbClient.Client.Exec(truncateEvents)
	require.NoError(b, err)

	storageRegistry := posgres.NewStorageRegistry(dbClient.Client, nil)

	broker := inmemory.NewBroker()

	delay := delay.NewDelay()

	ws := NewWebhookService(broker, delay, storageRegistry)

	for i := 0; i < b.N; i++ {
		event := &models.Event{
			EventID:     fmt.Sprint(i),
			OrderID:     fmt.Sprint(i),
			OrderStatus: "cool_order_created",
			UserID:      "10",
			CreateAt:    time.Time{},
			UpdateAt:    time.Time{},
		}
		err := ws.SaveEvent(context.TODO(), event)
		assert.NoError(b, err)
	}
}

func BenchmarkSaveEventInTXwithMocks(b *testing.B) {
	db, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	eventColumn := []string{"EventID", "OrderID", "UserId", "OrderStatus", "IsFinal", "CreateAt", "UpdateAt"}
	ordersColumn := []string{"OrderID", "UserId", "OrderStatus", "IsFinal", "CreateAt", "UpdateAt"}

	storageRegistry := posgres.NewStorageRegistry(db, nil)

	broker := inmemory.NewBroker()

	delay := delay.NewDelay()

	ws := NewWebhookService(broker, delay, storageRegistry)

	for i := 0; i < b.N; i++ {

		event := &models.Event{
			EventID:     fmt.Sprint(i),
			OrderID:     fmt.Sprint(i),
			OrderStatus: "cool_order_created",
			UserID:      "10",
			CreateAt:    time.Time{},
			UpdateAt:    time.Time{},
		}
		mock.ExpectQuery(`SELECT OrderID, UserId, OrderStatus, IsFinal, CreateAt, UpdateAt FROM Orders WHERE OrderID = \$1`).WithArgs(event.OrderID).WillReturnRows(sqlmock.NewRows(ordersColumn))
		mock.ExpectQuery(fmt.Sprintf(`SELECT EventID, OrderID, UserID, OrderStatus, IsFinal, CreateAt, UpdateAt FROM Events WHERE OrderID = '%s'`, event.OrderID)).WillReturnRows(sqlmock.NewRows(eventColumn))
		mock.ExpectBegin()
		mock.ExpectExec(`INSERT INTO Events\(EventID, OrderID, UserID, OrderStatus, IsFinal, CreateAt, UpdateAt\) VALUES\(\$1, \$2, \$3, \$4, \$5, \$6, \$7\)`).WithArgs(event.EventID, event.OrderID, event.UserID, event.OrderStatus, event.IsFinal, event.CreateAt, event.UpdateAt).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(`INSERT INTO Orders \(OrderID, UserId, OrderStatus, IsFinal, CreateAt, UpdateAt\) VALUES \( \$1, \$2, \$3, \$4, \$5, \$6\)`).WithArgs(event.OrderID, event.UserID, event.OrderStatus, event.IsFinal, event.CreateAt, event.UpdateAt).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := ws.SaveEvent(context.TODO(), event)
		assert.NoError(b, err)
	}
}

func Test_SaveEventInTXwithMocks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	eventColumn := []string{"EventID", "OrderID", "UserId", "OrderStatus", "IsFinal", "CreateAt", "UpdateAt"}
	ordersColumn := []string{"OrderID", "UserId", "OrderStatus", "IsFinal", "CreateAt", "UpdateAt"}

	storageRegistry := posgres.NewStorageRegistry(db, nil)

	broker := inmemory.NewBroker()

	delay := delay.NewDelay()

	ws := NewWebhookService(broker, delay, storageRegistry)

	event := &models.Event{
		EventID:     fmt.Sprint(0),
		OrderID:     fmt.Sprint(0),
		OrderStatus: "cool_order_created",
		UserID:      "10",
		CreateAt:    time.Time{},
		UpdateAt:    time.Time{},
	}
	mock.ExpectQuery(`SELECT OrderID, UserId, OrderStatus, IsFinal, CreateAt, UpdateAt FROM Orders WHERE OrderID = \$1`).WithArgs(event.OrderID).WillReturnRows(sqlmock.NewRows(ordersColumn))
	mock.ExpectQuery(fmt.Sprintf(`SELECT EventID, OrderID, UserID, OrderStatus, IsFinal, CreateAt, UpdateAt FROM Events WHERE OrderID = '%s'`, event.OrderID)).WillReturnRows(sqlmock.NewRows(eventColumn))
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO Events\(EventID, OrderID, UserID, OrderStatus, IsFinal, CreateAt, UpdateAt\) VALUES\(\$1, \$2, \$3, \$4, \$5, \$6, \$7\)`).WithArgs(event.EventID, event.OrderID, event.UserID, event.OrderStatus, event.IsFinal, event.CreateAt, event.UpdateAt).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO Orders \(OrderID, UserId, OrderStatus, IsFinal, CreateAt, UpdateAt\) VALUES \( \$1, \$2, \$3, \$4, \$5, \$6\)`).WithArgs(event.OrderID, event.UserID, event.OrderStatus, event.IsFinal, event.CreateAt, event.UpdateAt).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = ws.SaveEvent(context.TODO(), event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
