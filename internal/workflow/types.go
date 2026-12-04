package workflow

import "time"

type RoleTemplateItem struct {
	ID           string `json:"id"`
	Tool         string `json:"tool"`
	PlanName     string `json:"planName"`
	Strategy     string `json:"strategy"`
	TaskTitle    string `json:"taskTitle"`
	Instructions string `json:"instructions"`
	SortOrder    int    `json:"sortOrder"`
}

type RoleTemplate struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	IsActive    bool               `json:"isActive"`
	Items       []RoleTemplateItem `json:"items"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	Version     int                `json:"version"`
}

type LifecycleTask struct {
	ID             string     `json:"id"`
	EmployeeID     string     `json:"employeeId"`
	EmployeeName   string     `json:"employeeName"`
	AccountID      *string    `json:"accountId,omitempty"`
	Cycle          string     `json:"cycle"`
	TaskType       string     `json:"taskType"`
	Title          string     `json:"title"`
	Instructions   string     `json:"instructions"`
	AssigneeUserID *string    `json:"assigneeUserId,omitempty"`
	AssigneeName   string     `json:"assigneeName,omitempty"`
	DueDate        *string    `json:"dueDate,omitempty"`
	Status         string     `json:"status"`
	CompletionNote string     `json:"completionNote"`
	CompletedAt    *time.Time `json:"completedAt,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	Version        int        `json:"version"`
}

type Notification struct {
	ID        string     `json:"id"`
	UserID    string     `json:"userId"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      string     `json:"link"`
	DedupeKey string     `json:"dedupeKey"`
	ReadAt    *time.Time `json:"readAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

type AccountFlag struct {
	ID         string         `json:"id"`
	AccountID  string         `json:"accountId"`
	FlagKey    string         `json:"flagKey"`
	FlagType   string         `json:"flagType"`
	Status     string         `json:"status"`
	Details    map[string]any `json:"details"`
	RaisedAt   time.Time      `json:"raisedAt"`
	ResolvedAt *time.Time     `json:"resolvedAt,omitempty"`
}

type RenewalItem struct {
	AccountID   string `json:"accountId"`
	Tool        string `json:"tool"`
	PlanName    string `json:"planName"`
	RenewalDate string `json:"renewalDate"`
	DaysUntil   int    `json:"daysUntil"`
}

type IdleAccountItem struct {
	AccountID            string     `json:"accountId"`
	Tool                 string     `json:"tool"`
	PlanName             string     `json:"planName"`
	Reason               string     `json:"reason"`
	LastUsageConfirmedAt *time.Time `json:"lastUsageConfirmedAt,omitempty"`
}

type DuplicateCandidate struct {
	Key         string   `json:"key"`
	AccountIDs  []string `json:"accountIds"`
	EmployeeIDs []string `json:"employeeIds"`
	Reason      string   `json:"reason"`
}

type OffboardingRisk struct {
	EmployeeID             string   `json:"employeeId"`
	EmployeeName           string   `json:"employeeName"`
	ActiveAssignments      int      `json:"activeAssignments"`
	ActiveDeviceLogins     int      `json:"activeDeviceLogins"`
	PendingCredentialTasks int      `json:"pendingCredentialTasks"`
	AccountIDs             []string `json:"accountIds"`
}

type Dashboard struct {
	ActiveAccounts      int                  `json:"activeAccounts"`
	ActiveEmployees     int                  `json:"activeEmployees"`
	PendingTasks        int                  `json:"pendingTasks"`
	UpcomingRenewals    []RenewalItem        `json:"upcomingRenewals"`
	IdleAccounts        []IdleAccountItem    `json:"idleAccounts"`
	DuplicateCandidates []DuplicateCandidate `json:"duplicateCandidates"`
	OffboardingRisks    []OffboardingRisk    `json:"offboardingRisks"`
}

type RoleTemplateItemInput struct {
	Tool         string `json:"tool" binding:"required"`
	PlanName     string `json:"planName"`
	Strategy     string `json:"strategy"`
	TaskTitle    string `json:"taskTitle" binding:"required"`
	Instructions string `json:"instructions"`
	SortOrder    int    `json:"sortOrder"`
}

type CreateRoleTemplateInput struct {
	Name        string                  `json:"name" binding:"required"`
	Description string                  `json:"description"`
	Items       []RoleTemplateItemInput `json:"items"`
}

type UpdateRoleTemplateInput struct {
	ExpectedVersion int                     `json:"expectedVersion"`
	Name            string                  `json:"name" binding:"required"`
	Description     string                  `json:"description"`
	IsActive        bool                    `json:"isActive"`
	Items           []RoleTemplateItemInput `json:"items"`
}

type AssignTaskInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	AssigneeUserID  *string `json:"assigneeUserId"`
}

type UpdateTaskInput struct {
	ExpectedVersion int    `json:"expectedVersion"`
	Status          string `json:"status" binding:"required"`
	CompletionNote  string `json:"completionNote"`
}
