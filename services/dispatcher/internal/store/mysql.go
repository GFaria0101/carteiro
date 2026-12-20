// Package store guarda o estado de entrega e a lista de supressão no MySQL.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/GFaria0101/carteiro/services/dispatcher/internal/dispatch"
)

//go:embed migrations/*.sql
var migrations embed.FS

type MySQL struct {
	db *sql.DB
}

func Open(dsn string) (*MySQL, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("MYSQL_DSN inválido: %w", err)
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	return &MySQL{db: db}, nil
}

func (s *MySQL) Close() error                   { return s.db.Close() }
func (s *MySQL) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// Migrate aplica as migrações embutidas ainda não registradas em schema_migrations. Um lock nomeado
// evita que duas réplicas migrem ao mesmo tempo.
func (s *MySQL) Migrate(ctx context.Context) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	var got int
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK('carteiro_dispatcher_migrate', 60)").Scan(&got); err != nil || got != 1 {
		return fmt.Errorf("lock de migração: %v", err)
	}
	defer conn.ExecContext(context.Background(), "SELECT RELEASE_LOCK('carteiro_dispatcher_migrate')")

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INT NOT NULL PRIMARY KEY, name VARCHAR(255) NOT NULL,
		applied_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3))`); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		name := strings.TrimPrefix(f, "migrations/")
		version, err := strconv.Atoi(strings.SplitN(name, "_", 2)[0])
		if err != nil {
			return fmt.Errorf("migração sem versão: %s", name)
		}
		var exists int
		if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		body, _ := migrations.ReadFile(f)
		// DDL no MySQL não é transacional: cada comando é aplicado e a versão registrada no fim
		for _, stmt := range splitStatements(string(body)) {
			if _, err := conn.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if _, err := conn.ExecContext(ctx, "INSERT INTO schema_migrations (version, name) VALUES (?, ?)", version, name); err != nil {
			return err
		}
	}
	return nil
}

func splitStatements(sqlText string) []string {
	var out []string
	var b strings.Builder
	for _, line := range strings.Split(sqlText, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
		if strings.HasSuffix(strings.TrimSpace(line), ";") {
			if stmt := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(b.String()), ";")); stmt != "" {
				out = append(out, stmt)
			}
			b.Reset()
		}
	}
	if stmt := strings.TrimSpace(b.String()); stmt != "" {
		out = append(out, stmt)
	}
	return out
}

func (s *MySQL) Begin(ctx context.Context, messageID, recipient string) (dispatch.Delivery, error) {
	if _, err := s.db.ExecContext(ctx,
		"INSERT IGNORE INTO delivery (message_id, recipient, status) VALUES (?, ?, ?)",
		messageID, recipient, dispatch.StatusPending); err != nil {
		return dispatch.Delivery{}, err
	}
	d, _, err := s.Find(ctx, messageID)
	return d, err
}

func (s *MySQL) Find(ctx context.Context, messageID string) (dispatch.Delivery, bool, error) {
	var d dispatch.Delivery
	var code sql.NullInt64
	var detail, eventID sql.NullString
	err := s.db.QueryRowContext(ctx,
		"SELECT message_id, recipient, status, attempts, last_code, detail, event_id FROM delivery WHERE message_id = ?",
		messageID).Scan(&d.MessageID, &d.Recipient, &d.Status, &d.Attempts, &code, &detail, &eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return d, false, nil
	}
	if err != nil {
		return d, false, err
	}
	d.LastCode, d.Detail, d.EventID = int(code.Int64), detail.String, eventID.String
	return d, true, nil
}

func (s *MySQL) SuppressionReason(ctx context.Context, address string) (string, bool, error) {
	var reason string
	err := s.db.QueryRowContext(ctx, "SELECT reason FROM suppression WHERE address = ?", address).Scan(&reason)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return reason, err == nil, err
}

func (s *MySQL) RecordAttempt(ctx context.Context, messageID string, attempt, code int, errText string, took time.Duration) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO delivery_attempt (message_id, attempt, smtp_code, error, duration_ms) VALUES (?, ?, ?, ?, ?)",
		messageID, attempt, nullInt(code), nullString(errText), took.Milliseconds())
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE delivery SET attempts = ?, last_code = ? WHERE message_id = ?",
		attempt, nullInt(code), messageID)
	return err
}

func (s *MySQL) Finalize(ctx context.Context, d dispatch.Delivery) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE delivery SET status = ?, attempts = ?, last_code = ?, detail = ?, event_id = ? WHERE message_id = ?",
		d.Status, d.Attempts, nullInt(d.LastCode), nullString(d.Detail), d.EventID, d.MessageID)
	return err
}

func (s *MySQL) Suppress(ctx context.Context, address, reason, messageID string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT IGNORE INTO suppression (address, reason, source_message_id) VALUES (?, ?, ?)",
		address, reason, nullString(messageID))
	return err
}

func nullInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}

func nullString(v string) any {
	if v == "" {
		return nil
	}
	return v
}
