package catalog

import "time"

type Employee struct {
	ID             string    `json:"id"`
	EmployeeNo     string    `json:"employeeNo"`
	FullName       string    `json:"fullName"`
	Department     string    `json:"department"`
	Position       string    `json:"position"`
	Status         string    `json:"status"`
	HireDate       *string   `json:"hireDate,omitempty"`
	LeaveDate      *string   `json:"leaveDate,omitempty"`
	UserID         *string   `json:"userId,omitempty"`
	RoleTemplateID *string   `json:"roleTemplateId,omitempty"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	Version        int       `json:"version"`
}

type Device struct {
	ID                 string    `json:"id"`
	AssetTag           string    `json:"assetTag"`
	Hostname           string    `json:"hostname"`
	SerialNumber       string    `json:"serialNumber"`
	OSName             string    `json:"osName"`
	Status             string    `json:"status"`
	AssignedEmployeeID *string   `json:"assignedEmployeeId,omitempty"`
	AssignedAt         *string   `json:"assignedAt,omitempty"`
	RetiredAt          *string   `json:"retiredAt,omitempty"`
	Notes              string    `json:"notes"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
	Version            int       `json:"version"`
}

type Account struct {
	ID                   string    `json:"id"`
	Tool                 string    `json:"tool"`
	PlanName             string    `json:"planName"`
	AccountIdentifier    string    `json:"accountIdentifier"`
	OwnerEmployeeID      *string   `json:"ownerEmployeeId,omitempty"`
	PayerEmployeeID      *string   `json:"payerEmployeeId,omitempty"`
	BillingCycle         string    `json:"billingCycle"`
	BudgetMonthlyFen     int64     `json:"budgetMonthlyFen"`
	StartDate            *string   `json:"startDate,omitempty"`
	RenewalDate          *string   `json:"renewalDate,omitempty"`
	Status               string    `json:"status"`
	CredentialRef        string    `json:"credentialRef,omitempty"`
	LastUsageConfirmedAt *string   `json:"lastUsageConfirmedAt,omitempty"`
	Notes                string    `json:"notes"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
	ArchivedAt           *string   `json:"archivedAt,omitempty"`
	Version              int       `json:"version"`
}

type Assignment struct {
	ID           string    `json:"id"`
	AccountID    string    `json:"accountId"`
	EmployeeID   string    `json:"employeeId"`
	EmployeeName string    `json:"employeeName"`
	ValidFrom    string    `json:"validFrom"`
	ValidTo      *string   `json:"validTo,omitempty"`
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"createdAt"`
	Version      int       `json:"version"`
}

