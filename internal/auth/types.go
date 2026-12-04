package auth

import "time"

const (
	RoleAdmin     = "admin"
	RoleEmployee  = "employee"
	SessionCookie = "aiam_session"
)

type Principal struct {
	SessionID   string  `json:"sessionId"`
	UserID      string  `json:"userId"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	Role        string  `json:"role"`
	EmployeeID  *string `json:"employeeId,omitempty"`
}

type User struct {
	ID                string     `json:"id"`
	Username          string     `json:"username"`
	DisplayName       string     `json:"displayName"`
	Role              string     `json:"role"`
	Status            string     `json:"status"`
	EmployeeID        *string    `json:"employeeId,omitempty"`
	PasswordChangedAt *time.Time `json:"passwordChangedAt,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
	Version           int        `json:"version"`
}

type LoginResult struct {
	Principal    Principal `json:"principal"`
	SessionToken string    `json:"sessionToken"`
	CSRFToken    string    `json:"csrfToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

type CreateUserInput struct {
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	Password    string  `json:"password"`
	Role        string  `json:"role"`
	EmployeeID  *string `json:"employeeId"`
}

type UpdateUserInput struct {
	ExpectedVersion int     `json:"expectedVersion"`
	DisplayName     string  `json:"displayName"`
	Role            string  `json:"role"`
	EmployeeID      *string `json:"employeeId"`
	Status          string  `json:"status"`
}
