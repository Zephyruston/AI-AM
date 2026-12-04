package catalog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"aiam/internal/auth"
	"aiam/internal/eventstore"
)

func validateAccountInput(input CreateAccountInput) (*string, *string, error) {
	if strings.TrimSpace(input.Tool) == "" || strings.TrimSpace(input.AccountIdentifier) == "" {
		return nil, nil, fmt.Errorf("%w: tool and account identifier are required", ErrValidation)
	}
	if input.BillingCycle != "monthly" && input.BillingCycle != "quarterly" && input.BillingCycle != "yearly" {
		return nil, nil, fmt.Errorf("%w: billing cycle must be monthly, quarterly or yearly", ErrValidation)
	}
	if input.BudgetMonthlyFen < 0 {
		return nil, nil, fmt.Errorf("%w: budget cannot be negative", ErrValidation)
	}
	startDate, err := optionalDate(input.StartDate)
	if err != nil {
		return nil, nil, err
	}
	renewalDate, err := optionalDate(input.RenewalDate)
	if err != nil {
		return nil, nil, err
	}
	return startDate, renewalDate, nil
}

func (s *Service) ensureAccountEmployees(ctx context.Context, ownerID, payerID *string) error {
	for _, employeeID := range []*string{ownerID, payerID} {
		if employeeID != nil {
			if err := s.ensureEmployee(ctx, *employeeID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) CreateAccount(ctx context.Context, principal *auth.Principal, input CreateAccountInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	startDate, renewalDate, err := validateAccountInput(input)
	if err != nil {
		return "", err
	}
	if err := s.ensureAccountEmployees(ctx, input.OwnerEmployeeID, input.PayerEmployeeID); err != nil {
		return "", err
	}
	accountID := eventstore.NewID(ctx, "account")
	payload := accountCreatedPayload{
		AccountID: accountID, Tool: strings.TrimSpace(input.Tool), PlanName: strings.TrimSpace(input.PlanName), AccountIdentifier: strings.TrimSpace(input.AccountIdentifier),
		OwnerEmployeeID: input.OwnerEmployeeID, PayerEmployeeID: input.PayerEmployeeID, BillingCycle: input.BillingCycle, BudgetMonthlyFen: input.BudgetMonthlyFen,
		StartDate: startDate, RenewalDate: renewalDate, CredentialRef: strings.TrimSpace(input.CredentialRef), Notes: input.Notes,
	}
	if err := s.append(ctx, principal, "account", accountID, "AccountCreated", 0, payload); err != nil {
		return "", err
	}
	return accountID, nil
}

func (s *Service) UpdateAccount(ctx context.Context, principal *auth.Principal, accountID string, input UpdateAccountInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != account.Version {
		return fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	createInput := CreateAccountInput{Tool: input.Tool, PlanName: input.PlanName, AccountIdentifier: input.AccountIdentifier, OwnerEmployeeID: input.OwnerEmployeeID, PayerEmployeeID: input.PayerEmployeeID, BillingCycle: input.BillingCycle, BudgetMonthlyFen: input.BudgetMonthlyFen, StartDate: input.StartDate, RenewalDate: input.RenewalDate, CredentialRef: input.CredentialRef, Notes: input.Notes}
	startDate, renewalDate, err := validateAccountInput(createInput)
	if err != nil {
		return err
	}
	if err := s.ensureAccountEmployees(ctx, input.OwnerEmployeeID, input.PayerEmployeeID); err != nil {
		return err
	}
	payload := accountUpdatedPayload{
		AccountID: accountID, Tool: strings.TrimSpace(input.Tool), PlanName: strings.TrimSpace(input.PlanName), AccountIdentifier: strings.TrimSpace(input.AccountIdentifier),
		OwnerEmployeeID: input.OwnerEmployeeID, PayerEmployeeID: input.PayerEmployeeID, BillingCycle: input.BillingCycle, BudgetMonthlyFen: input.BudgetMonthlyFen,
		StartDate: startDate, RenewalDate: renewalDate, CredentialRef: strings.TrimSpace(input.CredentialRef), Notes: input.Notes,
	}
	return s.append(ctx, principal, "account", accountID, "AccountUpdated", account.Version, payload)
}

func (s *Service) ArchiveAccount(ctx context.Context, principal *auth.Principal, accountID string, input ArchiveAccountInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != account.Version {
		return fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	return s.append(ctx, principal, "account", accountID, "AccountArchived", account.Version, accountArchivedPayload{AccountID: accountID, ArchivedAt: time.Now().UTC()})
}

func (s *Service) GrantAssignment(ctx context.Context, principal *auth.Principal, accountID string, input GrantAssignmentInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return "", err
	}
	if input.ExpectedVersion != account.Version {
		return "", fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	if account.Status != "active" {
		return "", fmt.Errorf("%w: account is archived", ErrValidation)
	}
	if err := s.ensureEmployee(ctx, input.EmployeeID); err != nil {
		return "", err
	}
	validFrom, err := normalizeDate(input.ValidFrom)
	if err != nil {
		return "", err
	}
	assignmentID := eventstore.NewID(ctx, "assignment:"+accountID+":"+input.EmployeeID)
	payload := assignmentGrantedPayload{AssignmentID: assignmentID, AccountID: accountID, EmployeeID: input.EmployeeID, ValidFrom: validFrom, Note: input.Note}
	if err := s.append(ctx, principal, "account", accountID, "AssignmentGranted", account.Version, payload); err != nil {
		return "", err
	}
	return assignmentID, nil
}

func (s *Service) RevokeAssignment(ctx context.Context, principal *auth.Principal, accountID, assignmentID string, input RevokeAssignmentInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != account.Version {
		return fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	var active int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE id = ? AND account_id = ? AND valid_to IS NULL`, assignmentID, accountID).Scan(&active); err != nil {
		return err
	}
	if active == 0 {
		return fmt.Errorf("%w: active assignment not found", ErrNotFound)
	}
	revokedAt, err := normalizeDate(input.RevokedAt)
	if err != nil {
		return err
	}
	return s.append(ctx, principal, "account", accountID, "AssignmentRevoked", account.Version, assignmentRevokedPayload{AssignmentID: assignmentID, AccountID: accountID, RevokedAt: revokedAt})
}

func (s *Service) RecordDeviceLogin(ctx context.Context, principal *auth.Principal, accountID string, input RecordDeviceLoginInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return "", err
	}
	if input.ExpectedVersion != account.Version {
		return "", fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	if err := s.ensureDevice(ctx, input.DeviceID); err != nil {
		return "", err
	}
	if err := s.ensureEmployee(ctx, input.EmployeeID); err != nil {
		return "", err
	}
	loggedInAt, err := normalizeDate(input.LoggedInAt)
	if err != nil {
		return "", err
	}
	loginID := eventstore.NewID(ctx, "login:"+accountID+":"+input.DeviceID+":"+input.EmployeeID)
	payload := deviceLoginRecordedPayload{LoginID: loginID, AccountID: accountID, DeviceID: input.DeviceID, EmployeeID: input.EmployeeID, LoggedInAt: loggedInAt, Note: input.Note}
	if err := s.append(ctx, principal, "account", accountID, "DeviceLoginRecorded", account.Version, payload); err != nil {
		return "", err
	}
	return loginID, nil
}

func (s *Service) CloseDeviceLogin(ctx context.Context, principal *auth.Principal, accountID, loginID string, input CloseDeviceLoginInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != account.Version {
		return fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	var active int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_device_logins WHERE id = ? AND account_id = ? AND logged_out_at IS NULL`, loginID, accountID).Scan(&active); err != nil {
		return err
	}
	if active == 0 {
		return fmt.Errorf("%w: active device login not found", ErrNotFound)
	}
	loggedOutAt, err := normalizeDate(input.LoggedOutAt)
	if err != nil {
		return err
	}
	return s.append(ctx, principal, "account", accountID, "DeviceLoginClosed", account.Version, deviceLoginClosedPayload{LoginID: loginID, AccountID: accountID, LoggedOutAt: loggedOutAt})
}

func (s *Service) ConfirmUsage(ctx context.Context, principal *auth.Principal, accountID string, input ConfirmUsageInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != account.Version {
		return fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	return s.append(ctx, principal, "account", accountID, "UsageConfirmed", account.Version, usageConfirmedPayload{AccountID: accountID, ConfirmedAt: time.Now().UTC()})
}

func (s *Service) DismissDuplicate(ctx context.Context, principal *auth.Principal, accountID string, input DismissDuplicateInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != account.Version {
		return fmt.Errorf("%w: account version conflict", eventstore.ErrVersionConflict)
	}
	return s.append(ctx, principal, "account", accountID, "DuplicateDismissed", account.Version, duplicateDismissedPayload{AccountID: accountID, CandidateKey: input.CandidateKey, Note: input.Note})
}
