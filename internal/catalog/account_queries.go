package catalog

import (
	"context"
	"strings"
	"unicode"

	"aiam/internal/auth"
)

const accountColumns = `id, tool, plan_name, account_identifier, owner_employee_id, payer_employee_id, billing_cycle, budget_monthly_fen, start_date, renewal_date, status, credential_ref, last_usage_confirmed_at, notes, created_at, updated_at, archived_at, version`

func (s *Service) CanAccessAccount(ctx context.Context, principal *auth.Principal, accountID string) bool {
	if principal == nil {
		return false
	}
	if principal.Role == auth.RoleAdmin {
		return true
	}
	if principal.EmployeeID == nil {
		return false
	}
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE account_id = ? AND employee_id = ? AND valid_to IS NULL`, accountID, *principal.EmployeeID).Scan(&count)
	return err == nil && count > 0
}

func (s *Service) ListAccounts(ctx context.Context, principal *auth.Principal, status, tool, search string) ([]Account, error) {
	conditions := make([]string, 0, 4)
	args := make([]any, 0, 6)
	if principal == nil {
		return nil, auth.ErrUnauthorized
	}
	if principal.Role != auth.RoleAdmin {
		if principal.EmployeeID == nil {
			return []Account{}, nil
		}
		conditions = append(conditions, `EXISTS (SELECT 1 FROM account_assignments x WHERE x.account_id = accounts.id AND x.employee_id = ? AND x.valid_to IS NULL)`)
		args = append(args, *principal.EmployeeID)
		conditions = append(conditions, `accounts.status = 'active'`)
	}
	if status != "" {
		conditions = append(conditions, "accounts.status = ?")
		args = append(args, status)
	}
	if tool != "" {
		conditions = append(conditions, "accounts.tool = ?")
		args = append(args, tool)
	}
	if search != "" {
		conditions = append(conditions, `(accounts.account_identifier LIKE ? OR accounts.plan_name LIKE ? OR accounts.tool LIKE ?)`)
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern)
	}
	query := `SELECT ` + accountColumns + ` FROM accounts`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY accounts.tool, accounts.account_identifier"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var accounts []Account
	for rows.Next() {
		account, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		if principal.Role != auth.RoleAdmin {
			sanitizeAccountForEmployee(&account)
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (s *Service) GetAccountDetail(ctx context.Context, principal *auth.Principal, accountID string) (AccountDetail, error) {
	if principal == nil {
		return AccountDetail{}, auth.ErrUnauthorized
	}
	account, err := s.accountByID(ctx, accountID)
	if err != nil {
		return AccountDetail{}, err
	}
	if !s.CanAccessAccount(ctx, principal, accountID) {
		return AccountDetail{}, auth.ErrForbidden
	}
	detail := AccountDetail{
		Account:      account,
		Assignments:  make([]Assignment, 0),
		DeviceLogins: make([]DeviceLogin, 0),
		Payments:     make([]Payment, 0),
	}
	if principal.Role != auth.RoleAdmin {
		sanitizeAccountForEmployee(&detail.Account)
		var count int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE account_id = ? AND valid_to IS NULL`, accountID).Scan(&count); err != nil {
			return AccountDetail{}, err
		}
		detail.CoUserCount = count
		rows, err := s.db.QueryContext(ctx, `SELECT l.id, l.account_id, l.device_id, d.asset_tag, d.hostname, l.employee_id, e.full_name, l.logged_in_at, l.logged_out_at, l.last_seen_at, l.note, l.created_at, l.version
			FROM account_device_logins l JOIN devices d ON d.id = l.device_id JOIN employees e ON e.id = l.employee_id
			WHERE l.account_id = ? AND l.employee_id = ? ORDER BY l.logged_in_at DESC`, accountID, *principal.EmployeeID)
		if err != nil {
			return AccountDetail{}, err
		}
		for rows.Next() {
			login, err := scanDeviceLogin(rows)
			if err != nil {
				_ = rows.Close()
				return AccountDetail{}, err
			}
			detail.DeviceLogins = append(detail.DeviceLogins, login)
		}
		_ = rows.Close()
		return detail, rows.Err()
	}

	assignmentRows, err := s.db.QueryContext(ctx, `SELECT a.id, a.account_id, a.employee_id, e.full_name, a.valid_from, a.valid_to, a.note, a.created_at, a.version
		FROM account_assignments a JOIN employees e ON e.id = a.employee_id WHERE a.account_id = ? ORDER BY a.valid_from DESC, e.full_name`, accountID)
	if err != nil {
		return AccountDetail{}, err
	}
	for assignmentRows.Next() {
		assignment, err := scanAssignment(assignmentRows)
		if err != nil {
			_ = assignmentRows.Close()
			return AccountDetail{}, err
		}
		detail.Assignments = append(detail.Assignments, assignment)
	}
	_ = assignmentRows.Close()

	loginRows, err := s.db.QueryContext(ctx, `SELECT l.id, l.account_id, l.device_id, d.asset_tag, d.hostname, l.employee_id, e.full_name, l.logged_in_at, l.logged_out_at, l.last_seen_at, l.note, l.created_at, l.version
		FROM account_device_logins l JOIN devices d ON d.id = l.device_id JOIN employees e ON e.id = l.employee_id WHERE l.account_id = ? ORDER BY l.logged_in_at DESC`, accountID)
	if err != nil {
		return AccountDetail{}, err
	}
	for loginRows.Next() {
		login, err := scanDeviceLogin(loginRows)
		if err != nil {
			_ = loginRows.Close()
			return AccountDetail{}, err
		}
		detail.DeviceLogins = append(detail.DeviceLogins, login)
	}
	_ = loginRows.Close()

	paymentRows, err := s.db.QueryContext(ctx, `SELECT p.id, p.account_id, a.tool, p.amount_fen, p.paid_on, p.service_start, p.service_end, p.status, p.note, p.receipt_ref, p.created_at, p.updated_at, p.version
		FROM payments p JOIN accounts a ON a.id = p.account_id WHERE p.account_id = ? ORDER BY p.paid_on DESC`, accountID)
	if err != nil {
		return AccountDetail{}, err
	}
	for paymentRows.Next() {
		payment, err := scanPayment(paymentRows)
		if err != nil {
			_ = paymentRows.Close()
			return AccountDetail{}, err
		}
		payment.Allocations, err = s.loadAllocations(ctx, payment.ID)
		if err != nil {
			_ = paymentRows.Close()
			return AccountDetail{}, err
		}
		detail.Payments = append(detail.Payments, payment)
	}
	_ = paymentRows.Close()
	return detail, paymentRows.Err()
}

