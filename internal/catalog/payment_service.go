package catalog

import (
	"context"
	"fmt"
	"strings"

	"aiam/internal/auth"
	"aiam/internal/eventstore"
)

func (s *Service) RecordPayment(ctx context.Context, principal *auth.Principal, input RecordPaymentInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	if input.AmountFen <= 0 {
		return "", fmt.Errorf("%w: amount must be positive", ErrValidation)
	}
	account, err := s.accountByID(ctx, input.AccountID)
	if err != nil {
		return "", err
	}
	if account.Status != "active" {
		return "", fmt.Errorf("%w: account is archived", ErrValidation)
	}
	paidOn, err := normalizeDate(&input.PaidOn)
	if err != nil {
		return "", err
	}
	serviceStart, err := optionalDate(input.ServiceStart)
	if err != nil {
		return "", err
	}
	serviceEnd, err := optionalDate(input.ServiceEnd)
	if err != nil {
		return "", err
	}
	if (serviceStart == nil) != (serviceEnd == nil) {
		return "", fmt.Errorf("%w: service start and end must be provided together", ErrValidation)
	}
	if serviceStart == nil {
		start, end, err := monthBounds(paidOn[:7])
		if err != nil {
			return "", err
		}
		serviceStart, serviceEnd = &start, &end
	}
	if *serviceEnd < *serviceStart {
		return "", fmt.Errorf("%w: service end precedes service start", ErrValidation)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT employee_id FROM account_assignments
		WHERE account_id = ? AND valid_from <= ? AND (valid_to IS NULL OR valid_to >= ?)`, input.AccountID, *serviceEnd, *serviceStart)
	if err != nil {
		return "", err
	}
	var employeeIDs []string
	for rows.Next() {
		var employeeID string
		if err := rows.Scan(&employeeID); err != nil {
			_ = rows.Close()
			return "", err
		}
		employeeIDs = append(employeeIDs, employeeID)
	}
	if err := rows.Close(); err != nil {
		return "", err
	}
	paymentID := eventstore.NewID(ctx, "payment")
	payload := paymentRecordedPayload{
		PaymentID: paymentID, AccountID: input.AccountID, AmountFen: input.AmountFen, PaidOn: paidOn, ServiceStart: serviceStart, ServiceEnd: serviceEnd,
		Note: input.Note, ReceiptRef: strings.TrimSpace(input.ReceiptRef), Allocations: allocateEqual(input.AmountFen, employeeIDs),
	}
	if err := s.append(ctx, principal, "payment", paymentID, "PaymentRecorded", 0, payload); err != nil {
		return "", err
	}
	return paymentID, nil
}

func (s *Service) VoidPayment(ctx context.Context, principal *auth.Principal, paymentID string, input VoidPaymentInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	payment, err := s.paymentByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != payment.Version {
		return fmt.Errorf("%w: payment version conflict", eventstore.ErrVersionConflict)
	}
	if payment.Status == "voided" {
		return fmt.Errorf("%w: payment already voided", ErrConflict)
	}
	return s.append(ctx, principal, "payment", paymentID, "PaymentVoided", payment.Version, paymentVoidedPayload{PaymentID: paymentID})
}

func (s *Service) OverridePaymentAllocation(ctx context.Context, principal *auth.Principal, paymentID string, input OverridePaymentAllocationInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	payment, err := s.paymentByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != payment.Version {
		return fmt.Errorf("%w: payment version conflict", eventstore.ErrVersionConflict)
	}
	if err := validateAllocationSum(payment.AmountFen, input.Allocations); err != nil {
		return err
	}
	if err := s.ensureEmployeesExist(ctx, allocationEmployeeIDs(input.Allocations)); err != nil {
		return err
	}
	payload := paymentAllocationOverriddenPayload{PaymentID: paymentID, Allocations: input.Allocations}
	return s.append(ctx, principal, "payment", paymentID, "PaymentAllocationOverridden", payment.Version, payload)
}

func (s *Service) OverrideBudgetAllocation(ctx context.Context, principal *auth.Principal, accountID string, input OverrideBudgetAllocationInput) error {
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
	if _, _, err := monthBounds(input.PeriodMonth); err != nil {
		return err
	}
	if err := validateAllocationSum(account.BudgetMonthlyFen, input.Allocations); err != nil {
		return err
	}
	if err := s.ensureEmployeesExist(ctx, allocationEmployeeIDs(input.Allocations)); err != nil {
		return err
	}
	payload := budgetAllocationOverriddenPayload{AccountID: accountID, PeriodMonth: input.PeriodMonth, Allocations: input.Allocations}
	return s.append(ctx, principal, "account", accountID, "BudgetAllocationOverridden", account.Version, payload)
}

func allocationEmployeeIDs(allocations []AllocationInput) []string {
	ids := make([]string, 0, len(allocations))
	for _, allocation := range allocations {
		ids = append(ids, allocation.EmployeeID)
	}
	return ids
}
