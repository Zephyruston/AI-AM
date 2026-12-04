package catalog

import (
	"context"
	"sort"
)

type ReportRow struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	BudgetFen int64  `json:"budgetFen"`
	ActualFen int64  `json:"actualFen"`
}

type MonthlyReport struct {
	Month                string      `json:"month"`
	TotalBudgetFen       int64       `json:"totalBudgetFen"`
	TotalActualFen       int64       `json:"totalActualFen"`
	UnallocatedActualFen int64       `json:"unallocatedActualFen"`
	ByPerson             []ReportRow `json:"byPerson"`
	ByTool               []ReportRow `json:"byTool"`
}

func (s *Service) MonthlyReport(ctx context.Context, month string) (MonthlyReport, error) {
	start, end, err := monthBounds(month)
	if err != nil {
		return MonthlyReport{}, err
	}
	report := MonthlyReport{Month: month}
	personBudget := make(map[string]int64)
	personActual := make(map[string]int64)
	toolBudget := make(map[string]int64)
	toolActual := make(map[string]int64)

	rows, err := s.db.QueryContext(ctx, `SELECT id, tool, budget_monthly_fen FROM accounts
		WHERE (start_date IS NULL OR start_date <= ?)
		AND (status = 'active' OR (status = 'archived' AND archived_at IS NOT NULL AND substr(archived_at, 1, 10) >= ?))`, end, start)
	if err != nil {
		return MonthlyReport{}, err
	}
	for rows.Next() {
		var accountID, tool string
		var budget int64
		if err := rows.Scan(&accountID, &tool, &budget); err != nil {
			_ = rows.Close()
			return MonthlyReport{}, err
		}
		report.TotalBudgetFen += budget
		toolBudget[tool] += budget
		allocations, err := s.budgetAllocationsForMonth(ctx, accountID, month, start, end, budget)
		if err != nil {
			_ = rows.Close()
			return MonthlyReport{}, err
		}
		for _, allocation := range allocations {
			personBudget[allocation.EmployeeID] += allocation.AmountFen
		}
	}
	if err := rows.Close(); err != nil {
		return MonthlyReport{}, err
	}

	paymentRows, err := s.db.QueryContext(ctx, `SELECT p.id, p.account_id, a.tool, p.amount_fen FROM payments p JOIN accounts a ON a.id = p.account_id
		WHERE p.status = 'paid' AND p.paid_on BETWEEN ? AND ?`, start, end)
	if err != nil {
		return MonthlyReport{}, err
	}
	for paymentRows.Next() {
		var paymentID, accountID, tool string
		var amount int64
		if err := paymentRows.Scan(&paymentID, &accountID, &tool, &amount); err != nil {
			_ = paymentRows.Close()
			return MonthlyReport{}, err
		}
		report.TotalActualFen += amount
		toolActual[tool] += amount
		var allocated int64
		allocationRows, err := s.db.QueryContext(ctx, `SELECT employee_id, amount_fen FROM payment_cost_allocations WHERE payment_id = ?`, paymentID)
		if err != nil {
			_ = paymentRows.Close()
			return MonthlyReport{}, err
		}
		for allocationRows.Next() {
			var employeeID string
			var allocation int64
			if err := allocationRows.Scan(&employeeID, &allocation); err != nil {
				_ = allocationRows.Close()
				_ = paymentRows.Close()
				return MonthlyReport{}, err
			}
			personActual[employeeID] += allocation
			allocated += allocation
		}
		_ = allocationRows.Close()
		report.UnallocatedActualFen += amount - allocated
	}
	if err := paymentRows.Close(); err != nil {
		return MonthlyReport{}, err
	}

	employeeNames, err := s.employeeNames(ctx)
	if err != nil {
		return MonthlyReport{}, err
	}
	report.ByPerson = buildReportRows(personBudget, personActual, employeeNames)
	report.ByTool = buildReportRows(toolBudget, toolActual, nil)
	return report, nil
}

func (s *Service) budgetAllocationsForMonth(ctx context.Context, accountID, month, start, end string, budget int64) ([]AllocationInput, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT employee_id, amount_fen FROM monthly_budget_allocations WHERE account_id = ? AND period_month = ?`, accountID, month)
	if err != nil {
		return nil, err
	}
	var allocations []AllocationInput
	for rows.Next() {
		var allocation AllocationInput
		if err := rows.Scan(&allocation.EmployeeID, &allocation.AmountFen); err != nil {
			_ = rows.Close()
			return nil, err
		}
		allocations = append(allocations, allocation)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(allocations) > 0 {
		return allocations, nil
	}
	rows, err = s.db.QueryContext(ctx, `SELECT DISTINCT employee_id FROM account_assignments WHERE account_id = ? AND valid_from <= ? AND (valid_to IS NULL OR valid_to >= ?)`, accountID, end, start)
	if err != nil {
		return nil, err
	}
	var employeeIDs []string
	for rows.Next() {
		var employeeID string
		if err := rows.Scan(&employeeID); err != nil {
			_ = rows.Close()
			return nil, err
		}
		employeeIDs = append(employeeIDs, employeeID)
	}
	_ = rows.Close()
	return allocateEqual(budget, employeeIDs), nil
}

func (s *Service) employeeNames(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, full_name FROM employees`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := make(map[string]string)
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		names[id] = name
	}
	return names, rows.Err()
}

func buildReportRows(budget, actual map[string]int64, labels map[string]string) []ReportRow {
	keys := make(map[string]struct{}, len(budget)+len(actual))
	for key := range budget {
		keys[key] = struct{}{}
	}
	for key := range actual {
		keys[key] = struct{}{}
	}
	rows := make([]ReportRow, 0, len(keys))
	for key := range keys {
		label := key
		if labels != nil {
			if name, ok := labels[key]; ok {
				label = name
			}
		}
		rows = append(rows, ReportRow{Key: key, Label: label, BudgetFen: budget[key], ActualFen: actual[key]})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].BudgetFen+rows[i].ActualFen == rows[j].BudgetFen+rows[j].ActualFen {
			return rows[i].Label < rows[j].Label
		}
		return rows[i].BudgetFen+rows[i].ActualFen > rows[j].BudgetFen+rows[j].ActualFen
	})
	return rows
}