func (s *Service) ListPayments(ctx context.Context, month string) ([]Payment, error) {
	query := `SELECT p.id, p.account_id, a.tool, p.amount_fen, p.paid_on, p.service_start, p.service_end, p.status, p.note, p.receipt_ref, p.created_at, p.updated_at, p.version
		FROM payments p JOIN accounts a ON a.id = p.account_id`
	var args []any
	if month != "" {
		start, end, err := monthBounds(month)
		if err != nil {
			return nil, err
		}
		query += ` WHERE p.paid_on BETWEEN ? AND ?`
		args = append(args, start, end)
	}
	query += ` ORDER BY p.paid_on DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var payments []Payment
	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		payment.Allocations, err = s.loadAllocations(ctx, payment.ID)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	return payments, rows.Err()
}

func sanitizeAccountForEmployee(account *Account) {
	account.AccountIdentifier = maskIdentifier(account.AccountIdentifier)
	account.OwnerEmployeeID = nil
	account.PayerEmployeeID = nil
	account.BudgetMonthlyFen = 0
	account.CredentialRef = ""
	account.Notes = ""
}

func maskIdentifier(value string) string {
	runes := []rune(value)
	if len(runes) <= 2 {
		return strings.Repeat("*", len(runes))
	}
	if at := strings.Index(value, "@"); at > 0 {
		local := []rune(value[:at])
		if len(local) <= 1 {
			return runeMask(local[0]) + "***" + value[at:]
		}
		return string(local[0]) + "***" + value[at:]
	}
	return string(runes[0]) + strings.Repeat("*", len(runes)-2) + string(runes[len(runes)-1])
}

func runeMask(value rune) string {
	if unicode.IsLetter(value) || unicode.IsDigit(value) {
		return string(value)
	}
	return "*"
}
