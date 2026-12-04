package catalog

import (
	"fmt"
	"sort"
	"time"
)

func allocateEqual(amountFen int64, employeeIDs []string) []AllocationInput {
	if amountFen < 0 {
		return nil
	}
	unique := make(map[string]struct{}, len(employeeIDs))
	for _, employeeID := range employeeIDs {
		if employeeID != "" {
			unique[employeeID] = struct{}{}
		}
	}
	ids := make([]string, 0, len(unique))
	for employeeID := range unique {
		ids = append(ids, employeeID)
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return nil
	}
	base := amountFen / int64(len(ids))
	remainder := amountFen % int64(len(ids))
	allocations := make([]AllocationInput, 0, len(ids))
	for index, employeeID := range ids {
		amount := base
		if int64(index) < remainder {
			amount++
		}
		allocations = append(allocations, AllocationInput{EmployeeID: employeeID, AmountFen: amount})
	}
	return allocations
}

func validateAllocationSum(amountFen int64, allocations []AllocationInput) error {
	var total int64
	seen := make(map[string]struct{}, len(allocations))
	for _, allocation := range allocations {
		if allocation.EmployeeID == "" || allocation.AmountFen < 0 {
			return fmt.Errorf("%w: invalid allocation", ErrValidation)
		}
		if _, exists := seen[allocation.EmployeeID]; exists {
			return fmt.Errorf("%w: duplicate employee allocation", ErrValidation)
		}
		seen[allocation.EmployeeID] = struct{}{}
		total += allocation.AmountFen
	}
	if total != amountFen {
		return fmt.Errorf("%w: allocation total %d does not match amount %d", ErrValidation, total, amountFen)
	}
	return nil
}

func monthBounds(month string) (string, string, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return "", "", fmt.Errorf("%w: month must use YYYY-MM", ErrValidation)
	}
	end := start.AddDate(0, 1, -1)
	return start.Format("2006-01-02"), end.Format("2006-01-02"), nil
}

func normalizeDate(value *string) (string, error) {
	if value == nil || *value == "" {
		return time.Now().Format("2006-01-02"), nil
	}
	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return "", fmt.Errorf("%w: date must use YYYY-MM-DD", ErrValidation)
	}
	return parsed.Format("2006-01-02"), nil
}

func optionalDate(value *string) (*string, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	normalized, err := normalizeDate(value)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}

func dateOverlaps(validFrom string, validTo *string, start, end string) bool {
	if validFrom > end {
		return false
	}
	if validTo != nil && *validTo < start {
		return false
	}
	return true
}
