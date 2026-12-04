package workflow

import "time"

type roleTemplateItemPayload struct {
	ID           string `json:"id"`
	Tool         string `json:"tool"`
	PlanName     string `json:"planName"`
	Strategy     string `json:"strategy"`
	TaskTitle    string `json:"taskTitle"`
	Instructions string `json:"instructions"`
	SortOrder    int    `json:"sortOrder"`
}

type roleTemplateCreatedPayload struct {
	TemplateID  string                    `json:"templateId"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	IsActive    bool                      `json:"isActive"`
	Items       []roleTemplateItemPayload `json:"items"`
}

type roleTemplateUpdatedPayload struct {
	TemplateID  string                    `json:"templateId"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	IsActive    bool                      `json:"isActive"`
	Items       []roleTemplateItemPayload `json:"items"`
}

type taskPayload struct {
	ID             string  `json:"id"`
	EmployeeID     string  `json:"employeeId"`
	AccountID      *string `json:"accountId"`
	Cycle          string  `json:"cycle"`
	TaskType       string  `json:"taskType"`
	Title          string  `json:"title"`
	Instructions   string  `json:"instructions"`
	AssigneeUserID *string `json:"assigneeUserId"`
	DueDate        *string `json:"dueDate"`
}

type lifecycleTasksGeneratedPayload struct {
	EmployeeID string        `json:"employeeId"`
	Cycle      string        `json:"cycle"`
	Tasks      []taskPayload `json:"tasks"`
}

type taskAssignedPayload struct {
	TaskID         string  `json:"taskId"`
	AssigneeUserID *string `json:"assigneeUserId"`
}

type taskStatusChangedPayload struct {
	TaskID         string     `json:"taskId"`
	Status         string     `json:"status"`
	CompletionNote string     `json:"completionNote"`
	CompletedAt    *time.Time `json:"completedAt"`
}

type notificationIssuedPayload struct {
	NotificationID string `json:"notificationId"`
	UserID         string `json:"userId"`
	Type           string `json:"type"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	Link           string `json:"link"`
	DedupeKey      string `json:"dedupeKey"`
}

type notificationReadPayload struct {
	NotificationID string `json:"notificationId"`
}

type accountFlagRaisedPayload struct {
	FlagID    string         `json:"flagId"`
	AccountID string         `json:"accountId"`
	FlagKey   string         `json:"flagKey"`
	FlagType  string         `json:"flagType"`
	Details   map[string]any `json:"details"`
}

type accountFlagResolvedPayload struct {
	AccountID string `json:"accountId"`
	FlagKey   string `json:"flagKey"`
}
