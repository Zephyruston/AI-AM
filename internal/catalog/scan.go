package catalog

import (
	"database/sql"
	"time"
)

type scanner interface {
	Scan(dest ...any) error
}

func parseTime(value string) time.Time {
	parsed, _ := time.Parse(time.RFC3339Nano, value)
	return parsed
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func scanEmployee(row scanner) (Employee, error) {
	var employee Employee
	var employeeNo, department, position, hireDate, leaveDate, userID, roleTemplateID, notes sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&employee.ID, &employeeNo, &employee.FullName, &department, &position, &employee.Status, &hireDate, &leaveDate, &userID, &roleTemplateID, &notes, &createdAt, &updatedAt, &employee.Version); err != nil {
		return Employee{}, err
	}
	employee.EmployeeNo = employeeNo.String
	employee.Department = department.String
	employee.Position = position.String
	employee.HireDate = stringPtr(hireDate)
	employee.LeaveDate = stringPtr(leaveDate)
	employee.UserID = stringPtr(userID)
	employee.RoleTemplateID = stringPtr(roleTemplateID)
	employee.Notes = notes.String
	employee.CreatedAt = parseTime(createdAt)
	employee.UpdatedAt = parseTime(updatedAt)
	return employee, nil
}

func scanDevice(row scanner) (Device, error) {
	var device Device
	var hostname, serialNumber, osName, assignedEmployeeID, assignedAt, retiredAt, notes sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&device.ID, &device.AssetTag, &hostname, &serialNumber, &osName, &device.Status, &assignedEmployeeID, &assignedAt, &retiredAt, &notes, &createdAt, &updatedAt, &device.Version); err != nil {
		return Device{}, err
	}
	device.Hostname = hostname.String
	device.SerialNumber = serialNumber.String
	device.OSName = osName.String
	device.AssignedEmployeeID = stringPtr(assignedEmployeeID)
	device.AssignedAt = stringPtr(assignedAt)
	device.RetiredAt = stringPtr(retiredAt)
	device.Notes = notes.String
	device.CreatedAt = parseTime(createdAt)
	device.UpdatedAt = parseTime(updatedAt)
	return device, nil
}

func scanAccount(row scanner) (Account, error) {
	var account Account
	var planName, ownerEmployeeID, payerEmployeeID, startDate, renewalDate, credentialRef, lastUsage, notes, archivedAt sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&account.ID, &account.Tool, &planName, &account.AccountIdentifier, &ownerEmployeeID, &payerEmployeeID, &account.BillingCycle, &account.BudgetMonthlyFen, &startDate, &renewalDate, &account.Status, &credentialRef, &lastUsage, &notes, &createdAt, &updatedAt, &archivedAt, &account.Version); err != nil {
		return Account{}, err
	}
	account.PlanName = planName.String
	account.OwnerEmployeeID = stringPtr(ownerEmployeeID)
	account.PayerEmployeeID = stringPtr(payerEmployeeID)
	account.StartDate = stringPtr(startDate)
	account.RenewalDate = stringPtr(renewalDate)
	account.CredentialRef = credentialRef.String
	account.LastUsageConfirmedAt = stringPtr(lastUsage)
	account.Notes = notes.String
	account.CreatedAt = parseTime(createdAt)
	account.UpdatedAt = parseTime(updatedAt)
	account.ArchivedAt = stringPtr(archivedAt)
	return account, nil
}

func scanAssignment(row scanner) (Assignment, error) {
	var assignment Assignment
	var validTo, note sql.NullString
	var createdAt string
	if err := row.Scan(&assignment.ID, &assignment.AccountID, &assignment.EmployeeID, &assignment.EmployeeName, &assignment.ValidFrom, &validTo, &note, &createdAt, &assignment.Version); err != nil {
		return Assignment{}, err
	}
	assignment.ValidTo = stringPtr(validTo)
	assignment.Note = note.String
	assignment.CreatedAt = parseTime(createdAt)
	return assignment, nil
}

func scanDeviceLogin(row scanner) (DeviceLogin, error) {
	var login DeviceLogin
	var hostname, loggedOutAt, lastSeenAt, note sql.NullString
	var createdAt string
	if err := row.Scan(&login.ID, &login.AccountID, &login.DeviceID, &login.AssetTag, &hostname, &login.EmployeeID, &login.EmployeeName, &login.LoggedInAt, &loggedOutAt, &lastSeenAt, &note, &createdAt, &login.Version); err != nil {
		return DeviceLogin{}, err
	}
	login.Hostname = hostname.String
	login.LoggedOutAt = stringPtr(loggedOutAt)
	login.LastSeenAt = stringPtr(lastSeenAt)
	login.Note = note.String
	login.CreatedAt = parseTime(createdAt)
	return login, nil
}

func scanPayment(row scanner) (Payment, error) {
	var payment Payment
	var tool, serviceStart, serviceEnd, note, receiptRef sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&payment.ID, &payment.AccountID, &tool, &payment.AmountFen, &payment.PaidOn, &serviceStart, &serviceEnd, &payment.Status, &note, &receiptRef, &createdAt, &updatedAt, &payment.Version); err != nil {
		return Payment{}, err
	}
	payment.Tool = tool.String
	payment.ServiceStart = stringPtr(serviceStart)
	payment.ServiceEnd = stringPtr(serviceEnd)
	payment.Note = note.String
	payment.ReceiptRef = receiptRef.String
	payment.CreatedAt = parseTime(createdAt)
	payment.UpdatedAt = parseTime(updatedAt)
	return payment, nil
}
