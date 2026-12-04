package transfer

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/eventstore"
	"aiam/internal/workflow"
	"github.com/google/uuid"
)

type Service struct {
	db       *sql.DB
	catalog  *catalog.Service
	workflow *workflow.Service
}

func New(db *sql.DB, catalogService *catalog.Service, workflowService *workflow.Service) *Service {
	return &Service{db: db, catalog: catalogService, workflow: workflowService}
}

type ImportResult struct {
	Resource string        `json:"resource"`
	Imported int           `json:"imported"`
	Errors   []ImportError `json:"errors"`
}

type ImportError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

func (s *Service) ImportCSV(ctx context.Context, principal *auth.Principal, resource string, reader io.Reader) (ImportResult, error) {
	if principal == nil || principal.Role != auth.RoleAdmin {
		return ImportResult{}, auth.ErrForbidden
	}
	if !supportedResource(resource) {
		return ImportResult{}, fmt.Errorf("%w: unsupported import resource", auth.ErrValidation)
	}
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	headers, err := csvReader.Read()
	if err != nil {
		return ImportResult{}, fmt.Errorf("%w: read CSV header", auth.ErrValidation)
	}
	headerIndex := make(map[string]int, len(headers))
	for index, header := range headers {
		headerIndex[strings.TrimSpace(header)] = index
	}
	result := ImportResult{Resource: resource, Errors: []ImportError{}}
	parentKey := eventstore.IdempotencyKeyFromContext(ctx)
	if parentKey == "" {
		parentKey = "import:" + uuid.NewString()
	}
	for rowNumber := 2; ; rowNumber++ {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, ImportError{Row: rowNumber, Message: err.Error()})
			continue
		}
		rowCtx := eventstore.WithIdempotencyKey(ctx, parentKey+":"+resource+":row:"+strconv.Itoa(rowNumber))
		if err := s.importRow(rowCtx, principal, resource, headerIndex, record); err != nil {
			result.Errors = append(result.Errors, ImportError{Row: rowNumber, Message: err.Error()})
			continue
		}
		result.Imported++
	}
	return result, nil
}

func (s *Service) importRow(ctx context.Context, principal *auth.Principal, resource string, headers map[string]int, record []string) error {
	value := func(name string) string {
		index, ok := headers[name]
		if !ok || index >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[index])
	}
	optional := func(name string) *string {
		if value(name) == "" {
			return nil
		}
		result := value(name)
		return &result
	}
	switch resource {
	case "employees":
		_, err := s.catalog.CreateEmployee(ctx, principal, catalog.CreateEmployeeInput{EmployeeNo: value("employeeNo"), FullName: value("fullName"), Department: value("department"), Position: value("position"), HireDate: optional("hireDate"), RoleTemplateID: optional("roleTemplateId"), Notes: value("notes")})
		return err
	case "devices":
		_, err := s.catalog.CreateDevice(ctx, principal, catalog.CreateDeviceInput{AssetTag: value("assetTag"), Hostname: value("hostname"), SerialNumber: value("serialNumber"), OSName: value("osName"), Notes: value("notes")})
		return err
	case "accounts":
		budget, err := strconv.ParseInt(value("budgetMonthlyFen"), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: budgetMonthlyFen must be an integer", auth.ErrValidation)
		}
		cycle := value("billingCycle")
		if cycle == "" {
			cycle = "monthly"
		}
		_, err = s.catalog.CreateAccount(ctx, principal, catalog.CreateAccountInput{Tool: value("tool"), PlanName: value("planName"), AccountIdentifier: value("accountIdentifier"), OwnerEmployeeID: optional("ownerEmployeeId"), PayerEmployeeID: optional("payerEmployeeId"), BillingCycle: cycle, BudgetMonthlyFen: budget, StartDate: optional("startDate"), RenewalDate: optional("renewalDate"), CredentialRef: value("credentialRef"), Notes: value("notes")})
		return err
	case "payments":
		amount, err := strconv.ParseInt(value("amountFen"), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: amountFen must be an integer", auth.ErrValidation)
		}
		_, err = s.catalog.RecordPayment(ctx, principal, catalog.RecordPaymentInput{AccountID: value("accountId"), AmountFen: amount, PaidOn: value("paidOn"), ServiceStart: optional("serviceStart"), ServiceEnd: optional("serviceEnd"), Note: value("note"), ReceiptRef: value("receiptRef")})
		return err
	default:
		return fmt.Errorf("%w: unsupported import resource", auth.ErrValidation)
	}
}

