package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiam/internal/app"
	"aiam/internal/config"
	"aiam/internal/platform/database"
)

func TestSeedDemoAppIsIdempotent(t *testing.T) {
	t.Setenv("AIAM_DEMO_PASSWORD", "demo-test-password")
	application, err := app.New(config.Config{
		DBPath:     filepath.Join(t.TempDir(), "demo.db"),
		SessionTTL: time.Hour,
	})
	if err != nil {
		t.Fatalf("open app: %v", err)
	}
	defer application.Close()

	if err := seedDemoApp(context.Background(), application); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	firstCounts, err := loadDemoCounts(context.Background(), application)
	if err != nil {
		t.Fatalf("first counts: %v", err)
	}
	firstEvents, err := application.Store.Verify(context.Background())
	if err != nil {
		t.Fatalf("first audit verify: %v", err)
	}

	if err := seedDemoApp(context.Background(), application); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	secondCounts, err := loadDemoCounts(context.Background(), application)
	if err != nil {
		t.Fatalf("second counts: %v", err)
	}
	secondEvents, err := application.Store.Verify(context.Background())
	if err != nil {
		t.Fatalf("second audit verify: %v", err)
	}

	if firstCounts != secondCounts {
		t.Fatalf("seed changed counts on rerun: first=%+v second=%+v", firstCounts, secondCounts)
	}
	if firstEvents != secondEvents {
		t.Fatalf("seed appended events on rerun: first=%d second=%d", firstEvents, secondEvents)
	}
	if firstCounts.employees < 5 || firstCounts.devices < 6 || firstCounts.accounts < 8 || firstCounts.payments < 15 || firstCounts.tasks < 10 || firstCounts.notifications < 5 {
		t.Fatalf("demo data is incomplete: %+v", firstCounts)
	}

	var quarterlyAccounts int
	if err := application.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM accounts WHERE billing_cycle = 'quarterly'`).Scan(&quarterlyAccounts); err != nil {
		t.Fatal(err)
	}
	if quarterlyAccounts != 1 {
		t.Fatalf("quarterly accounts = %d, want 1", quarterlyAccounts)
	}

	rows, err := application.DB.QueryContext(context.Background(), `SELECT receipt_ref, service_start, service_end FROM payments WHERE receipt_ref IN ('DEMO-RECEIPT-007', 'DEMO-RECEIPT-016')`)
	if err != nil {
		t.Fatal(err)
	}
	servicePeriods := make(map[string]int)
	for rows.Next() {
		var receiptRef, start, end string
		if err := rows.Scan(&receiptRef, &start, &end); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		startDate, err := time.Parse("2006-01-02", start)
		if err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		endDate, err := time.Parse("2006-01-02", end)
		if err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		servicePeriods[receiptRef] = int(endDate.Sub(startDate).Hours()/24) + 1
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if days := servicePeriods["DEMO-RECEIPT-007"]; days < 365 || days > 366 {
		t.Fatalf("Figma yearly service period = %d days", days)
	}
	if days := servicePeriods["DEMO-RECEIPT-016"]; days < 89 || days > 92 {
		t.Fatalf("Copilot quarterly service period = %d days", days)
	}

	var paidMonths int
	if err := application.DB.QueryRowContext(context.Background(), `SELECT COUNT(DISTINCT substr(paid_on, 1, 7)) FROM payments WHERE status = 'paid'`).Scan(&paidMonths); err != nil {
		t.Fatal(err)
	}
	if paidMonths < 3 {
		t.Fatalf("paid months = %d, want at least 3", paidMonths)
	}
	report, err := application.Catalog.MonthlyReport(context.Background(), demoDate(0)[:7])
	if err != nil {
		t.Fatal(err)
	}
	if report.UnallocatedActualFen <= 0 {
		t.Fatalf("demo report has no unallocated actual cost: %+v", report)
	}
	var notificationTotal, notificationRead int
	if err := application.DB.QueryRowContext(context.Background(), `SELECT COUNT(*), COUNT(read_at) FROM notifications WHERE user_id = (SELECT id FROM users WHERE role = 'admin' ORDER BY created_at LIMIT 1)`).Scan(&notificationTotal, &notificationRead); err != nil {
		t.Fatal(err)
	}
	if notificationTotal < 2 || notificationRead == 0 || notificationRead == notificationTotal {
		t.Fatalf("notification read states are incomplete: total=%d read=%d", notificationTotal, notificationRead)
	}

	dashboard, err := application.Workflow.Dashboard(context.Background())
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if len(dashboard.UpcomingRenewals) == 0 || len(dashboard.IdleAccounts) == 0 || len(dashboard.DuplicateCandidates) == 0 || len(dashboard.OffboardingRisks) == 0 {
		t.Fatalf("demo risk scenarios are incomplete: %+v", dashboard)
	}
}

func TestResetIncompatibleDemoDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.db")
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE accounts (billing_cycle TEXT NOT NULL CHECK (billing_cycle IN ('monthly','yearly')))`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reset, err := resetIncompatibleDemoDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reset {
		t.Fatal("old demo schema was not reset")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old demo database still exists: %v", err)
	}
	backups, err := filepath.Glob(path + ".before-demo-reset-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("backups = %d, want 1", len(backups))
	}
	backupDB, err := database.Open(backups[0])
	if err != nil {
		t.Fatal(err)
	}
	var schema string
	if err := backupDB.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'accounts'`).Scan(&schema); err != nil {
		_ = backupDB.Close()
		t.Fatal(err)
	}
	if err := backupDB.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(schema, "yearly") || strings.Contains(schema, "quarterly") {
		t.Fatalf("backup does not contain the old schema: %s", schema)
	}

	db, err = database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE accounts (billing_cycle TEXT NOT NULL CHECK (billing_cycle IN ('monthly','quarterly','yearly')))`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reset, err = resetIncompatibleDemoDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if reset {
		t.Fatal("compatible demo database was reset")
	}
}

func TestResetDemoDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.db")
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE accounts (billing_cycle TEXT NOT NULL CHECK (billing_cycle IN ('monthly','quarterly','yearly')))`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO accounts(billing_cycle) VALUES ('quarterly')`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reset, err := resetDemoDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reset {
		t.Fatal("existing demo database was not reset")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("demo database still exists after reset: %v", err)
	}
	backups, err := filepath.Glob(path + ".before-demo-reset-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("backups = %d, want 1", len(backups))
	}
	backupDB, err := database.Open(backups[0])
	if err != nil {
		t.Fatal(err)
	}
	var cycle string
	if err := backupDB.QueryRow(`SELECT billing_cycle FROM accounts`).Scan(&cycle); err != nil {
		_ = backupDB.Close()
		t.Fatal(err)
	}
	if err := backupDB.Close(); err != nil {
		t.Fatal(err)
	}
	if cycle != "quarterly" {
		t.Fatalf("backup billing cycle = %q, want quarterly", cycle)
	}

	reset, err = resetDemoDB(filepath.Join(t.TempDir(), "missing.db"))
	if err != nil {
		t.Fatal(err)
	}
	if reset {
		t.Fatal("missing demo database reported a reset")
	}
}
