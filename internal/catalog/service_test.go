package catalog_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"aiam/internal/app"
	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/config"
)

func setupCatalogApp(t *testing.T) *app.App {
	t.Helper()
	application, err := app.New(config.Config{DBPath: filepath.Join(t.TempDir(), "test.db"), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })
	if err := application.Auth.BootstrapAdmin(context.Background(), "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	login, err := application.Auth.Authenticate(context.Background(), "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Auth.ValidateSession(context.Background(), login.SessionToken); err != nil {
		t.Fatal(err)
	}
	return application
}

func TestAccountBillingCycles(t *testing.T) {
	application := setupCatalogApp(t)
	ctx := context.Background()
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := application.Auth.ValidateSession(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	for _, cycle := range []string{"monthly", "quarterly", "yearly"} {
		accountID, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{
			Tool:              "ChatGPT",
			PlanName:          "Team",
			AccountIdentifier: cycle + "@example.com",
			BillingCycle:      cycle,
		})
		if err != nil {
			t.Fatalf("create %s account: %v", cycle, err)
		}
		detail, err := application.Catalog.GetAccountDetail(ctx, admin, accountID)
		if err != nil {
			t.Fatalf("get %s account: %v", cycle, err)
		}
		if detail.Account.BillingCycle != cycle {
			t.Fatalf("billing cycle = %q, want %q", detail.Account.BillingCycle, cycle)
		}
	}
	if _, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{
		Tool:              "ChatGPT",
		AccountIdentifier: "weekly@example.com",
		BillingCycle:      "weekly",
	}); !errors.Is(err, catalog.ErrValidation) {
		t.Fatalf("invalid billing cycle error = %v, want ErrValidation", err)
	}
}

func TestAccountDetailEmptyListsAreNonNil(t *testing.T) {
	application := setupCatalogApp(t)
	ctx := context.Background()
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := application.Auth.ValidateSession(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{Tool: "ChatGPT", PlanName: "Team", AccountIdentifier: "team@example.com", BillingCycle: "monthly"})
	if err != nil {
		t.Fatal(err)
	}
	detail, err := application.Catalog.GetAccountDetail(ctx, admin, accountID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Assignments == nil || detail.DeviceLogins == nil || detail.Payments == nil {
		t.Fatalf("account detail lists must be empty arrays, got %+v", detail)
	}
}

func TestAccountAssignmentsPaymentsAndEmployeeVisibility(t *testing.T) {
	application := setupCatalogApp(t)
	ctx := context.Background()
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := application.Auth.ValidateSession(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	employeeA, err := application.Catalog.CreateEmployee(ctx, admin, catalog.CreateEmployeeInput{FullName: "Alice", Department: "Engineering", Position: "Engineer"})
	if err != nil {
		t.Fatal(err)
	}
	employeeB, err := application.Catalog.CreateEmployee(ctx, admin, catalog.CreateEmployeeInput{FullName: "Bob", Department: "Engineering", Position: "Engineer"})
	if err != nil {
		t.Fatal(err)
	}
	deviceID, err := application.Catalog.CreateDevice(ctx, admin, catalog.CreateDeviceInput{AssetTag: "LT-001", Hostname: "alice-laptop", OSName: "Linux"})
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{Tool: "ChatGPT", PlanName: "Team", AccountIdentifier: "team@example.com", BillingCycle: "monthly", BudgetMonthlyFen: 3000, CredentialRef: "vault://chatgpt/team"})
	if err != nil {
		t.Fatal(err)
	}
	assignmentA, err := application.Catalog.GrantAssignment(ctx, admin, accountID, catalog.GrantAssignmentInput{ExpectedVersion: 1, EmployeeID: employeeA})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Catalog.GrantAssignment(ctx, admin, accountID, catalog.GrantAssignmentInput{ExpectedVersion: 2, EmployeeID: employeeB}); err != nil {
		t.Fatal(err)
	}
	if _, err := application.Catalog.RecordDeviceLogin(ctx, admin, accountID, catalog.RecordDeviceLoginInput{ExpectedVersion: 3, DeviceID: deviceID, EmployeeID: employeeA}); err != nil {
		t.Fatal(err)
	}
	paidOn := time.Now().Format("2006-01-02")
	paymentID, err := application.Catalog.RecordPayment(ctx, admin, catalog.RecordPaymentInput{AccountID: accountID, AmountFen: 10000, PaidOn: paidOn})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := application.Catalog.ListPayments(ctx, time.Now().Format("2006-01"))
	if err != nil || len(payment) != 1 {
		t.Fatalf("payments=%d err=%v", len(payment), err)
	}
	if len(payment[0].Allocations) != 2 || payment[0].Allocations[0].AmountFen+payment[0].Allocations[1].AmountFen != 10000 {
		t.Fatalf("unexpected allocations: %+v", payment[0].Allocations)
	}
	if payment[0].ID != paymentID {
		t.Fatal("payment id mismatch")
	}
	detail, err := application.Catalog.GetAccountDetail(ctx, admin, accountID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Assignments) != 2 || len(detail.DeviceLogins) != 1 || len(detail.Payments) != 1 {
		t.Fatalf("unexpected detail: %+v", detail)
	}

	employeeUserID, err := application.Auth.CreateUser(ctx, admin, auth.CreateUserInput{Username: "alice", DisplayName: "Alice", Password: "alice-password-123", Role: auth.RoleEmployee, EmployeeID: &employeeA})
	if err != nil {
		t.Fatal(err)
	}
	employeeLogin, err := application.Auth.Authenticate(ctx, "alice", "alice-password-123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	employee, err := application.Auth.ValidateSession(ctx, employeeLogin.SessionToken)
	if err != nil || employee.UserID != employeeUserID {
		t.Fatalf("employee session: %+v err=%v", employee, err)
	}
	employeeAccounts, err := application.Catalog.ListAccounts(ctx, employee, "", "", "")
	if err != nil || len(employeeAccounts) != 1 {
		t.Fatalf("employee accounts=%d err=%v", len(employeeAccounts), err)
	}
	if employeeAccounts[0].BudgetMonthlyFen != 0 || employeeAccounts[0].CredentialRef != "" || employeeAccounts[0].AccountIdentifier == "team@example.com" {
		t.Fatalf("employee account leaked sensitive fields: %+v", employeeAccounts[0])
	}
	employeeDetail, err := application.Catalog.GetAccountDetail(ctx, employee, accountID)
	if err != nil {
		t.Fatal(err)
	}
	if employeeDetail.CoUserCount != 2 || len(employeeDetail.Payments) != 0 || len(employeeDetail.Assignments) != 0 {
		t.Fatalf("unexpected employee detail: %+v", employeeDetail)
	}
	if len(employeeDetail.DeviceLogins) != 1 {
		t.Fatalf("expected own device login, got %d", len(employeeDetail.DeviceLogins))
	}

	report, err := application.Catalog.MonthlyReport(ctx, time.Now().Format("2006-01"))
	if err != nil {
		t.Fatal(err)
	}
	if report.TotalBudgetFen != 3000 || report.TotalActualFen != 10000 || report.UnallocatedActualFen != 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if err := application.Store.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	rebuilt, err := application.Catalog.GetAccountDetail(ctx, admin, accountID)
	if err != nil || len(rebuilt.Payments) != 1 || len(rebuilt.Assignments) != 2 {
		t.Fatalf("rebuild detail: %+v err=%v", rebuilt, err)
	}
	if assignmentA == "" {
		t.Fatal("assignment id empty")
	}
}
