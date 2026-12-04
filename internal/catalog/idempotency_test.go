package catalog_test

import (
	"context"
	"testing"

	"aiam/internal/catalog"
	"aiam/internal/eventstore"
)

func TestCreateEmployeeIdempotentReturnsSameID(t *testing.T) {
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
	commandCtx := eventstore.WithIdempotencyKey(ctx, "create-employee-idempotent")
	input := catalog.CreateEmployeeInput{FullName: "Alice", Department: "Engineering"}
	first, err := application.Catalog.CreateEmployee(commandCtx, admin, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := application.Catalog.CreateEmployee(commandCtx, admin, input)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("idempotent create returned different ids: %s != %s", first, second)
	}
	employees, err := application.Catalog.ListEmployees(ctx)
	if err != nil || len(employees) != 1 {
		t.Fatalf("expected one employee, got %d err=%v", len(employees), err)
	}
}
