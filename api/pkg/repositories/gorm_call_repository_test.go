package repositories

import (
	"context"
	"strings"
	"testing"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type callTestLogger struct{}

func (logger *callTestLogger) Error(error)                                 {}
func (logger *callTestLogger) WithService(string) telemetry.Logger         { return logger }
func (logger *callTestLogger) WithString(string, string) telemetry.Logger  { return logger }
func (logger *callTestLogger) WithSpan(trace.SpanContext) telemetry.Logger { return logger }
func (logger *callTestLogger) Trace(string)                                {}
func (logger *callTestLogger) Info(string)                                 {}
func (logger *callTestLogger) Warn(error)                                  {}
func (logger *callTestLogger) Debug(string)                                {}
func (logger *callTestLogger) Fatal(error)                                 {}
func (logger *callTestLogger) Printf(string, ...interface{})               {}

func newCallTestDB(t *testing.T, pool gorm.ConnPool) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(
		postgres.New(postgres.Config{Conn: pool, WithoutReturning: true}),
		&gorm.Config{DisableAutomaticPing: true},
	)
	if err != nil {
		t.Fatalf("cannot open test db: %v", err)
	}
	return db
}

func TestCallStoreSetsTimestamps(t *testing.T) {
	pool := &messageThreadTestConnPool{}
	logger := &callTestLogger{}
	repository := NewGormCallRepository(logger, telemetry.NewOtelLogger("test", logger), newCallTestDB(t, pool))

	call := &entities.Call{
		ID:      uuid.New(),
		UserID:  "test-user",
		Owner:   "+15550001",
		Contact: "+15550002",
		Status:  entities.CallStatusQueued,
	}

	err := repository.Store(context.Background(), call)
	assert.NoError(t, err)
	assert.False(t, call.CreatedAt.IsZero(), "CreatedAt must be set on store")
	assert.Equal(t, call.CreatedAt, call.UpdatedAt)

	assert.NotEmpty(t, pool.statements)
	stmt := pool.statements[len(pool.statements)-1]
	assert.Contains(t, stmt.query, `INSERT INTO "calls"`)
}

func TestCallUpdateStatusUsesTransaction(t *testing.T) {
	pool := &messageThreadTestConnPool{}
	logger := &callTestLogger{}
	repository := NewGormCallRepository(logger, telemetry.NewOtelLogger("test", logger), newCallTestDB(t, pool))

	callID := uuid.New()
	_, err := repository.UpdateStatus(context.Background(), "test-user", callID.String(), entities.CallStatusDialing, nil)
	assert.Error(t, err, "fake pool cannot serve queries so the transactional load fails cleanly")
	assert.Contains(t, err.Error(), "cannot load", "error should mention the failed load inside the transaction")
	assert.NotEmpty(t, pool.statements)
	hasRowLock := false
	for _, statement := range pool.statements {
		if strings.Contains(statement.query, "FOR UPDATE") {
			hasRowLock = true
			break
		}
	}
	assert.True(t, hasRowLock, "status updates must lock the call row")
}
