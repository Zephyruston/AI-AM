package workflow

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

func (s *Service) UpcomingRenewals(ctx context.Context, days int) ([]RenewalItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, tool, plan_name, renewal_date FROM accounts WHERE status = 'active' AND renewal_date IS NOT NULL ORDER BY renewal_date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	today := time.Now()
	limit := today.AddDate(0, 0, days)
	items := make([]RenewalItem, 0)
	for rows.Next() {
		var item RenewalItem
		if err := rows.Scan(&item.AccountID, &item.Tool, &item.PlanName, &item.RenewalDate); err != nil {
			return nil, err
		}
		date, err := time.Parse("2006-01-02", item.RenewalDate)
		if err != nil || date.After(limit) {
			continue
		}
		item.DaysUntil = int(date.Sub(today).Hours() / 24)
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].DaysUntil < items[j].DaysUntil })
	return items, rows.Err()
}

func (s *Service) IdleAccounts(ctx context.Context) ([]IdleAccountItem, error) {
	idleDays, err := s.settingInt(ctx, "idle_after_days", 60)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, tool, plan_name, last_usage_confirmed_at FROM accounts WHERE status = 'active' ORDER BY tool, account_identifier`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]IdleAccountItem, 0)
	for rows.Next() {
		var item IdleAccountItem
		var lastUsage sqlNullString
		if err := rows.Scan(&item.AccountID, &item.Tool, &item.PlanName, &lastUsage); err != nil {
			return nil, err
		}
		var activeUsers int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE account_id = ? AND valid_to IS NULL`, item.AccountID).Scan(&activeUsers); err != nil {
			return nil, err
		}
		reason := ""
		if activeUsers == 0 {
			reason = "no_active_assignee"
		}
		if lastUsage.Valid {
			last, err := time.Parse(time.RFC3339Nano, lastUsage.String)
			if err == nil {
				item.LastUsageConfirmedAt = &last
				if reason == "" && time.Since(last) > time.Duration(idleDays)*24*time.Hour {
					reason = "usage_not_confirmed"
				}
			}
		} else if reason == "" {
			reason = "usage_never_confirmed"
		}
		if reason != "" {
			item.Reason = reason
			items = append(items, item)
		}
	}
	return items, rows.Err()
}

