package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/GFaria0101/carteiro/services/dispatcher/internal/dispatch"
)

func TestSplitStatementsIgnoresComments(t *testing.T) {
	got := splitStatements("-- comentário\nCREATE TABLE a (x INT);\n\nCREATE TABLE b (\n  y INT\n);\n")
	if len(got) != 2 || got[0] != "CREATE TABLE a (x INT)" {
		t.Fatalf("%q", got)
	}
}

// Integração com MySQL real: roda quando MYSQL_TEST_DSN está definido (CI e make test-dispatcher).
func TestMySQLStore(t *testing.T) {
	dsn := os.Getenv("MYSQL_TEST_DSN")
	if dsn == "" {
		t.Skip("MYSQL_TEST_DSN não definido")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migração não é idempotente: %v", err)
	}

	id := uuid.NewString()
	d, err := s.Begin(ctx, id, "ana@exemplo.test")
	if err != nil || d.Status != dispatch.StatusPending {
		t.Fatalf("begin: %+v %v", d, err)
	}
	again, _ := s.Begin(ctx, id, "ana@exemplo.test")
	if again.Status != dispatch.StatusPending {
		t.Fatalf("segundo begin mudou o estado: %+v", again)
	}
	if err := s.RecordAttempt(ctx, id, 1, 451, "tente mais tarde", 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	d.Status, d.Attempts, d.LastCode, d.EventID, d.Detail = dispatch.StatusSent, 2, 250, uuid.NewString(), "ok"
	if err := s.Finalize(ctx, d); err != nil {
		t.Fatal(err)
	}
	found, ok, err := s.Find(ctx, id)
	if err != nil || !ok || found.Status != dispatch.StatusSent || found.EventID != d.EventID || found.Attempts != 2 {
		t.Fatalf("find: %+v %v %v", found, ok, err)
	}

	addr := uuid.NewString() + "@exemplo.test"
	if _, suppressed, _ := s.SuppressionReason(ctx, addr); suppressed {
		t.Fatal("endereço novo já suprimido")
	}
	if err := s.Suppress(ctx, addr, "hard-bounce-dsn", id); err != nil {
		t.Fatal(err)
	}
	if err := s.Suppress(ctx, addr, "outro", ""); err != nil {
		t.Fatalf("supressão repetida deveria ser ignorada: %v", err)
	}
	if reason, suppressed, _ := s.SuppressionReason(ctx, addr); !suppressed || reason != "hard-bounce-dsn" {
		t.Fatalf("reason=%q suppressed=%v", reason, suppressed)
	}
}
