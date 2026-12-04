package workflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"aiam/internal/auth"
	"aiam/internal/eventstore"
)

func (s *Service) GenerateOnboarding(ctx context.Context, principal *auth.Principal, employeeID string, templateID *string) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	var status string
	var version int
	var employeeTemplate sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT status, version, role_template_id FROM employees WHERE id = ?`, employeeID).Scan(&status, &version, &employeeTemplate); err != nil {
		return err
	}
	if status != "active" {
		return fmt.Errorf("%w: employee is not active", auth.ErrValidation)
	}
	if templateID == nil && employeeTemplate.Valid {
		value := employeeTemplate.String
		templateID = &value
	}
	if templateID == nil {
		return nil
	}
	var active int
	if err := s.db.QueryRowContext(ctx, `SELECT is_active FROM role_templates WHERE id = ?`, *templateID).Scan(&active); err != nil {
		return fmt.Errorf("%w: role template not found", auth.ErrValidation)
	}
	if active != 1 {
		return fmt.Errorf("%w: role template is inactive", auth.ErrValidation)
	}
	var existing int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lifecycle_tasks WHERE employee_id = ? AND cycle = 'onboarding'`, employeeID).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	items, err := s.templateItems(ctx, *templateID)
	if err != nil {
		return err
	}
	dueDate, err := s.lifecycleDueDate(ctx)
	if err != nil {
		return err
	}
	tasks := make([]taskPayload, 0, len(items))
	for index, item := range items {
		accountID, err := s.findReusableAccount(ctx, item.Tool, item.PlanName)
		if err != nil {
			return err
		}
		instructions := item.Instructions
		if item.Strategy == "reuse_only" && accountID == nil {
			instructions += " 未找到可复用账号，请先采购或由管理员处理。"
		}
		tasks = append(tasks, taskPayload{ID: eventstore.NewID(ctx, fmt.Sprintf("task:%s:onboarding:%s:%d", employeeID, item.ID, index)), EmployeeID: employeeID, AccountID: accountID, Cycle: "onboarding", TaskType: "provision_account", Title: item.TaskTitle, Instructions: instructions, DueDate: dueDate})
	}
	if len(tasks) == 0 {
		return nil
	}
	return s.append(ctx, principal, "employee", employeeID, "LifecycleTasksGenerated", version, lifecycleTasksGeneratedPayload{EmployeeID: employeeID, Cycle: "onboarding", Tasks: tasks})
}