func (s *Service) DuplicateCandidates(ctx context.Context) ([]DuplicateCandidate, error) {
	dismissed := make(map[string]bool)
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT candidate_key FROM duplicate_dismissals`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			_ = rows.Close()
			return nil, err
		}
		dismissed[key] = true
	}
	_ = rows.Close()

	employeeTool := make(map[string][]string)
	rows, err = s.db.QueryContext(ctx, `SELECT DISTINCT a.employee_id, acc.tool, acc.id FROM account_assignments a JOIN accounts acc ON acc.id = a.account_id
		WHERE a.valid_to IS NULL AND acc.status = 'active' ORDER BY a.employee_id, acc.tool, acc.id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var employeeID, tool, accountID string
		if err := rows.Scan(&employeeID, &tool, &accountID); err != nil {
			_ = rows.Close()
			return nil, err
		}
		key := employeeID + "|" + tool
		employeeTool[key] = append(employeeTool[key], accountID)
	}
	_ = rows.Close()
	candidates := make([]DuplicateCandidate, 0)
	for key, accountIDs := range employeeTool {
		candidateKey := "employee-tool:" + key
		if len(accountIDs) > 1 && !dismissed[candidateKey] {
			parts := strings.SplitN(key, "|", 2)
			candidates = append(candidates, DuplicateCandidate{Key: candidateKey, AccountIDs: uniqueStrings(accountIDs), EmployeeIDs: []string{parts[0]}, Reason: "同一员工在同一工具下有多个有效账号"})
		}
	}

	groups := make(map[string][]string)
	rows, err = s.db.QueryContext(ctx, `SELECT id, tool, plan_name, COALESCE(owner_employee_id, ''), COALESCE(payer_employee_id, '') FROM accounts WHERE status = 'active' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, tool, plan, owner, payer string
		if err := rows.Scan(&id, &tool, &plan, &owner, &payer); err != nil {
			_ = rows.Close()
			return nil, err
		}
		key := strings.Join([]string{tool, plan, owner, payer}, "|")
		groups[key] = append(groups[key], id)
	}
	_ = rows.Close()
	for key, accountIDs := range groups {
		candidateKey := "account-group:" + key
		if len(accountIDs) > 1 && !dismissed[candidateKey] {
			candidates = append(candidates, DuplicateCandidate{Key: candidateKey, AccountIDs: uniqueStrings(accountIDs), Reason: "同工具、套餐、归属/付款人存在多个活跃账号"})
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Key < candidates[j].Key })
	return candidates, nil
}

func (s *Service) OffboardingRisks(ctx context.Context) ([]OffboardingRisk, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, full_name FROM employees WHERE status = 'offboarded' ORDER BY full_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	risks := make([]OffboardingRisk, 0)
	for rows.Next() {
		var risk OffboardingRisk
		if err := rows.Scan(&risk.EmployeeID, &risk.EmployeeName); err != nil {
			return nil, err
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE employee_id = ? AND valid_to IS NULL`, risk.EmployeeID).Scan(&risk.ActiveAssignments); err != nil {
			return nil, err
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_device_logins WHERE employee_id = ? AND logged_out_at IS NULL`, risk.EmployeeID).Scan(&risk.ActiveDeviceLogins); err != nil {
			return nil, err
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lifecycle_tasks WHERE employee_id = ? AND cycle = 'offboarding' AND task_type = 'rotate_shared_credential' AND status <> 'completed' AND status <> 'cancelled'`, risk.EmployeeID).Scan(&risk.PendingCredentialTasks); err != nil {
			return nil, err
		}
		accountRows, err := s.db.QueryContext(ctx, `SELECT DISTINCT account_id FROM account_assignments WHERE employee_id = ? AND valid_to IS NULL
			UNION SELECT DISTINCT account_id FROM account_device_logins WHERE employee_id = ? AND logged_out_at IS NULL`, risk.EmployeeID, risk.EmployeeID)
		if err != nil {
			return nil, err
		}
		for accountRows.Next() {
			var accountID string
			if err := accountRows.Scan(&accountID); err != nil {
				_ = accountRows.Close()
				return nil, err
			}
			risk.AccountIDs = append(risk.AccountIDs, accountID)
		}
		_ = accountRows.Close()
		if risk.ActiveAssignments > 0 || risk.ActiveDeviceLogins > 0 || risk.PendingCredentialTasks > 0 {
			risks = append(risks, risk)
		}
	}
	return risks, rows.Err()
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	var dashboard Dashboard
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM accounts WHERE status = 'active'`).Scan(&dashboard.ActiveAccounts); err != nil {
		return Dashboard{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM employees WHERE status = 'active'`).Scan(&dashboard.ActiveEmployees); err != nil {
		return Dashboard{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lifecycle_tasks WHERE status IN ('open','in_progress')`).Scan(&dashboard.PendingTasks); err != nil {
		return Dashboard{}, err
	}
	var err error
	dashboard.UpcomingRenewals, err = s.UpcomingRenewals(ctx, 30)
	if err != nil {
		return Dashboard{}, err
	}
	dashboard.IdleAccounts, err = s.IdleAccounts(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	dashboard.DuplicateCandidates, err = s.DuplicateCandidates(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	dashboard.OffboardingRisks, err = s.OffboardingRisks(ctx)
	return dashboard, err
}

type sqlNullString struct {
	String string
	Valid  bool
}

func (n *sqlNullString) Scan(value any) error {
	if value == nil {
		n.String, n.Valid = "", false
		return nil
	}
	switch typed := value.(type) {
	case string:
		n.String, n.Valid = typed, true
	case []byte:
		n.String, n.Valid = string(typed), true
	default:
		n.String, n.Valid = fmt.Sprint(typed), true
	}
	return nil
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result
}
