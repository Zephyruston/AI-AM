package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"aiam/internal/auth"
	"aiam/internal/eventstore"
)

type Service struct {
	db    *sql.DB
	store *eventstore.Store
}

func New(db *sql.DB, store *eventstore.Store) *Service {
	return &Service{db: db, store: store}
}

func requireAdmin(principal *auth.Principal) error {
	if principal == nil {
		return auth.ErrUnauthorized
	}
	if principal.Role != auth.RoleAdmin {
		return auth.ErrForbidden
	}
	return nil
}

func (s *Service) append(ctx context.Context, principal *auth.Principal, aggregateType, aggregateID, eventType string, expectedVersion int, payload any) error {
	var actor *string
	if principal != nil {
		actor = &principal.UserID
	}
	_, _, err := s.store.Append(ctx, eventstore.AppendRequest{
		AggregateType: aggregateType, AggregateID: aggregateID, EventType: eventType, ExpectedVersion: expectedVersion,
		ActorUserID: actor, IdempotencyKey: eventstore.CommandKey(ctx, aggregateType, aggregateID, eventType), Payload: payload,
	})
	return err
}

func (s *Service) ensureEmployee(ctx context.Context, employeeID string) error {
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM employees WHERE id = ?`, employeeID).Scan(&status); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("%w: employee not found", ErrValidation)
		}
		return err
	}
	if status != "active" {
		return fmt.Errorf("%w: employee is offboarded", ErrValidation)
	}
	return nil
}

func (s *Service) ensureEmployees(ctx context.Context, employeeIDs []string) error {
	for _, employeeID := range employeeIDs {
		if err := s.ensureEmployee(ctx, employeeID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ensureEmployeesExist(ctx context.Context, employeeIDs []string) error {
	for _, employeeID := range employeeIDs {
		var exists int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM employees WHERE id = ?`, employeeID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return fmt.Errorf("%w: employee not found", ErrValidation)
		}
	}
	return nil
}

func (s *Service) ensureDevice(ctx context.Context, deviceID string) error {
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM devices WHERE id = ?`, deviceID).Scan(&status); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("%w: device not found", ErrValidation)
		}
		return err
	}
	if status != "active" {
		return fmt.Errorf("%w: device is retired", ErrValidation)
	}
	return nil
}

func (s *Service) CreateEmployee(ctx context.Context, principal *auth.Principal, input CreateEmployeeInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	if strings.TrimSpace(input.FullName) == "" {
		return "", fmt.Errorf("%w: full name is required", ErrValidation)
	}
	hireDate, err := optionalDate(input.HireDate)
	if err != nil {
		return "", err
	}
	employeeID := eventstore.NewID(ctx, "employee")
	payload := employeeCreatedPayload{EmployeeID: employeeID, EmployeeNo: strings.TrimSpace(input.EmployeeNo), FullName: strings.TrimSpace(input.FullName), Department: strings.TrimSpace(input.Department), Position: strings.TrimSpace(input.Position), HireDate: hireDate, RoleTemplateID: input.RoleTemplateID, Notes: input.Notes}
	if err := s.append(ctx, principal, "employee", employeeID, "EmployeeCreated", 0, payload); err != nil {
		return "", err
	}
	return employeeID, nil
}

func (s *Service) UpdateEmployee(ctx context.Context, principal *auth.Principal, employeeID string, input UpdateEmployeeInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	employee, err := s.employeeByID(ctx, employeeID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != employee.Version {
		return fmt.Errorf("%w: employee version conflict", eventstore.ErrVersionConflict)
	}
	if strings.TrimSpace(input.FullName) == "" {
		return fmt.Errorf("%w: full name is required", ErrValidation)
	}
	hireDate, err := optionalDate(input.HireDate)
	if err != nil {
		return err
	}
	payload := employeeUpdatedPayload{EmployeeID: employeeID, EmployeeNo: strings.TrimSpace(input.EmployeeNo), FullName: strings.TrimSpace(input.FullName), Department: strings.TrimSpace(input.Department), Position: strings.TrimSpace(input.Position), HireDate: hireDate, RoleTemplateID: input.RoleTemplateID, Notes: input.Notes}
	return s.append(ctx, principal, "employee", employeeID, "EmployeeUpdated", employee.Version, payload)
}

func (s *Service) OffboardEmployee(ctx context.Context, principal *auth.Principal, employeeID string, input OffboardEmployeeInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	employee, err := s.employeeByID(ctx, employeeID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != employee.Version {
		return fmt.Errorf("%w: employee version conflict", eventstore.ErrVersionConflict)
	}
	leaveDate, err := optionalDate(input.LeaveDate)
	if err != nil {
		return err
	}
	payload := employeeOffboardedPayload{EmployeeID: employeeID, LeaveDate: leaveDate}
	return s.append(ctx, principal, "employee", employeeID, "EmployeeOffboarded", employee.Version, payload)
}

func (s *Service) CreateDevice(ctx context.Context, principal *auth.Principal, input CreateDeviceInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	if strings.TrimSpace(input.AssetTag) == "" {
		return "", fmt.Errorf("%w: asset tag is required", ErrValidation)
	}
	deviceID := eventstore.NewID(ctx, "device")
	payload := deviceCreatedPayload{DeviceID: deviceID, AssetTag: strings.TrimSpace(input.AssetTag), Hostname: strings.TrimSpace(input.Hostname), SerialNumber: strings.TrimSpace(input.SerialNumber), OSName: strings.TrimSpace(input.OSName), Notes: input.Notes}
	if err := s.append(ctx, principal, "device", deviceID, "DeviceCreated", 0, payload); err != nil {
		return "", err
	}
	return deviceID, nil
}

func (s *Service) AssignDevice(ctx context.Context, principal *auth.Principal, deviceID string, input AssignDeviceInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	device, err := s.deviceByID(ctx, deviceID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != device.Version {
		return fmt.Errorf("%w: device version conflict", eventstore.ErrVersionConflict)
	}
	if input.EmployeeID != nil {
		if err := s.ensureEmployee(ctx, *input.EmployeeID); err != nil {
			return err
		}
	}
	assignedAt := time.Now().Format("2006-01-02")
	payload := deviceAssignedPayload{DeviceID: deviceID, EmployeeID: input.EmployeeID, AssignedAt: &assignedAt}
	return s.append(ctx, principal, "device", deviceID, "DeviceAssigned", device.Version, payload)
}

func (s *Service) RetireDevice(ctx context.Context, principal *auth.Principal, deviceID string, expectedVersion int) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	device, err := s.deviceByID(ctx, deviceID)
	if err != nil {
		return err
	}
	if expectedVersion != device.Version {
		return fmt.Errorf("%w: device version conflict", eventstore.ErrVersionConflict)
	}
	retiredAt := time.Now().Format("2006-01-02")
	return s.append(ctx, principal, "device", deviceID, "DeviceRetired", device.Version, deviceRetiredPayload{DeviceID: deviceID, RetiredAt: &retiredAt})
}