func supportedResource(resource string) bool {
	switch resource {
	case "employees", "devices", "accounts", "payments":
		return true
	default:
		return false
	}
}

func (s *Service) ExportCSV(ctx context.Context, resource string) (string, []byte, error) {
	if !supportedResource(resource) && resource != "tasks" && resource != "audit" {
		return "", nil, fmt.Errorf("%w: unsupported export resource", auth.ErrValidation)
	}
	var buffer strings.Builder
	writer := csv.NewWriter(&buffer)
	var err error
	switch resource {
	case "employees":
		err = s.exportEmployees(ctx, writer)
	case "devices":
		err = s.exportDevices(ctx, writer)
	case "accounts":
		err = s.exportAccounts(ctx, writer)
	case "payments":
		err = s.exportPayments(ctx, writer)
	case "tasks":
		err = s.exportTasks(ctx, writer)
	case "audit":
		err = s.exportAudit(ctx, writer)
	}
	writer.Flush()
	if err != nil {
		return "", nil, err
	}
	return "aiam-" + resource + "-" + time.Now().Format("20060102") + ".csv", []byte(buffer.String()), writer.Error()
}

func (s *Service) exportEmployees(ctx context.Context, writer *csv.Writer) error {
	items, err := s.catalog.ListEmployees(ctx)
	if err != nil {
		return err
	}
	writer.Write([]string{"id", "employeeNo", "fullName", "department", "position", "status", "hireDate", "leaveDate", "roleTemplateId", "notes"})
	for _, item := range items {
		writer.Write([]string{item.ID, item.EmployeeNo, item.FullName, item.Department, item.Position, item.Status, deref(item.HireDate), deref(item.LeaveDate), deref(item.RoleTemplateID), item.Notes})
	}
	return nil
}

func (s *Service) exportDevices(ctx context.Context, writer *csv.Writer) error {
	items, err := s.catalog.ListDevices(ctx)
	if err != nil {
		return err
	}
	writer.Write([]string{"id", "assetTag", "hostname", "serialNumber", "osName", "status", "assignedEmployeeId", "notes"})
	for _, item := range items {
		writer.Write([]string{item.ID, item.AssetTag, item.Hostname, item.SerialNumber, item.OSName, item.Status, deref(item.AssignedEmployeeID), item.Notes})
	}
	return nil
}

