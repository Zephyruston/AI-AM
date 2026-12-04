package catalog

import (
	"errors"
	"testing"
)

func TestAllocateEqualDistributesRemainderDeterministically(t *testing.T) {
	allocations := allocateEqual(10001, []string{"c", "a", "b", "a"})
	if len(allocations) != 3 {
		t.Fatalf("expected 3 unique allocations, got %d", len(allocations))
	}
	if allocations[0].EmployeeID != "a" || allocations[1].EmployeeID != "b" || allocations[2].EmployeeID != "c" {
		t.Fatalf("allocations are not sorted: %+v", allocations)
	}
	var total int64
	for _, allocation := range allocations {
		total += allocation.AmountFen
	}
	if total != 10001 {
		t.Fatalf("allocation total=%d", total)
	}
	if allocations[0].AmountFen != 3334 || allocations[1].AmountFen != 3334 || allocations[2].AmountFen != 3333 {
		t.Fatalf("unexpected remainder distribution: %+v", allocations)
	}
}

func TestAllocateEqualWithoutEmployees(t *testing.T) {
	if allocations := allocateEqual(1000, nil); len(allocations) != 0 {
		t.Fatalf("expected no allocations, got %+v", allocations)
	}
}

func TestValidateAllocationSum(t *testing.T) {
	if err := validateAllocationSum(1000, []AllocationInput{{EmployeeID: "a", AmountFen: 600}, {EmployeeID: "b", AmountFen: 400}}); err != nil {
		t.Fatal(err)
	}
	if err := validateAllocationSum(1000, []AllocationInput{{EmployeeID: "a", AmountFen: 600}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
	if err := validateAllocationSum(1000, []AllocationInput{{EmployeeID: "a", AmountFen: 500}, {EmployeeID: "a", AmountFen: 500}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected duplicate validation error, got %v", err)
	}
}
