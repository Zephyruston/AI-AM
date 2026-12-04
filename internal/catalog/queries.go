package catalog

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Service) employeeByID(ctx context.Context, employeeID string) (Employee, error) {
	employee, err := scanEmployee(s.db.QueryRowContext(ctx, `SELECT id, employee_no, full_name, department, position, status, hire_date, leave_date, user_id, role_template_id, notes, created_at, updated_at, version FROM employees WHERE id = ?`, employeeID))
	if errors.Is(err, sql.ErrNoRows) {
		return Employee{}, ErrNotFound
	}
	return employee, err
}

func (s *Service) deviceByID(ctx context.Context, deviceID string) (Device, error) {
	device, err := scanDevice(s.db.QueryRowContext(ctx, `SELECT id, asset_tag, hostname, serial_number, os_name, status, assigned_employee_id, assigned_at, retired_at, notes, created_at, updated_at, version FROM devices WHERE id = ?`, deviceID))
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	return device, err
}

func (s *Service) accountByID(ctx context.Context, accountID string) (Account, error) {
	account, err := scanAccount(s.db.QueryRowContext(ctx, `SELECT id, tool, plan_name, account_identifier, owner_employee_id, payer_employee_id, billing_cycle, budget_monthly_fen, start_date, renewal_date, status, credential_ref, last_usage_confirmed_at, notes, created_at, updated_at, archived_at, version FROM accounts WHERE id = ?`, accountID))
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	return account, err
}

func (s *Service) paymentByID(ctx context.Context, paymentID string) (Payment, error) {
	payment, err := scanPayment(s.db.QueryRowContext(ctx, `SELECT p.id, p.account_id, a.tool, p.amount_fen, p.paid_on, p.service_start, p.service_end, p.status, p.note, p.receipt_ref, p.created_at, p.updated_at, p.version
		FROM payments p JOIN accounts a ON a.id = p.account_id WHERE p.id = ?`, paymentID))
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	if err == nil {
		payment.Allocations, err = s.loadAllocations(ctx, paymentID)
	}
	return payment, err
}

func (s *Service) ListEmployees(ctx context.Context) ([]Employee, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, employee_no, full_name, department, position, status, hire_date, leave_date, user_id, role_template_id, notes, created_at, updated_at, version FROM employees ORDER BY full_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var employees []Employee
	for rows.Next() {
		employee, err := scanEmployee(rows)
		if err != nil {
			return nil, err
		}
		employees = append(employees, employee)
	}
	return employees, rows.Err()
}

func (s *Service) GetEmployee(ctx context.Context, employeeID string) (Employee, error) {
	return s.employeeByID(ctx, employeeID)
}

func (s *Service) ListDevices(ctx context.Context) ([]Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, asset_tag, hostname, serial_number, os_name, status, assigned_employee_id, assigned_at, retired_at, notes, created_at, updated_at, version FROM devices ORDER BY asset_tag`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var devices []Device
	for rows.Next() {
		device, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

func (s *Service) GetDevice(ctx context.Context, deviceID string) (Device, error) {
	return s.deviceByID(ctx, deviceID)
}

func (s *Service) loadAllocations(ctx context.Context, paymentID string) ([]CostAllocation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.employee_id, e.full_name, c.amount_fen, c.is_override, c.note
		FROM payment_cost_allocations c JOIN employees e ON e.id = c.employee_id WHERE c.payment_id = ? ORDER BY e.full_name`, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var allocations []CostAllocation
	for rows.Next() {
		var allocation CostAllocation
		var override int
		var note string
		if err := rows.Scan(&allocation.EmployeeID, &allocation.EmployeeName, &allocation.AmountFen, &override, &note); err != nil {
			return nil, err
		}
		allocation.IsOverride = override == 1
		allocation.Note = note
		allocations = append(allocations, allocation)
	}
	return allocations, rows.Err()
}
