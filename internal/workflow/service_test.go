package workflow_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiam/internal/app"
	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/config"
	"aiam/internal/eventstore"
	"aiam/internal/workflow"
)

func setupWorkflowApp(t *testing.T) (*app.App, *auth.Principal) {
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

func TestDashboardEmptyListsAreNonNil(t *testing.T) {
	application, _ := setupWorkflowApp(t)
	dashboard, err := application.Workflow.Dashboard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.UpcomingRenewals == nil || dashboard.IdleAccounts == nil || dashboard.DuplicateCandidates == nil || dashboard.OffboardingRisks == nil {
		t.Fatalf("dashboard lists must be empty arrays, got %+v", dashboard)
	}
}

func TestListNotificationsEmptyIsNonNil(t *testing.T) {
	application, admin := setupWorkflowApp(t)
	notifications, err := application.Workflow.ListNotifications(context.Background(), admin.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if notifications == nil {
		t.Fatal("notifications must be an empty array")
	}
}

func TestCreateRoleTemplateIdempotentReturnsSameID(t *testing.T) {
	application, admin := setupWorkflowApp(t)
	ctx := eventstore.WithIdempotencyKey(context.Background(), "create-template-idempotent")
	input := workflow.CreateRoleTemplateInput{
		Name:  "Engineer",
		Items: []workflow.RoleTemplateItemInput{{Tool: "ChatGPT", PlanName: "Team", Strategy: "reuse_or_create", TaskTitle: "开通 ChatGPT Team"}},
	}
	first, err := application.Workflow.CreateRoleTemplate(ctx, admin, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := application.Workflow.CreateRoleTemplate(ctx, admin, input)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("idempotent template create returned different ids: %s != %s", first, second)
	}
	templates, err := application.Workflow.ListRoleTemplates(context.Background())
	if err != nil || len(templates) != 1 {
		t.Fatalf("expected one template, got %d err=%v", len(templates), err)
	}
}

func TestOnboardingOffboardingAndRules(t *testing.T) {
	application, admin := setupWorkflowApp(t)
	ctx := context.Background()
	templateID, err := application.Workflow.CreateRoleTemplate(ctx, admin, workflow.CreateRoleTemplateInput{
		Name:  "Engineer",
		Items: []workflow.RoleTemplateItemInput{{Tool: "ChatGPT", PlanName: "Team", Strategy: "reuse_or_create", TaskTitle: "开通 ChatGPT Team"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	employeeA, err := application.Catalog.CreateEmployee(ctx, admin, catalog.CreateEmployeeInput{FullName: "Alice", RoleTemplateID: &templateID})
	if err != nil {
		t.Fatal(err)
	}
	employeeB, err := application.Catalog.CreateEmployee(ctx, admin, catalog.CreateEmployeeInput{FullName: "Bob"})
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Workflow.GenerateOnboarding(ctx, admin, employeeA, nil); err != nil {
		t.Fatal(err)
	}
	onboarding, err := application.Workflow.ListTasks(ctx, admin, employeeA, "onboarding", "")
	if err != nil || len(onboarding) != 1 {
		t.Fatalf("onboarding tasks=%d err=%v", len(onboarding), err)
	}
	if err := application.Workflow.AssignTask(ctx, admin, onboarding[0].ID, workflow.AssignTaskInput{ExpectedVersion: 1, AssigneeUserID: &admin.UserID}); err != nil {
		t.Fatal(err)
	}
	if err := application.Workflow.UpdateTaskStatus(ctx, admin, onboarding[0].ID, workflow.UpdateTaskInput{ExpectedVersion: 2, Status: "completed", CompletionNote: "已开通"}); err != nil {
		t.Fatal(err)
	}

	accountID, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{Tool: "ChatGPT", PlanName: "Team", AccountIdentifier: "team@example.com", BillingCycle: "monthly", BudgetMonthlyFen: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{Tool: "ChatGPT", PlanName: "Team", AccountIdentifier: "team-two@example.com", BillingCycle: "monthly", BudgetMonthlyFen: 1000}); err != nil {
		t.Fatal(err)
	}
	if _, err := application.Catalog.GrantAssignment(ctx, admin, accountID, catalog.GrantAssignmentInput{ExpectedVersion: 1, EmployeeID: employeeA}); err != nil {
		t.Fatal(err)
	}
	if _, err := application.Catalog.GrantAssignment(ctx, admin, accountID, catalog.GrantAssignmentInput{ExpectedVersion: 2, EmployeeID: employeeB}); err != nil {
		t.Fatal(err)
	}
	employee, err := application.Catalog.GetEmployee(ctx, employeeA)
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Catalog.OffboardEmployee(ctx, admin, employeeA, catalog.OffboardEmployeeInput{ExpectedVersion: employee.Version}); err != nil {
		t.Fatal(err)
	}
	if err := application.Workflow.GenerateOffboarding(ctx, admin, employeeA); err != nil {
		t.Fatal(err)
	}
	offboarding, err := application.Workflow.ListTasks(ctx, admin, employeeA, "offboarding", "")
	if err != nil {
		t.Fatal(err)
	}
	var hasRevoke, hasRotate bool
	for _, task := range offboarding {
		if task.TaskType == "revoke_assignment" {
			hasRevoke = true
		}
		if task.TaskType == "rotate_shared_credential" {
			hasRotate = true
		}
	}
	if !hasRevoke || !hasRotate {
		t.Fatalf("offboarding tasks missing required types: %+v", offboarding)
	}

	renewal := time.Now().AddDate(0, 0, 5).Format("2006-01-02")
	account, err := application.Catalog.GetAccountDetail(ctx, admin, accountID)
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Catalog.UpdateAccount(ctx, admin, accountID, catalog.UpdateAccountInput{
		ExpectedVersion: account.Account.Version, Tool: "ChatGPT", PlanName: "Team", AccountIdentifier: "team@example.com", BillingCycle: "monthly", BudgetMonthlyFen: 1000, RenewalDate: &renewal,
	}); err != nil {
		t.Fatal(err)
	}
	if err := application.Workflow.RunRules(ctx); err != nil {
		t.Fatal(err)
	}
	notifications, err := application.Workflow.ListNotifications(ctx, admin.UserID)
	if err != nil {
		t.Fatal(err)
	}
	var hasRenewal, hasIdle, hasDuplicate, hasOffboarding bool
	for _, notification := range notifications {
		if notification.Type == "renewal_due" {
			hasRenewal = true
		}
		if notification.Type != "account_flag" {
			continue
		}
		for _, internalKey := range []string{"idle:", "duplicate:", "offboarding_risk:"} {
			if strings.Contains(notification.Body, internalKey) {
				t.Fatalf("notification body exposes internal key %q: %s", internalKey, notification.Body)
			}
		}
		switch {
		case strings.Contains(notification.Body, "暂无使用人"):
			hasIdle = true
		case strings.Contains(notification.Body, "重复购买候选"):
			hasDuplicate = true
		case strings.Contains(notification.Body, "离职后仍关联"):
			hasOffboarding = true
		}
	}
	if !hasRenewal {
		t.Fatal("expected renewal notification")
	}
	if !hasIdle || !hasDuplicate || !hasOffboarding {
		t.Fatalf("account flag notifications are incomplete: idle=%v duplicate=%v offboarding=%v", hasIdle, hasDuplicate, hasOffboarding)
	}
	dashboard, err := application.Workflow.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(dashboard.UpcomingRenewals) == 0 || len(dashboard.IdleAccounts) == 0 || len(dashboard.OffboardingRisks) == 0 {
		t.Fatalf("dashboard missing risk data: %+v", dashboard)
	}
	if err := application.Store.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	rebuiltTasks, err := application.Workflow.ListTasks(ctx, admin, employeeA, "offboarding", "")
	if err != nil || len(rebuiltTasks) != len(offboarding) {
		t.Fatalf("rebuilt tasks=%d want=%d err=%v", len(rebuiltTasks), len(offboarding), err)
	}
}