func (s *Service) GenerateOffboarding(ctx context.Context, principal *auth.Principal, employeeID string) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	var version int
	if err := s.db.QueryRowContext(ctx, `SELECT version FROM employees WHERE id = ?`, employeeID).Scan(&version); err != nil {
		return err
	}
	var existing int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM lifecycle_tasks WHERE employee_id = ? AND cycle = 'offboarding'`, employeeID).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	dueDate, err := s.lifecycleDueDate(ctx)
	if err != nil {
		return err
	}
	tasks := make([]taskPayload, 0)
	rows, err := s.db.QueryContext(ctx, `SELECT a.id, a.account_id, acc.tool, acc.plan_name FROM account_assignments a JOIN accounts acc ON acc.id = a.account_id
		WHERE a.employee_id = ? AND a.valid_to IS NULL ORDER BY a.id`, employeeID)
	if err != nil {
		return err
	}
	accountSet := make(map[string]struct{})
	for rows.Next() {
		var assignmentID, accountID, tool, plan string
		if err := rows.Scan(&assignmentID, &accountID, &tool, &plan); err != nil {
			_ = rows.Close()
			return err
		}
		accountSet[accountID] = struct{}{}
		tasks = append(tasks, taskPayload{ID: eventstore.NewID(ctx, "task:"+employeeID+":offboarding:revoke:"+assignmentID), EmployeeID: employeeID, AccountID: &accountID, Cycle: "offboarding", TaskType: "revoke_assignment", Title: "停用 " + tool + " 账号权限", Instructions: "在账号详情中撤销该员工的有效分配。" + plan, DueDate: dueDate})
	}
	_ = rows.Close()
	loginRows, err := s.db.QueryContext(ctx, `SELECT l.id, l.account_id, d.asset_tag FROM account_device_logins l JOIN devices d ON d.id = l.device_id
		WHERE l.employee_id = ? AND l.logged_out_at IS NULL ORDER BY l.id`, employeeID)
	if err != nil {
		return err
	}
	for loginRows.Next() {
		var loginID, accountID, assetTag string
		if err := loginRows.Scan(&loginID, &accountID, &assetTag); err != nil {
			_ = loginRows.Close()
			return err
		}
		accountSet[accountID] = struct{}{}
		tasks = append(tasks, taskPayload{ID: eventstore.NewID(ctx, "task:"+employeeID+":offboarding:close-login:"+loginID), EmployeeID: employeeID, AccountID: &accountID, Cycle: "offboarding", TaskType: "close_device_login", Title: "关闭 " + assetTag + " 上的登录", Instructions: "确认设备已退出共享账号，并在系统中关闭登录记录。", DueDate: dueDate})
	}
	_ = loginRows.Close()
	deviceRows, err := s.db.QueryContext(ctx, `SELECT id, asset_tag FROM devices WHERE assigned_employee_id = ? AND status = 'active' ORDER BY id`, employeeID)
	if err != nil {
		return err
	}
	for deviceRows.Next() {
		var deviceID, assetTag string
		if err := deviceRows.Scan(&deviceID, &assetTag); err != nil {
			_ = deviceRows.Close()
			return err
		}
		tasks = append(tasks, taskPayload{ID: eventstore.NewID(ctx, "task:"+employeeID+":offboarding:return-device:"+deviceID), EmployeeID: employeeID, Cycle: "offboarding", TaskType: "return_device", Title: "回收电脑 " + assetTag, Instructions: "收回设备并在系统中改派或退役。", DueDate: dueDate})
	}
	_ = deviceRows.Close()
	accountIDs := make([]string, 0, len(accountSet))
	for accountID := range accountSet {
		accountIDs = append(accountIDs, accountID)
	}
	sort.Strings(accountIDs)
	for _, accountID := range accountIDs {
		var otherUsers int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE account_id = ? AND valid_to IS NULL AND employee_id <> ?`, accountID, employeeID).Scan(&otherUsers); err != nil {
			return err
		}
		taskType := "decide_account_disposition"
		title := "确认账号是否停用或转移"
		instructions := "个人账号确认取消续费、转移或归档。"
		if otherUsers > 0 {
			taskType = "rotate_shared_credential"
			title = "修改共享账号密码"
			instructions = "该账号仍有其他使用人，请在厂商后台和密码管理器中完成改密，并更新凭据引用；不要在本系统填写密码。"
		}
		tasks = append(tasks, taskPayload{ID: eventstore.NewID(ctx, "task:"+employeeID+":offboarding:"+taskType+":"+accountID), EmployeeID: employeeID, AccountID: &accountID, Cycle: "offboarding", TaskType: taskType, Title: title, Instructions: instructions, DueDate: dueDate})
	}
	if len(tasks) == 0 {
		return nil
	}
	return s.append(ctx, principal, "employee", employeeID, "LifecycleTasksGenerated", version, lifecycleTasksGeneratedPayload{EmployeeID: employeeID, Cycle: "offboarding", Tasks: tasks})
}

