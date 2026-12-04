package transfer_test

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiam/internal/app"
	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/config"
	"aiam/internal/eventstore"
)

func setupTransferApp(t *testing.T) (*app.App, *auth.Principal) {
	t.Helper()
	application, err := app.New(config.Config{DBPath: filepath.Join(t.TempDir(), "test.db"), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })
	ctx := context.Background()
	if err := application.Auth.BootstrapAdmin(ctx, "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	principal, err := application.Auth.ValidateSession(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	return application, principal
}

func TestCSVImportExportAndJSONBackup(t *testing.T) {
	application, admin := setupTransferApp(t)
	ctx := eventstore.WithIdempotencyKey(context.Background(), "import-batch-1")
	employeeCSV := "employeeNo,fullName,department,position,hireDate,roleTemplateId,notes\nE001,Alice,Engineering,Engineer,2026-01-01,,Imported employee\nE002,Bob,Engineering,Engineer,2026-01-01,,Imported employee\n"
	result, err := application.Transfer.ImportCSV(ctx, admin, "employees", strings.NewReader(employeeCSV))
	if err != nil || result.Imported != 2 || len(result.Errors) != 0 {
		t.Fatalf("employee import: %+v err=%v", result, err)
	}
	if _, err := application.Transfer.ImportCSV(ctx, admin, "employees", strings.NewReader(employeeCSV)); err != nil {
		t.Fatalf("idempotent employee import: %v", err)
	}
	employees, err := application.Catalog.ListEmployees(context.Background())
	if err != nil || len(employees) != 2 {
		t.Fatalf("employees=%d err=%v", len(employees), err)
	}

	deviceCSV := "assetTag,hostname,serialNumber,osName,notes\nLT-001,alice-laptop,SN-001,Linux,Imported device\n"
	if result, err := application.Transfer.ImportCSV(ctx, admin, "devices", strings.NewReader(deviceCSV)); err != nil || result.Imported != 1 {
		t.Fatalf("device import: %+v err=%v", result, err)
	}
	accountCSV := "tool,planName,accountIdentifier,ownerEmployeeId,payerEmployeeId,billingCycle,budgetMonthlyFen,startDate,renewalDate,credentialRef,notes\nChatGPT,Team,team@example.com,,,monthly,12345,2026-01-01,2027-01-01,vault://chatgpg/team,Imported account\n"
	if result, err := application.Transfer.ImportCSV(ctx, admin, "accounts", strings.NewReader(accountCSV)); err != nil || result.Imported != 1 {
		t.Fatalf("account import: %+v err=%v", result, err)
	}
	accounts, err := application.Catalog.ListAccounts(context.Background(), admin, "", "", "")
	if err != nil || len(accounts) != 1 {
		t.Fatalf("accounts=%d err=%v", len(accounts), err)
	}
	paymentCSV := "accountId,amountFen,paidOn,serviceStart,serviceEnd,note,receiptRef\n" + accounts[0].ID + ",10000," + time.Now().Format("2006-01-02") + ",,,\"Imported payment\",receipt-1\n"
	if result, err := application.Transfer.ImportCSV(ctx, admin, "payments", strings.NewReader(paymentCSV)); err != nil || result.Imported != 1 {
		t.Fatalf("payment import: %+v err=%v", result, err)
	}

	_, employeeExport, err := application.Transfer.ExportCSV(context.Background(), "employees")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(employeeExport))).ReadAll()
	if err != nil || len(rows) != 3 || !strings.Contains(strings.Join(rows[1], ","), "Alice") {
		t.Fatalf("unexpected employee export: rows=%d err=%v", len(rows), err)
	}
	_, accountExport, err := application.Transfer.ExportCSV(context.Background(), "accounts")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(accountExport), "credentialRef") || strings.Contains(string(accountExport), "vault://") {
		t.Fatal("account CSV leaked credential reference")
	}

	backup, err := application.Transfer.ExportBackupJSON(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Accounts []catalog.Account `json:"accounts"`
		Audit    []json.RawMessage `json:"audit"`
	}
	if err := json.Unmarshal(backup, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Accounts) != 1 || parsed.Accounts[0].CredentialRef != "" {
		t.Fatalf("backup account credential ref not redacted: %+v", parsed.Accounts)
	}
	if strings.Contains(string(backup), "passwordHash") || strings.Contains(string(backup), "sessionToken") || strings.Contains(string(backup), "csrfToken") {
		t.Fatal("JSON backup contains authentication secrets")
	}
	if _, err := application.Store.Verify(context.Background()); err != nil {
		t.Fatalf("audit verify after import/export: %v", err)
	}
}