type DeviceLogin struct {
	ID           string    `json:"id"`
	AccountID    string    `json:"accountId"`
	DeviceID     string    `json:"deviceId"`
	AssetTag     string    `json:"assetTag"`
	Hostname     string    `json:"hostname"`
	EmployeeID   string    `json:"employeeId"`
	EmployeeName string    `json:"employeeName"`
	LoggedInAt   string    `json:"loggedInAt"`
	LoggedOutAt  *string   `json:"loggedOutAt,omitempty"`
	LastSeenAt   *string   `json:"lastSeenAt,omitempty"`
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"createdAt"`
	Version      int       `json:"version"`
}

type CostAllocation struct {
	EmployeeID   string `json:"employeeId"`
	EmployeeName string `json:"employeeName,omitempty"`
	AmountFen    int64  `json:"amountFen"`
	IsOverride   bool   `json:"isOverride"`
	Note         string `json:"note"`
}

type Payment struct {
	ID           string           `json:"id"`
	AccountID    string           `json:"accountId"`
	Tool         string           `json:"tool,omitempty"`
	AmountFen    int64            `json:"amountFen"`
	PaidOn       string           `json:"paidOn"`
	ServiceStart *string          `json:"serviceStart,omitempty"`
	ServiceEnd   *string          `json:"serviceEnd,omitempty"`
	Status       string           `json:"status"`
	Note         string           `json:"note"`
	ReceiptRef   string           `json:"receiptRef,omitempty"`
	Allocations  []CostAllocation `json:"allocations"`
	CreatedAt    time.Time        `json:"createdAt"`
	UpdatedAt    time.Time        `json:"updatedAt"`
	Version      int              `json:"version"`
}

type AccountDetail struct {
	Account      Account       `json:"account"`
	Assignments  []Assignment  `json:"assignments"`
	DeviceLogins []DeviceLogin `json:"deviceLogins"`
	Payments     []Payment     `json:"payments"`
	CoUserCount  int           `json:"coUserCount,omitempty"`
}

type CreateEmployeeInput struct {
	EmployeeNo     string  `json:"employeeNo"`
	FullName       string  `json:"fullName" binding:"required"`
	Department     string  `json:"department"`
	Position       string  `json:"position"`
	HireDate       *string `json:"hireDate"`
	RoleTemplateID *string `json:"roleTemplateId"`
	Notes          string  `json:"notes"`
}

type UpdateEmployeeInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	EmployeeNo      string  `json:"employeeNo"`
	FullName        string  `json:"fullName" binding:"required"`
	Department      string  `json:"department"`
	Position        string  `json:"position"`
	HireDate        *string `json:"hireDate"`
	RoleTemplateID  *string `json:"roleTemplateId"`
	Notes           string  `json:"notes"`
}

type OffboardEmployeeInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	LeaveDate       *string `json:"leaveDate"`
}

type CreateDeviceInput struct {
	AssetTag     string `json:"assetTag" binding:"required"`
	Hostname     string `json:"hostname"`
	SerialNumber string `json:"serialNumber"`
	OSName       string `json:"osName"`
	Notes        string `json:"notes"`
}

type AssignDeviceInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	EmployeeID      *string `json:"employeeId"`
}

type CreateAccountInput struct {
	Tool              string  `json:"tool" binding:"required"`
	PlanName          string  `json:"planName"`
	AccountIdentifier string  `json:"accountIdentifier" binding:"required"`
	OwnerEmployeeID   *string `json:"ownerEmployeeId"`
	PayerEmployeeID   *string `json:"payerEmployeeId"`
	BillingCycle      string  `json:"billingCycle"`
	BudgetMonthlyFen  int64   `json:"budgetMonthlyFen"`
	StartDate         *string `json:"startDate"`
	RenewalDate       *string `json:"renewalDate"`
	CredentialRef     string  `json:"credentialRef"`
	Notes             string  `json:"notes"`
}

type UpdateAccountInput struct {
	ExpectedVersion   int     `json:"expectedVersion"`
	Tool              string  `json:"tool" binding:"required"`
	PlanName          string  `json:"planName"`
	AccountIdentifier string  `json:"accountIdentifier" binding:"required"`
	OwnerEmployeeID   *string `json:"ownerEmployeeId"`
	PayerEmployeeID   *string `json:"payerEmployeeId"`
	BillingCycle      string  `json:"billingCycle"`
	BudgetMonthlyFen  int64   `json:"budgetMonthlyFen"`
	StartDate         *string `json:"startDate"`
	RenewalDate       *string `json:"renewalDate"`
	CredentialRef     string  `json:"credentialRef"`
	Notes             string  `json:"notes"`
}

type GrantAssignmentInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	EmployeeID      string  `json:"employeeId" binding:"required"`
	ValidFrom       *string `json:"validFrom"`
	Note            string  `json:"note"`
}

type RevokeAssignmentInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	RevokedAt       *string `json:"revokedAt"`
}

type RecordDeviceLoginInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	DeviceID        string  `json:"deviceId" binding:"required"`
	EmployeeID      string  `json:"employeeId" binding:"required"`
	LoggedInAt      *string `json:"loggedInAt"`
	Note            string  `json:"note"`
}

type CloseDeviceLoginInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	LoggedOutAt     *string `json:"loggedOutAt"`
}

type RecordPaymentInput struct {
	AccountID    string  `json:"accountId" binding:"required"`
	AmountFen    int64   `json:"amountFen" binding:"required"`
	PaidOn       string  `json:"paidOn" binding:"required"`
	ServiceStart *string `json:"serviceStart"`
	ServiceEnd   *string `json:"serviceEnd"`
	Note         string  `json:"note"`
	ReceiptRef   string  `json:"receiptRef"`
}

type AllocationInput struct {
	EmployeeID string `json:"employeeId" binding:"required"`
	AmountFen  int64  `json:"amountFen"`
	Note       string `json:"note"`
}

type OverridePaymentAllocationInput struct {
	ExpectedVersion int               `json:"expectedVersion"`
	Allocations     []AllocationInput `json:"allocations" binding:"required"`
}

type VoidPaymentInput struct {
	ExpectedVersion int `json:"expectedVersion"`
}

type ConfirmUsageInput struct {
	ExpectedVersion int `json:"expectedVersion"`
}

type ArchiveAccountInput struct {
	ExpectedVersion int `json:"expectedVersion"`
}

type DismissDuplicateInput struct {
	ExpectedVersion int    `json:"expectedVersion"`
	CandidateKey    string `json:"candidateKey" binding:"required"`
	Note            string `json:"note"`
}

type OverrideBudgetAllocationInput struct {
	ExpectedVersion int               `json:"expectedVersion"`
	PeriodMonth     string            `json:"periodMonth" binding:"required"`
	Allocations     []AllocationInput `json:"allocations"`
}
