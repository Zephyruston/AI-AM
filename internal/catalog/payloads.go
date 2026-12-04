package catalog

import "time"

type employeeCreatedPayload struct {
	EmployeeID     string  `json:"employeeId"`
	EmployeeNo     string  `json:"employeeNo"`
	FullName       string  `json:"fullName"`
	Department     string  `json:"department"`
	Position       string  `json:"position"`
	HireDate       *string `json:"hireDate"`
	RoleTemplateID *string `json:"roleTemplateId"`
	Notes          string  `json:"notes"`
}

type employeeUpdatedPayload struct {
	EmployeeID     string  `json:"employeeId"`
	EmployeeNo     string  `json:"employeeNo"`
	FullName       string  `json:"fullName"`
	Department     string  `json:"department"`
	Position       string  `json:"position"`
	HireDate       *string `json:"hireDate"`
	RoleTemplateID *string `json:"roleTemplateId"`
	Notes          string  `json:"notes"`
}

type employeeOffboardedPayload struct {
	EmployeeID string  `json:"employeeId"`
	LeaveDate  *string `json:"leaveDate"`
}

type deviceCreatedPayload struct {
	DeviceID     string `json:"deviceId"`
	AssetTag     string `json:"assetTag"`
	Hostname     string `json:"hostname"`
	SerialNumber string `json:"serialNumber"`
	OSName       string `json:"osName"`
	Notes        string `json:"notes"`
}

type deviceAssignedPayload struct {
	DeviceID   string  `json:"deviceId"`
	EmployeeID *string `json:"employeeId"`
	AssignedAt *string `json:"assignedAt"`
}

type deviceRetiredPayload struct {
	DeviceID  string  `json:"deviceId"`
	RetiredAt *string `json:"retiredAt"`
}

type accountCreatedPayload struct {
	AccountID         string  `json:"accountId"`
	Tool              string  `json:"tool"`
	PlanName          string  `json:"planName"`
	AccountIdentifier string  `json:"accountIdentifier"`
	OwnerEmployeeID   *string `json:"ownerEmployeeId"`
	PayerEmployeeID   *string `json:"payerEmployeeId"`
	BillingCycle      string  `json:"billingCycle"`
	BudgetMonthlyFen  int64   `json:"budgetMonthlyFen"`
	StartDate         *string `json:"startDate"`
	RenewalDate       *string `json:"renewalDate"`
	CredentialRef     string  `json:"credentialRef"`
	Notes             string  `json:"notes"`
}

type accountUpdatedPayload struct {
	AccountID         string  `json:"accountId"`
	Tool              string  `json:"tool"`
	PlanName          string  `json:"planName"`
	AccountIdentifier string  `json:"accountIdentifier"`
	OwnerEmployeeID   *string `json:"ownerEmployeeId"`
	PayerEmployeeID   *string `json:"payerEmployeeId"`
	BillingCycle      string  `json:"billingCycle"`
	BudgetMonthlyFen  int64   `json:"budgetMonthlyFen"`
	StartDate         *string `json:"startDate"`
	RenewalDate       *string `json:"renewalDate"`
	CredentialRef     string  `json:"credentialRef"`
	Notes             string  `json:"notes"`
}

type accountArchivedPayload struct {
	AccountID  string    `json:"accountId"`
	ArchivedAt time.Time `json:"archivedAt"`
}

type assignmentGrantedPayload struct {
	AssignmentID string `json:"assignmentId"`
	AccountID    string `json:"accountId"`
	EmployeeID   string `json:"employeeId"`
	ValidFrom    string `json:"validFrom"`
	Note         string `json:"note"`
}

type assignmentRevokedPayload struct {
	AssignmentID string `json:"assignmentId"`
	AccountID    string `json:"accountId"`
	RevokedAt    string `json:"revokedAt"`
}

type deviceLoginRecordedPayload struct {
	LoginID    string `json:"loginId"`
	AccountID  string `json:"accountId"`
	DeviceID   string `json:"deviceId"`
	EmployeeID string `json:"employeeId"`
	LoggedInAt string `json:"loggedInAt"`
	Note       string `json:"note"`
}

type deviceLoginClosedPayload struct {
	LoginID     string `json:"loginId"`
	AccountID   string `json:"accountId"`
	LoggedOutAt string `json:"loggedOutAt"`
}

type paymentRecordedPayload struct {
	PaymentID    string            `json:"paymentId"`
	AccountID    string            `json:"accountId"`
	AmountFen    int64             `json:"amountFen"`
	PaidOn       string            `json:"paidOn"`
	ServiceStart *string           `json:"serviceStart"`
	ServiceEnd   *string           `json:"serviceEnd"`
	Note         string            `json:"note"`
	ReceiptRef   string            `json:"receiptRef"`
	Allocations  []AllocationInput `json:"allocations"`
}

type paymentVoidedPayload struct {
	PaymentID string `json:"paymentId"`
}

type paymentAllocationOverriddenPayload struct {
	PaymentID   string            `json:"paymentId"`
	Allocations []AllocationInput `json:"allocations"`
}

type budgetAllocationOverriddenPayload struct {
	AccountID   string            `json:"accountId"`
	PeriodMonth string            `json:"periodMonth"`
	Allocations []AllocationInput `json:"allocations"`
}

type usageConfirmedPayload struct {
	AccountID   string    `json:"accountId"`
	ConfirmedAt time.Time `json:"confirmedAt"`
}

type duplicateDismissedPayload struct {
	AccountID    string `json:"accountId"`
	CandidateKey string `json:"candidateKey"`
	Note         string `json:"note"`
}
