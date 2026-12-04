package catalog

import (
	"aiam/internal/projection"
)

func RegisterProjection(projector *projection.Projector) {
	projector.Register("EmployeeCreated", projectEmployeeCreated)
	projector.Register("EmployeeUpdated", projectEmployeeUpdated)
	projector.Register("EmployeeOffboarded", projectEmployeeOffboarded)
	projector.Register("DeviceCreated", projectDeviceCreated)
	projector.Register("DeviceAssigned", projectDeviceAssigned)
	projector.Register("DeviceRetired", projectDeviceRetired)
	projector.Register("AccountCreated", projectAccountCreated)
	projector.Register("AccountUpdated", projectAccountUpdated)
	projector.Register("AccountArchived", projectAccountArchived)
	projector.Register("AssignmentGranted", projectAssignmentGranted)
	projector.Register("AssignmentRevoked", projectAssignmentRevoked)
	projector.Register("DeviceLoginRecorded", projectDeviceLoginRecorded)
	projector.Register("DeviceLoginClosed", projectDeviceLoginClosed)
	projector.Register("PaymentRecorded", projectPaymentRecorded)
	projector.Register("PaymentVoided", projectPaymentVoided)
	projector.Register("PaymentAllocationOverridden", projectPaymentAllocationOverridden)
	projector.Register("BudgetAllocationOverridden", projectBudgetAllocationOverridden)
	projector.Register("UsageConfirmed", projectUsageConfirmed)
	projector.Register("DuplicateDismissed", projectDuplicateDismissed)
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