func (s *Service) exportAccounts(ctx context.Context, writer *csv.Writer) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, tool, plan_name, account_identifier, owner_employee_id, payer_employee_id, billing_cycle, budget_monthly_fen, start_date, renewal_date, status, notes FROM accounts ORDER BY tool, account_identifier`)
	if err != nil {
		return err
	}
	defer rows.Close()
	writer.Write([]string{"id", "tool", "planName", "accountIdentifier", "ownerEmployeeId", "payerEmployeeId", "billingCycle", "budgetMonthlyFen", "startDate", "renewalDate", "status", "notes"})
	for rows.Next() {
		var id, tool, plan, identifier, cycle, status, notes string
		var owner, payer, start, renewal sql.NullString
		var budget int64
		if err := rows.Scan(&id, &tool, &plan, &identifier, &owner, &payer, &cycle, &budget, &start, &renewal, &status, &notes); err != nil {
			return err
		}
		writer.Write([]string{id, tool, plan, identifier, owner.String, payer.String, cycle, strconv.FormatInt(budget, 10), start.String, renewal.String, status, notes})
	}
	return rows.Err()
}

func (s *Service) exportPayments(ctx context.Context, writer *csv.Writer) error {
	items, err := s.catalog.ListPayments(ctx, "")
	if err != nil {
		return err
	}
	writer.Write([]string{"id", "accountId", "amountFen", "paidOn", "serviceStart", "serviceEnd", "status", "note", "receiptRef"})
	for _, item := range items {
		writer.Write([]string{item.ID, item.AccountID, strconv.FormatInt(item.AmountFen, 10), item.PaidOn, deref(item.ServiceStart), deref(item.ServiceEnd), item.Status, item.Note, item.ReceiptRef})
	}
	return nil
}

func (s *Service) exportTasks(ctx context.Context, writer *csv.Writer) error {
	items, err := s.workflow.ListTasks(ctx, &auth.Principal{Role: auth.RoleAdmin}, "", "", "")
	if err != nil {
		return err
	}
	writer.Write([]string{"id", "employeeId", "employeeName", "accountId", "cycle", "taskType", "title", "assigneeUserId", "dueDate", "status", "completionNote"})
	for _, item := range items {
		writer.Write([]string{item.ID, item.EmployeeID, item.EmployeeName, deref(item.AccountID), item.Cycle, item.TaskType, item.Title, deref(item.AssigneeUserID), deref(item.DueDate), item.Status, item.CompletionNote})
	}
	return nil
}

func (s *Service) exportAudit(ctx context.Context, writer *csv.Writer) error {
	rows, err := s.db.QueryContext(ctx, `SELECT seq, event_id, aggregate_type, aggregate_id, aggregate_version, event_type, actor_user_id, occurred_at, payload_json, event_hash FROM domain_events ORDER BY seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	writer.Write([]string{"seq", "eventId", "aggregateType", "aggregateId", "aggregateVersion", "eventType", "actorUserId", "occurredAt", "payload", "eventHash"})
	for rows.Next() {
		var seq, version int
		var eventID, aggregateType, aggregateID, eventType, occurredAt, payload, eventHash string
		var actor sql.NullString
		if err := rows.Scan(&seq, &eventID, &aggregateType, &aggregateID, &version, &eventType, &actor, &occurredAt, &payload, &eventHash); err != nil {
			return err
		}
		writer.Write([]string{strconv.Itoa(seq), eventID, aggregateType, aggregateID, strconv.Itoa(version), eventType, actor.String, occurredAt, payload, eventHash})
	}
	return rows.Err()
}

func (s *Service) ExportBackupJSON(ctx context.Context) ([]byte, error) {
	backup := struct {
		SchemaVersion int                      `json:"schemaVersion"`
		ExportedAt    time.Time                `json:"exportedAt"`
		Employees     []catalog.Employee       `json:"employees"`
		Devices       []catalog.Device         `json:"devices"`
		Accounts      []catalog.Account        `json:"accounts"`
		Assignments   []catalog.Assignment     `json:"assignments"`
		DeviceLogins  []catalog.DeviceLogin    `json:"deviceLogins"`
		Payments      []catalog.Payment        `json:"payments"`
		RoleTemplates []workflow.RoleTemplate  `json:"roleTemplates"`
		Tasks         []workflow.LifecycleTask `json:"tasks"`
		Audit         []json.RawMessage        `json:"audit"`
	}{SchemaVersion: 1, ExportedAt: time.Now().UTC()}
	var err error
	backup.Employees, err = s.catalog.ListEmployees(ctx)
	if err != nil {
		return nil, err
	}
	backup.Devices, err = s.catalog.ListDevices(ctx)
	if err != nil {
		return nil, err
	}
	backup.Accounts, err = s.catalog.ListAccounts(ctx, &auth.Principal{Role: auth.RoleAdmin}, "", "", "")
	if err != nil {
		return nil, err
	}
	admin := &auth.Principal{Role: auth.RoleAdmin}
	for index := range backup.Accounts {
		backup.Accounts[index].CredentialRef = ""
		detail, err := s.catalog.GetAccountDetail(ctx, admin, backup.Accounts[index].ID)
		if err != nil {
			return nil, err
		}
		backup.Assignments = append(backup.Assignments, detail.Assignments...)
		backup.DeviceLogins = append(backup.DeviceLogins, detail.DeviceLogins...)
	}
	backup.RoleTemplates, err = s.workflow.ListRoleTemplates(ctx)
	if err != nil {
		return nil, err
	}
	backup.Payments, err = s.catalog.ListPayments(ctx, "")
	if err != nil {
		return nil, err
	}
	backup.Tasks, err = s.workflow.ListTasks(ctx, &auth.Principal{Role: auth.RoleAdmin}, "", "", "")
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT payload_json FROM domain_events ORDER BY seq`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			_ = rows.Close()
			return nil, err
		}
		backup.Audit = append(backup.Audit, json.RawMessage(payload))
	}
	_ = rows.Close()
	return json.MarshalIndent(backup, "", "  ")
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