func (s *Service) ListTasks(ctx context.Context, principal *auth.Principal, employeeID, cycle, status string) ([]LifecycleTask, error) {
	if principal == nil {
		return nil, auth.ErrUnauthorized
	}
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if principal.Role != auth.RoleAdmin {
		if principal.EmployeeID != nil {
			conditions = append(conditions, "(t.assignee_user_id = ? OR t.employee_id = ?)")
			args = append(args, principal.UserID, *principal.EmployeeID)
		} else {
			conditions = append(conditions, "t.assignee_user_id = ?")
			args = append(args, principal.UserID)
		}
	}
	if employeeID != "" {
		conditions = append(conditions, "t.employee_id = ?")
		args = append(args, employeeID)
	}
	if cycle != "" {
		conditions = append(conditions, "t.cycle = ?")
		args = append(args, cycle)
	}
	if status != "" {
		conditions = append(conditions, "t.status = ?")
		args = append(args, status)
	}
	query := `SELECT t.id, t.employee_id, e.full_name, t.account_id, t.cycle, t.task_type, t.title, t.instructions, t.assignee_user_id, COALESCE(u.display_name, ''), t.due_date, t.status, t.completion_note, t.completed_at, t.created_at, t.updated_at, t.version
		FROM lifecycle_tasks t JOIN employees e ON e.id = t.employee_id LEFT JOIN users u ON u.id = t.assignee_user_id`
	if len(conditions) > 0 {
		query += " WHERE " + joinConditions(conditions)
	}
	query += " ORDER BY CASE t.status WHEN 'open' THEN 0 WHEN 'in_progress' THEN 1 ELSE 2 END, t.due_date, t.created_at"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []LifecycleTask
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *Service) AssignTask(ctx context.Context, principal *auth.Principal, taskID string, input AssignTaskInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	task, err := s.taskByID(ctx, taskID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != task.Version {
		return fmt.Errorf("%w: task version conflict", eventstore.ErrVersionConflict)
	}
	if input.AssigneeUserID != nil {
		var active int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ? AND status = 'active'`, *input.AssigneeUserID).Scan(&active); err != nil {
			return err
		}
		if active == 0 {
			return fmt.Errorf("%w: assignee not found", auth.ErrValidation)
		}
	}
	eventVersion, err := s.aggregateVersion(ctx, nil, "task", taskID)
	if err != nil {
		return err
	}
	return s.append(ctx, principal, "task", taskID, "TaskAssigned", eventVersion, taskAssignedPayload{TaskID: taskID, AssigneeUserID: input.AssigneeUserID})
}

func (s *Service) UpdateTaskStatus(ctx context.Context, principal *auth.Principal, taskID string, input UpdateTaskInput) error {
	if principal == nil {
		return auth.ErrUnauthorized
	}
	task, err := s.taskByID(ctx, taskID)
	if err != nil {
		return err
	}
	if principal.Role != auth.RoleAdmin {
		allowed := task.AssigneeUserID != nil && *task.AssigneeUserID == principal.UserID
		if principal.EmployeeID != nil && task.EmployeeID == *principal.EmployeeID {
			allowed = true
		}
		if !allowed {
			return auth.ErrForbidden
		}
	}
	if input.ExpectedVersion != task.Version {
		return fmt.Errorf("%w: task version conflict", eventstore.ErrVersionConflict)
	}
	if input.Status != "open" && input.Status != "in_progress" && input.Status != "completed" && input.Status != "cancelled" {
		return fmt.Errorf("%w: invalid task status", auth.ErrValidation)
	}
	var completedAt *time.Time
	if input.Status == "completed" {
		now := time.Now().UTC()
		completedAt = &now
	}
	eventVersion, err := s.aggregateVersion(ctx, nil, "task", taskID)
	if err != nil {
		return err
	}
	return s.append(ctx, principal, "task", taskID, "TaskStatusChanged", eventVersion, taskStatusChangedPayload{TaskID: taskID, Status: input.Status, CompletionNote: input.CompletionNote, CompletedAt: completedAt})
}

func (s *Service) taskByID(ctx context.Context, taskID string) (LifecycleTask, error) {
	row := s.db.QueryRowContext(ctx, `SELECT t.id, t.employee_id, e.full_name, t.account_id, t.cycle, t.task_type, t.title, t.instructions, t.assignee_user_id, COALESCE(u.display_name, ''), t.due_date, t.status, t.completion_note, t.completed_at, t.created_at, t.updated_at, t.version
		FROM lifecycle_tasks t JOIN employees e ON e.id = t.employee_id LEFT JOIN users u ON u.id = t.assignee_user_id WHERE t.id = ?`, taskID)
	task, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return LifecycleTask{}, auth.ErrNotFound
	}
	return task, err
}

func scanTask(row scanner) (LifecycleTask, error) {
	var task LifecycleTask
	var accountID, assigneeUserID, assigneeName, dueDate, completionNote, completedAt sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&task.ID, &task.EmployeeID, &task.EmployeeName, &accountID, &task.Cycle, &task.TaskType, &task.Title, &task.Instructions, &assigneeUserID, &assigneeName, &dueDate, &task.Status, &completionNote, &completedAt, &createdAt, &updatedAt, &task.Version); err != nil {
		return LifecycleTask{}, err
	}
	task.AccountID = stringPtr(accountID)
	task.AssigneeUserID = stringPtr(assigneeUserID)
	task.AssigneeName = assigneeName.String
	task.DueDate = stringPtr(dueDate)
	task.CompletionNote = completionNote.String
	if completedAt.Valid {
		value := parseTime(completedAt.String)
		task.CompletedAt = &value
	}
	task.CreatedAt = parseTime(createdAt)
	task.UpdatedAt = parseTime(updatedAt)
	return task, nil
}

func (s *Service) findReusableAccount(ctx context.Context, tool, plan string) (*string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM accounts WHERE tool = ? AND plan_name = ? AND status = 'active' ORDER BY created_at LIMIT 1`, tool, plan).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &id, err
}

func (s *Service) templateItems(ctx context.Context, templateID string) ([]roleTemplateItemPayload, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, tool, plan_name, strategy, task_title, instructions, sort_order FROM role_template_items WHERE template_id = ? ORDER BY sort_order, id`, templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []roleTemplateItemPayload
	for rows.Next() {
		var item roleTemplateItemPayload
		if err := rows.Scan(&item.ID, &item.Tool, &item.PlanName, &item.Strategy, &item.TaskTitle, &item.Instructions, &item.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func parseTime(value string) time.Time {
	parsed, _ := time.Parse(time.RFC3339Nano, value)
	return parsed
}

func joinConditions(conditions []string) string {
	result := conditions[0]
	for _, condition := range conditions[1:] {
		result += " AND " + condition
	}
	return result
}
