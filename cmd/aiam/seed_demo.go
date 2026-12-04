package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"aiam/internal/app"
	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/config"
	"aiam/internal/eventstore"
	"aiam/internal/platform/database"
	"aiam/internal/workflow"
)

const demoSeedNamespace = "aiam-demo-v1"

func seedDemoCommand(args []string) error {
	flags := flag.NewFlagSet("seed-demo", flag.ContinueOnError)
	reset := flags.Bool("reset", false, "back up and rebuild the demo database")
	resetIncompatible := flags.Bool("reset-incompatible", false, "back up and rebuild a demo database with an incompatible schema")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("seed-demo does not accept positional arguments")
	}
	if *reset && *resetIncompatible {
		return fmt.Errorf("--reset and --reset-incompatible cannot be used together")
	}
	if *reset {
		if _, err := resetDemoDB(config.Load().DBPath); err != nil {
			return err
		}
	} else if *resetIncompatible {
		if _, err := resetIncompatibleDemoDB(config.Load().DBPath); err != nil {
			return err
		}
	}
	return withApp(func(a *app.App) error {
		return seedDemoApp(contextBackground(), a)
	})
}

func resetIncompatibleDemoDB(path string) (bool, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	db, err := database.Open(path)
	if err != nil {
		return false, err
	}
	var schema string
	err = db.QueryRowContext(contextBackground(), `SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'accounts'`).Scan(&schema)
	closeErr := db.Close()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, closeErr
		}
		return false, err
	}
	if closeErr != nil {
		return false, closeErr
	}
	if !strings.Contains(schema, "billing_cycle") || strings.Contains(schema, "quarterly") {
		return false, nil
	}

	return resetDemoDB(path)
}

func resetDemoDB(path string) (bool, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	backupPath := path + ".before-demo-reset-" + time.Now().Format("20060102-150405.000000000")
	if err := os.Rename(path, backupPath); err != nil {
		return false, fmt.Errorf("preserve demo database: %w", err)
	}
	rollback := func() {
		for _, extension := range []string{"-wal", "-shm"} {
			if _, err := os.Stat(backupPath + extension); err == nil {
				_ = os.Rename(backupPath+extension, path+extension)
			}
		}
		_ = os.Rename(backupPath, path)
	}
	for _, extension := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(path + extension); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			rollback()
			return false, err
		}
		if err := os.Rename(path+extension, backupPath+extension); err != nil {
			rollback()
			return false, fmt.Errorf("preserve demo database sidecar: %w", err)
		}
	}
	log.Printf("demo database preserved at %s; rebuilding", backupPath)
	return true, nil
}

func seedDemoApp(ctx context.Context, a *app.App) error {
	password := os.Getenv("AIAM_DEMO_PASSWORD")
	if password != "" && len(password) < 10 {
		return fmt.Errorf("AIAM_DEMO_PASSWORD must be at least 10 characters")
	}
	admin, err := ensureDemoAdmin(ctx, a, password)
	if err != nil {
		return err
	}
	engineerTemplate, productTemplate, err := seedDemoRoleTemplates(ctx, a, admin)
	if err != nil {
		return err
	}
	employees, err := seedDemoEmployees(ctx, a, admin, engineerTemplate, productTemplate)
	if err != nil {
		return err
	}
	if password != "" {
		if err := seedDemoUsers(ctx, a, admin, password, employees); err != nil {
			return err
		}
	}
	devices, err := seedDemoDevices(ctx, a, admin, employees)
	if err != nil {
		return err
	}
	accounts, err := seedDemoAccounts(ctx, a, admin, employees)
	if err != nil {
		return err
	}
	if err := seedDemoAssignments(ctx, a, admin, employees, accounts); err != nil {
		return err
	}
	if err := seedDemoDeviceLogins(ctx, a, admin, employees, accounts, devices); err != nil {
		return err
	}
	if err := seedDemoPayments(ctx, a, admin, employees, accounts); err != nil {
		return err
	}
	if err := seedDemoAccountMaintenance(ctx, a, admin, employees, accounts); err != nil {
		return err
	}
	if err := seedDemoLifecycle(ctx, a, admin, employees, accounts); err != nil {
		return err
	}
	if err := a.Workflow.RunRules(contextBackground()); err != nil {
		return fmt.Errorf("run demo rules: %w", err)
	}
	if err := seedDemoNotificationState(ctx, a, admin); err != nil {
		return err
	}
	eventCount, err := a.Store.Verify(ctx)
	if err != nil {
		return fmt.Errorf("verify demo audit: %w", err)
	}
	counts, err := loadDemoCounts(ctx, a)
	if err != nil {
		return err
	}
	log.Printf("demo data ready: employees=%d devices=%d accounts=%d payments=%d tasks=%d notifications=%d audit_events=%d", counts.employees, counts.devices, counts.accounts, counts.payments, counts.tasks, counts.notifications, eventCount)
	return nil
}

func demoContext(ctx context.Context, key string) context.Context {
	return eventstore.WithIdempotencyKey(ctx, demoSeedNamespace+":"+key)
}

func ensureDemoAdmin(ctx context.Context, a *app.App, password string) (auth.Principal, error) {
	const query = `SELECT id, username, display_name FROM users WHERE role = 'admin' ORDER BY created_at LIMIT 1`
	var principal auth.Principal
	err := a.DB.QueryRowContext(ctx, query).Scan(&principal.UserID, &principal.Username, &principal.DisplayName)
	if err == nil {
		principal.Role = auth.RoleAdmin
		return principal, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return auth.Principal{}, err
	}
	if password == "" {
		return auth.Principal{}, fmt.Errorf("database has no administrator; set AIAM_DEMO_PASSWORD to bootstrap the demo admin")
	}
	if err := a.Auth.BootstrapAdmin(demoContext(ctx, "bootstrap-admin"), "admin", "演示管理员", password); err != nil {
		return auth.Principal{}, fmt.Errorf("bootstrap demo admin: %w", err)
	}
	if err := a.DB.QueryRowContext(ctx, query).Scan(&principal.UserID, &principal.Username, &principal.DisplayName); err != nil {
		return auth.Principal{}, err
	}
	principal.Role = auth.RoleAdmin
	return principal, nil
}

func seedDemoRoleTemplates(ctx context.Context, a *app.App, admin auth.Principal) (string, string, error) {
	engineerID, err := ensureDemoRoleTemplate(ctx, a, admin, "engineer", "研发工程师", "研发岗位默认开通的 AI 工具", []workflow.RoleTemplateItemInput{
		{Tool: "ChatGPT", PlanName: "Team", Strategy: "reuse_only", TaskTitle: "开通 ChatGPT Team", Instructions: "优先分配团队共享账号，并登记本人电脑登录。", SortOrder: 10},
		{Tool: "Claude", PlanName: "Pro", Strategy: "create_new", TaskTitle: "开通 Claude Pro", Instructions: "为研发同学开通个人账号，费用归属到本人。", SortOrder: 20},
		{Tool: "Codex", PlanName: "Pro", Strategy: "reuse_or_create", TaskTitle: "开通 Codex Pro", Instructions: "优先复用团队账号；没有可用账号时再申请新购。", SortOrder: 30},
		{Tool: "GitHub Copilot", PlanName: "Business", Strategy: "reuse_only", TaskTitle: "开通 GitHub Copilot Business", Instructions: "分配研发季付账号，并在本人电脑上登记登录。", SortOrder: 40},
	})
	if err != nil {
		return "", "", err
	}
	productID, err := ensureDemoRoleTemplate(ctx, a, admin, "product", "产品经理", "产品岗位默认开通的 AI 工具", []workflow.RoleTemplateItemInput{
		{Tool: "ChatGPT", PlanName: "Team", Strategy: "reuse_only", TaskTitle: "开通 ChatGPT Team", Instructions: "分配团队共享账号，无需单独采购。", SortOrder: 10},
		{Tool: "Claude", PlanName: "Pro", Strategy: "reuse_or_create", TaskTitle: "开通 Claude Pro", Instructions: "确认现有账号可复用后再开通。", SortOrder: 20},
	})
	return engineerID, productID, err
}

func ensureDemoRoleTemplate(ctx context.Context, a *app.App, admin auth.Principal, key, name, description string, items []workflow.RoleTemplateItemInput) (string, error) {
	var id string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM role_templates WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	return a.Workflow.CreateRoleTemplate(demoContext(ctx, "role-template:"+key), &admin, workflow.CreateRoleTemplateInput{Name: name, Description: description, Items: items})
}

func seedDemoEmployees(ctx context.Context, a *app.App, admin auth.Principal, engineerTemplate, productTemplate string) (map[string]string, error) {
	employees := make(map[string]string)
	specs := []struct {
		key, no, name, department, position, template string
		hireOffset                                    int
	}{
		{key: "chen", no: "DEMO-001", name: "陈宇", department: "研发部", position: "高级研发工程师", template: engineerTemplate, hireOffset: -420},
		{key: "lin", no: "DEMO-002", name: "林晓", department: "产品部", position: "产品经理", template: productTemplate, hireOffset: -300},
		{key: "wang", no: "DEMO-003", name: "王敏", department: "财务部", position: "财务专员", template: "", hireOffset: -600},
		{key: "zhao", no: "DEMO-004", name: "赵磊", department: "研发部", position: "前研发工程师", template: engineerTemplate, hireOffset: -500},
		{key: "zhou", no: "DEMO-005", name: "周婷", department: "设计部", position: "产品设计师", template: productTemplate, hireOffset: -3},
	}
	for _, spec := range specs {
		id, err := ensureDemoEmployee(ctx, a, admin, spec.key, catalog.CreateEmployeeInput{
			EmployeeNo: spec.no, FullName: spec.name, Department: spec.department, Position: spec.position,
			HireDate: stringPointer(demoDate(spec.hireOffset)), RoleTemplateID: optionalStringPointer(spec.template),
			Notes: "一键演示数据，可安全删除整个演示数据库后重新生成。",
		})
		if err != nil {
			return nil, err
		}
		employees[spec.key] = id
	}
	return employees, nil
}

func ensureDemoEmployee(ctx context.Context, a *app.App, admin auth.Principal, key string, input catalog.CreateEmployeeInput) (string, error) {
	var id string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM employees WHERE employee_no = ?`, input.EmployeeNo).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	return a.Catalog.CreateEmployee(demoContext(ctx, "employee:"+key), &admin, input)
}

func seedDemoUsers(ctx context.Context, a *app.App, admin auth.Principal, password string, employees map[string]string) error {
	specs := []struct{ key, username, displayName string }{
		{key: "chen", username: "demo_chen", displayName: "陈宇（演示员工）"},
		{key: "lin", username: "demo_lin", displayName: "林晓（演示员工）"},
		{key: "wang", username: "demo_wang", displayName: "王敏（演示员工）"},
		{key: "zhou", username: "demo_zhou", displayName: "周婷（演示员工）"},
	}
	for _, spec := range specs {
		if err := ensureDemoUser(ctx, a, admin, spec.key, spec.username, spec.displayName, password, employees[spec.key]); err != nil {
			return err
		}
	}
	return nil
}

func ensureDemoUser(ctx context.Context, a *app.App, admin auth.Principal, key, username, displayName, password, employeeID string) error {
	var id string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ?`, username).Scan(&id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = a.Auth.CreateUser(demoContext(ctx, "user:"+key), &admin, auth.CreateUserInput{
		Username: username, DisplayName: displayName, Password: password, Role: auth.RoleEmployee, EmployeeID: &employeeID,
	})
	return err
}

func seedDemoDevices(ctx context.Context, a *app.App, admin auth.Principal, employees map[string]string) (map[string]string, error) {
	devices := make(map[string]string)
	specs := []struct {
		key, assetTag, hostname, serialNumber, osName, employeeKey string
		retire                                                     bool
	}{
		{key: "chen", assetTag: "DEMO-MAC-01", hostname: "chen-macbook", serialNumber: "DEMO-SN-001", osName: "macOS", employeeKey: "chen"},
		{key: "lin", assetTag: "DEMO-MAC-02", hostname: "lin-macbook", serialNumber: "DEMO-SN-002", osName: "macOS", employeeKey: "lin"},
		{key: "zhao", assetTag: "DEMO-WIN-01", hostname: "zhao-laptop", serialNumber: "DEMO-SN-003", osName: "Windows 11", employeeKey: "zhao"},
		{key: "zhou", assetTag: "DEMO-MAC-04", hostname: "zhou-macbook", serialNumber: "DEMO-SN-004", osName: "macOS", employeeKey: "zhou"},
		{key: "spare", assetTag: "DEMO-MAC-03", hostname: "it-spare", serialNumber: "DEMO-SN-005", osName: "macOS"},
		{key: "old", assetTag: "DEMO-OLD-01", hostname: "legacy-desktop", serialNumber: "DEMO-SN-006", osName: "Ubuntu 22.04", retire: true},
	}
	for _, spec := range specs {
		id, err := ensureDemoDevice(ctx, a, admin, spec.key, catalog.CreateDeviceInput{
			AssetTag: spec.assetTag, Hostname: spec.hostname, SerialNumber: spec.serialNumber, OSName: spec.osName,
			Notes: "演示设备；序列号仅用于界面展示。",
		})
		if err != nil {
			return nil, err
		}
		devices[spec.key] = id
		device, err := a.Catalog.GetDevice(ctx, id)
		if err != nil {
			return nil, err
		}
		if spec.employeeKey != "" && (device.AssignedEmployeeID == nil || *device.AssignedEmployeeID != employees[spec.employeeKey]) {
			employeeID := employees[spec.employeeKey]
			if err := a.Catalog.AssignDevice(demoContext(ctx, "device-assign:"+spec.key), &admin, id, catalog.AssignDeviceInput{ExpectedVersion: device.Version, EmployeeID: &employeeID}); err != nil {
				return nil, err
			}
		}
		if spec.retire && device.Status != "retired" {
			device, err = a.Catalog.GetDevice(ctx, id)
			if err != nil {
				return nil, err
			}
			if err := a.Catalog.RetireDevice(demoContext(ctx, "device-retire:"+spec.key), &admin, id, device.Version); err != nil {
				return nil, err
			}
		}
	}
	return devices, nil
}

func ensureDemoDevice(ctx context.Context, a *app.App, admin auth.Principal, key string, input catalog.CreateDeviceInput) (string, error) {
	var id string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM devices WHERE asset_tag = ?`, input.AssetTag).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	return a.Catalog.CreateDevice(demoContext(ctx, "device:"+key), &admin, input)
}

func seedDemoAccounts(ctx context.Context, a *app.App, admin auth.Principal, employees map[string]string) (map[string]string, error) {
	accounts := make(map[string]string)
	specs := []struct {
		key, tool, plan, identifier, ownerKey, payerKey, cycle, credentialRef, notes string
		budgetFen                                                                    int64
		startOffset, renewalOffset                                                   int
		archive                                                                      bool
	}{
		{key: "chatgpt-team", tool: "ChatGPT", plan: "Team", identifier: "demo-chatgpt-team@example.com", ownerKey: "chen", payerKey: "wang", cycle: "monthly", budgetFen: 200000, startOffset: -365, renewalOffset: 7, credentialRef: "demo-vault/chatgpt-team", notes: "研发与产品共享，默认均摊后可由管理员修正。"},
		{key: "claude-pro", tool: "Claude", plan: "Pro", identifier: "demo-claude-chen@example.com", ownerKey: "chen", payerKey: "wang", cycle: "monthly", budgetFen: 14000, startOffset: -180, renewalOffset: 20, credentialRef: "demo-vault/claude-chen", notes: "陈宇个人账号。"},
		{key: "codex-pro", tool: "Codex", plan: "Pro", identifier: "demo-codex-team@example.com", ownerKey: "chen", payerKey: "wang", cycle: "monthly", budgetFen: 12000, startOffset: -120, renewalOffset: 45, credentialRef: "demo-vault/codex-team", notes: "研发共享账号，赵磊离职后需要改密。"},
		{key: "chatgpt-plus", tool: "ChatGPT", plan: "Plus", identifier: "demo-chatgpt-plus-chen@example.com", ownerKey: "chen", payerKey: "wang", cycle: "monthly", budgetFen: 16800, startOffset: -90, renewalOffset: 3, credentialRef: "demo-vault/chatgpt-plus-chen", notes: "与 Team 账号形成同员工同工具重复购买候选。"},
		{key: "claude-team", tool: "Claude", plan: "Team", identifier: "demo-claude-team@example.com", ownerKey: "", payerKey: "wang", cycle: "monthly", budgetFen: 180000, startOffset: -60, renewalOffset: 14, credentialRef: "demo-vault/claude-team", notes: "尚无使用人，用于展示闲置提醒。"},
		{key: "figma", tool: "Figma", plan: "Professional", identifier: "demo-figma-design@example.com", ownerKey: "zhou", payerKey: "wang", cycle: "yearly", budgetFen: 8000, startOffset: -30, renewalOffset: 90, credentialRef: "demo-vault/figma-design", notes: "设计部年付账号，月预算按年费折算。"},
		{key: "copilot-business", tool: "GitHub Copilot", plan: "Business", identifier: "demo-copilot-engineering@example.com", ownerKey: "chen", payerKey: "wang", cycle: "quarterly", budgetFen: 10000, startOffset: -120, renewalOffset: 25, credentialRef: "demo-vault/copilot-business", notes: "研发部季付账号，用于展示季度账期、季度服务期和共享分摊。"},
		{key: "midjourney", tool: "Midjourney", plan: "Pro", identifier: "demo-midjourney@example.com", ownerKey: "lin", payerKey: "wang", cycle: "monthly", budgetFen: 7000, startOffset: -400, renewalOffset: -10, credentialRef: "demo-vault/midjourney", notes: "已归档账号，用于展示历史台账。", archive: true},
	}
	for _, spec := range specs {
		input := catalog.CreateAccountInput{
			Tool: spec.tool, PlanName: spec.plan, AccountIdentifier: spec.identifier, BillingCycle: spec.cycle,
			BudgetMonthlyFen: spec.budgetFen, StartDate: stringPointer(demoDate(spec.startOffset)), RenewalDate: stringPointer(demoDate(spec.renewalOffset)),
			CredentialRef: spec.credentialRef, Notes: spec.notes,
		}
		if spec.ownerKey != "" {
			id := employees[spec.ownerKey]
			input.OwnerEmployeeID = &id
		}
		if spec.payerKey != "" {
			id := employees[spec.payerKey]
			input.PayerEmployeeID = &id
		}
		id, err := ensureDemoAccount(ctx, a, admin, spec.key, input)
		if err != nil {
			return nil, err
		}
		accounts[spec.key] = id
	}
	return accounts, nil
}

func ensureDemoAccount(ctx context.Context, a *app.App, admin auth.Principal, key string, input catalog.CreateAccountInput) (string, error) {
	var id string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM accounts WHERE tool = ? AND account_identifier = ?`, input.Tool, input.AccountIdentifier).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	return a.Catalog.CreateAccount(demoContext(ctx, "account:"+key), &admin, input)
}

func seedDemoAssignments(ctx context.Context, a *app.App, admin auth.Principal, employees, accounts map[string]string) error {
	specs := []struct {
		accountKey   string
		employeeKeys []string
	}{
		{accountKey: "chatgpt-team", employeeKeys: []string{"chen", "lin", "wang"}},
		{accountKey: "claude-pro", employeeKeys: []string{"chen"}},
		{accountKey: "codex-pro", employeeKeys: []string{"chen", "zhao"}},
		{accountKey: "chatgpt-plus", employeeKeys: []string{"chen"}},
		{accountKey: "copilot-business", employeeKeys: []string{"chen", "zhao"}},
		{accountKey: "figma", employeeKeys: []string{"zhou"}},
		{accountKey: "midjourney", employeeKeys: []string{"lin"}},
	}
	for _, spec := range specs {
		accountID := accounts[spec.accountKey]
		var status string
		if err := a.DB.QueryRowContext(ctx, `SELECT status FROM accounts WHERE id = ?`, accountID).Scan(&status); err != nil {
			return err
		}
		if status == "archived" {
			continue
		}
		for _, employeeKey := range spec.employeeKeys {
			employeeID := employees[employeeKey]
			var active int
			if err := a.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_assignments WHERE account_id = ? AND employee_id = ? AND valid_to IS NULL`, accountID, employeeID).Scan(&active); err != nil {
				return err
			}
			if active > 0 {
				continue
			}
			version, err := demoAccountVersion(ctx, a, accountID)
			if err != nil {
				return err
			}
			if _, err := a.Catalog.GrantAssignment(demoContext(ctx, "assignment:"+spec.accountKey+":"+employeeKey), &admin, accountID, catalog.GrantAssignmentInput{
				ExpectedVersion: version, EmployeeID: employeeID, ValidFrom: stringPointer(demoDate(-300)), Note: "一键演示数据",
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedDemoDeviceLogins(ctx context.Context, a *app.App, admin auth.Principal, employees, accounts, devices map[string]string) error {
	specs := []struct {
		accountKey, employeeKey, deviceKey string
		loginOffset                        int
		close                              bool
	}{
		{accountKey: "chatgpt-team", employeeKey: "chen", deviceKey: "chen", loginOffset: -30},
		{accountKey: "chatgpt-team", employeeKey: "lin", deviceKey: "lin", loginOffset: -20},
		{accountKey: "claude-pro", employeeKey: "chen", deviceKey: "chen", loginOffset: -25},
		{accountKey: "codex-pro", employeeKey: "chen", deviceKey: "chen", loginOffset: -18},
		{accountKey: "codex-pro", employeeKey: "zhao", deviceKey: "zhao", loginOffset: -15},
		{accountKey: "chatgpt-plus", employeeKey: "chen", deviceKey: "chen", loginOffset: -10},
		{accountKey: "copilot-business", employeeKey: "chen", deviceKey: "chen", loginOffset: -12},
		{accountKey: "copilot-business", employeeKey: "zhao", deviceKey: "zhao", loginOffset: -9},
		{accountKey: "figma", employeeKey: "zhou", deviceKey: "zhou", loginOffset: -3},
		{accountKey: "midjourney", employeeKey: "lin", deviceKey: "lin", loginOffset: -120, close: true},
	}
	for _, spec := range specs {
		accountID := accounts[spec.accountKey]
		var status string
		if err := a.DB.QueryRowContext(ctx, `SELECT status FROM accounts WHERE id = ?`, accountID).Scan(&status); err != nil {
			return err
		}
		if status == "archived" && !spec.close {
			continue
		}
		employeeID, deviceID := employees[spec.employeeKey], devices[spec.deviceKey]
		var loginID string
		err := a.DB.QueryRowContext(ctx, `SELECT id FROM account_device_logins WHERE account_id = ? AND device_id = ? AND employee_id = ? ORDER BY created_at DESC LIMIT 1`, accountID, deviceID, employeeID).Scan(&loginID)
		if errors.Is(err, sql.ErrNoRows) {
			version, versionErr := demoAccountVersion(ctx, a, accountID)
			if versionErr != nil {
				return versionErr
			}
			loginID, err = a.Catalog.RecordDeviceLogin(demoContext(ctx, "login:"+spec.accountKey+":"+spec.employeeKey), &admin, accountID, catalog.RecordDeviceLoginInput{
				ExpectedVersion: version, DeviceID: deviceID, EmployeeID: employeeID, LoggedInAt: stringPointer(demoDate(spec.loginOffset)), Note: "一键演示数据",
			})
		}
		if err != nil {
			return err
		}
		if spec.close {
			var loggedOutAt sql.NullString
			if err := a.DB.QueryRowContext(ctx, `SELECT logged_out_at FROM account_device_logins WHERE id = ?`, loginID).Scan(&loggedOutAt); err != nil {
				return err
			}
			if !loggedOutAt.Valid {
				version, versionErr := demoAccountVersion(ctx, a, accountID)
				if versionErr != nil {
					return versionErr
				}
				if err := a.Catalog.CloseDeviceLogin(demoContext(ctx, "login-close:"+spec.accountKey+":"+spec.employeeKey), &admin, accountID, loginID, catalog.CloseDeviceLoginInput{ExpectedVersion: version, LoggedOutAt: stringPointer(demoDate(spec.loginOffset + 30))}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func demoAccountVersion(ctx context.Context, a *app.App, accountID string) (int, error) {
	var version int
	err := a.DB.QueryRowContext(ctx, `SELECT version FROM accounts WHERE id = ?`, accountID).Scan(&version)
	return version, err
}

func seedDemoPayments(ctx context.Context, a *app.App, admin auth.Principal, employees, accounts map[string]string) error {
	specs := []struct {
		key, accountKey, receiptRef, note string
		amountFen                         int64
		monthOffset                       int
		serviceMonths                     int
		void                              bool
	}{
		{key: "chatgpt-current", accountKey: "chatgpt-team", receiptRef: "DEMO-RECEIPT-001", note: "本月 ChatGPT Team 订阅", amountFen: 168000},
		{key: "chatgpt-previous", accountKey: "chatgpt-team", receiptRef: "DEMO-RECEIPT-002", note: "上月 ChatGPT Team 订阅", amountFen: 168000, monthOffset: -1},
		{key: "chatgpt-two-months-ago", accountKey: "chatgpt-team", receiptRef: "DEMO-RECEIPT-009", note: "前月 ChatGPT Team 订阅", amountFen: 168000, monthOffset: -2},
		{key: "chatgpt-three-months-ago", accountKey: "chatgpt-team", receiptRef: "DEMO-RECEIPT-010", note: "三个月前 ChatGPT Team 订阅", amountFen: 168000, monthOffset: -3},
		{key: "claude-current", accountKey: "claude-pro", receiptRef: "DEMO-RECEIPT-003", note: "本月 Claude Pro 订阅", amountFen: 14000},
		{key: "claude-previous", accountKey: "claude-pro", receiptRef: "DEMO-RECEIPT-004", note: "上月 Claude Pro 订阅", amountFen: 14000, monthOffset: -1},
		{key: "claude-two-months-ago", accountKey: "claude-pro", receiptRef: "DEMO-RECEIPT-011", note: "前月 Claude Pro 订阅", amountFen: 14000, monthOffset: -2},
		{key: "codex-current", accountKey: "codex-pro", receiptRef: "DEMO-RECEIPT-005", note: "本月 Codex Pro 订阅", amountFen: 12000},
		{key: "codex-previous", accountKey: "codex-pro", receiptRef: "DEMO-RECEIPT-012", note: "上月 Codex Pro 订阅", amountFen: 12000, monthOffset: -1},
		{key: "codex-two-months-ago", accountKey: "codex-pro", receiptRef: "DEMO-RECEIPT-013", note: "前月 Codex Pro 订阅", amountFen: 12000, monthOffset: -2},
		{key: "chatgpt-plus-current", accountKey: "chatgpt-plus", receiptRef: "DEMO-RECEIPT-006", note: "本月 ChatGPT Plus 订阅", amountFen: 16800},
		{key: "chatgpt-plus-previous", accountKey: "chatgpt-plus", receiptRef: "DEMO-RECEIPT-014", note: "上月 ChatGPT Plus 订阅", amountFen: 16800, monthOffset: -1},
		{key: "claude-team-current", accountKey: "claude-team", receiptRef: "DEMO-RECEIPT-015", note: "本月 Claude Team 闲置账号续费，暂未分摊", amountFen: 180000},
		{key: "figma-current", accountKey: "figma", receiptRef: "DEMO-RECEIPT-007", note: "Figma 年付订阅", amountFen: 96000, serviceMonths: 12},
		{key: "copilot-current", accountKey: "copilot-business", receiptRef: "DEMO-RECEIPT-016", note: "GitHub Copilot Business 季付订阅", amountFen: 30000, serviceMonths: 3},
		{key: "copilot-previous", accountKey: "copilot-business", receiptRef: "DEMO-RECEIPT-017", note: "上一季度 GitHub Copilot Business 订阅", amountFen: 30000, monthOffset: -3, serviceMonths: 3},
		{key: "midjourney-previous", accountKey: "midjourney", receiptRef: "DEMO-RECEIPT-008", note: "Midjourney 历史订阅", amountFen: 7000, monthOffset: -1},
		{key: "midjourney-two-months-ago", accountKey: "midjourney", receiptRef: "DEMO-RECEIPT-018", note: "Midjourney 更早历史订阅", amountFen: 7000, monthOffset: -2},
		{key: "voided", accountKey: "chatgpt-plus", receiptRef: "DEMO-RECEIPT-VOID", note: "误重复付款，已作废", amountFen: 1000, void: true},
	}
	for _, spec := range specs {
		paymentID, err := ensureDemoPayment(ctx, a, admin, spec.key, accounts[spec.accountKey], spec.receiptRef, spec.note, spec.amountFen, spec.monthOffset, spec.serviceMonths)
		if err != nil {
			return err
		}
		if paymentID == "" {
			continue
		}
		if spec.void {
			var status string
			var version int
			if err := a.DB.QueryRowContext(ctx, `SELECT status, version FROM payments WHERE id = ?`, paymentID).Scan(&status, &version); err != nil {
				return err
			}
			if status != "voided" {
				if err := a.Catalog.VoidPayment(demoContext(ctx, "payment-void:"+spec.key), &admin, paymentID, catalog.VoidPaymentInput{ExpectedVersion: version}); err != nil {
					return err
				}
			}
		}
	}
	return seedDemoPaymentOverrides(ctx, a, admin, employees, accounts)
}

func ensureDemoPayment(ctx context.Context, a *app.App, admin auth.Principal, key, accountID, receiptRef, note string, amountFen int64, monthOffset, serviceMonths int) (string, error) {
	var id string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM payments WHERE receipt_ref = ?`, receiptRef).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	var status string
	if err := a.DB.QueryRowContext(ctx, `SELECT status FROM accounts WHERE id = ?`, accountID).Scan(&status); err != nil {
		return "", err
	}
	if status == "archived" {
		return "", nil
	}
	serviceStart, serviceEnd := demoServiceBounds(monthOffset, serviceMonths)
	paidOn := serviceStart
	if monthOffset == 0 {
		paidOn = demoDate(0)
	}
	return a.Catalog.RecordPayment(demoContext(ctx, "payment:"+key), &admin, catalog.RecordPaymentInput{
		AccountID: accountID, AmountFen: amountFen, PaidOn: paidOn, ServiceStart: &serviceStart, ServiceEnd: &serviceEnd, Note: note, ReceiptRef: receiptRef,
	})
}

func seedDemoPaymentOverrides(ctx context.Context, a *app.App, admin auth.Principal, employees, accounts map[string]string) error {
	var paymentID string
	if err := a.DB.QueryRowContext(ctx, `SELECT id FROM payments WHERE receipt_ref = 'DEMO-RECEIPT-001'`).Scan(&paymentID); err != nil {
		return err
	}
	var overridden int
	if err := a.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM payment_cost_allocations WHERE payment_id = ? AND is_override = 1`, paymentID).Scan(&overridden); err != nil {
		return err
	}
	if overridden > 0 {
		return nil
	}
	var version int
	if err := a.DB.QueryRowContext(ctx, `SELECT version FROM payments WHERE id = ?`, paymentID).Scan(&version); err != nil {
		return err
	}
	return a.Catalog.OverridePaymentAllocation(demoContext(ctx, "payment-allocation:chatgpt-current"), &admin, paymentID, catalog.OverridePaymentAllocationInput{
		ExpectedVersion: version,
		Allocations: []catalog.AllocationInput{
			{EmployeeID: employees["chen"], AmountFen: 100800, Note: "研发主力，承担 60%"},
			{EmployeeID: employees["lin"], AmountFen: 42000, Note: "产品使用，承担 25%"},
			{EmployeeID: employees["wang"], AmountFen: 25200, Note: "财务使用，承担 15%"},
		},
	})
}

func seedDemoAccountMaintenance(ctx context.Context, a *app.App, admin auth.Principal, employees, accounts map[string]string) error {
	for _, key := range []string{"chatgpt-team", "claude-pro", "codex-pro", "chatgpt-plus", "figma", "copilot-business"} {
		accountID := accounts[key]
		var lastConfirmed sql.NullString
		if err := a.DB.QueryRowContext(ctx, `SELECT last_usage_confirmed_at FROM accounts WHERE id = ?`, accountID).Scan(&lastConfirmed); err != nil {
			return err
		}
		if lastConfirmed.Valid {
			continue
		}
		version, err := demoAccountVersion(ctx, a, accountID)
		if err != nil {
			return err
		}
		if err := a.Catalog.ConfirmUsage(demoContext(ctx, "confirm-use:"+key), &admin, accountID, catalog.ConfirmUsageInput{ExpectedVersion: version}); err != nil {
			return err
		}
	}
	month := demoDate(0)[:7]
	var allocations int
	if err := a.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM monthly_budget_allocations WHERE account_id = ? AND period_month = ?`, accounts["chatgpt-team"], month).Scan(&allocations); err != nil {
		return err
	}
	if allocations == 0 {
		version, err := demoAccountVersion(ctx, a, accounts["chatgpt-team"])
		if err != nil {
			return err
		}
		if err := a.Catalog.OverrideBudgetAllocation(demoContext(ctx, "budget-allocation:chatgpt-team"), &admin, accounts["chatgpt-team"], catalog.OverrideBudgetAllocationInput{
			ExpectedVersion: version, PeriodMonth: month,
			Allocations: []catalog.AllocationInput{
				{EmployeeID: employees["chen"], AmountFen: 120000, Note: "研发 60%"},
				{EmployeeID: employees["lin"], AmountFen: 50000, Note: "产品 25%"},
				{EmployeeID: employees["wang"], AmountFen: 30000, Note: "财务 15%"},
			},
		}); err != nil {
			return err
		}
	}
	var status string
	if err := a.DB.QueryRowContext(ctx, `SELECT status FROM accounts WHERE id = ?`, accounts["midjourney"]).Scan(&status); err != nil {
		return err
	}
	if status != "archived" {
		version, err := demoAccountVersion(ctx, a, accounts["midjourney"])
		if err != nil {
			return err
		}
		if err := a.Catalog.ArchiveAccount(demoContext(ctx, "archive:midjourney"), &admin, accounts["midjourney"], catalog.ArchiveAccountInput{ExpectedVersion: version}); err != nil {
			return err
		}
	}
	return nil
}

func seedDemoLifecycle(ctx context.Context, a *app.App, admin auth.Principal, employees, accounts map[string]string) error {
	var status string
	var version int
	if err := a.DB.QueryRowContext(ctx, `SELECT status, version FROM employees WHERE id = ?`, employees["zhao"]).Scan(&status, &version); err != nil {
		return err
	}
	if status != "offboarded" {
		if err := a.Catalog.OffboardEmployee(demoContext(ctx, "offboard:zhao"), &admin, employees["zhao"], catalog.OffboardEmployeeInput{ExpectedVersion: version, LeaveDate: stringPointer(demoDate(-10))}); err != nil {
			return err
		}
	}
	if err := ensureDemoOffboardingTasks(ctx, a, admin, employees["zhao"]); err != nil {
		return err
	}
	for _, key := range []string{"chen", "zhou"} {
		if err := ensureDemoOnboardingTasks(ctx, a, admin, employees[key]); err != nil {
			return err
		}
	}
	if err := assignDemoTasks(ctx, a, admin, employees); err != nil {
		return err
	}
	return updateDemoTaskStatuses(ctx, a, admin, employees)
}

func ensureDemoOffboardingTasks(ctx context.Context, a *app.App, admin auth.Principal, employeeID string) error {
	var count int
	if err := a.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM lifecycle_tasks WHERE employee_id = ? AND cycle = 'offboarding'`, employeeID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return a.Workflow.GenerateOffboarding(demoContext(ctx, "offboarding-tasks:zhao"), &admin, employeeID)
}

func ensureDemoOnboardingTasks(ctx context.Context, a *app.App, admin auth.Principal, employeeID string) error {
	var count int
	if err := a.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM lifecycle_tasks WHERE employee_id = ? AND cycle = 'onboarding'`, employeeID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return a.Workflow.GenerateOnboarding(demoContext(ctx, "onboarding-tasks:"+employeeID), &admin, employeeID, nil)
}

func assignDemoTasks(ctx context.Context, a *app.App, admin auth.Principal, employees map[string]string) error {
	tasks, err := a.Workflow.ListTasks(ctx, &admin, "", "onboarding", "")
	if err != nil {
		return err
	}
	userIDs := make(map[string]string)
	for employeeKey, username := range map[string]string{"chen": "demo_chen", "zhou": "demo_zhou"} {
		var userID string
		err := a.DB.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ?`, username).Scan(&userID)
		if err == nil {
			userIDs[employees[employeeKey]] = userID
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	for _, task := range tasks {
		userID, ok := userIDs[task.EmployeeID]
		if !ok || task.AssigneeUserID != nil {
			continue
		}
		if err := a.Workflow.AssignTask(demoContext(ctx, "task-assign:"+task.ID), &admin, task.ID, workflow.AssignTaskInput{ExpectedVersion: task.Version, AssigneeUserID: &userID}); err != nil {
			return err
		}
	}
	return nil
}

func updateDemoTaskStatuses(ctx context.Context, a *app.App, admin auth.Principal, employees map[string]string) error {
	tasks, err := a.Workflow.ListTasks(ctx, &admin, "", "", "")
	if err != nil {
		return err
	}
	completedTitle := "开通 ChatGPT Team"
	inProgressTitle := "开通 ChatGPT Team"
	for _, task := range tasks {
		if task.EmployeeID == employees["chen"] && task.Cycle == "onboarding" && task.Title == completedTitle && task.Status != "completed" {
			if err := a.Workflow.UpdateTaskStatus(demoContext(ctx, "task-complete:"+task.ID), &admin, task.ID, workflow.UpdateTaskInput{ExpectedVersion: task.Version, Status: "completed", CompletionNote: "共享账号已分配，电脑登录已登记。"}); err != nil {
				return err
			}
		}
		if task.EmployeeID == employees["zhou"] && task.Cycle == "onboarding" && task.Title == inProgressTitle && task.Status != "in_progress" {
			if err := a.Workflow.UpdateTaskStatus(demoContext(ctx, "task-progress:"+task.ID), &admin, task.ID, workflow.UpdateTaskInput{ExpectedVersion: task.Version, Status: "in_progress", CompletionNote: "已收到账号，正在登记电脑。"}); err != nil {
				return err
			}
		}
		if task.EmployeeID == employees["zhao"] && task.Cycle == "offboarding" && task.TaskType == "rotate_shared_credential" && task.Status == "open" {
			if err := a.Workflow.UpdateTaskStatus(demoContext(ctx, "task-progress:"+task.ID), &admin, task.ID, workflow.UpdateTaskInput{ExpectedVersion: task.Version, Status: "in_progress", CompletionNote: "已通知账号负责人，等待改密确认。"}); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedDemoNotificationState(ctx context.Context, a *app.App, admin auth.Principal) error {
	var notificationID string
	err := a.DB.QueryRowContext(ctx, `SELECT id FROM notifications WHERE user_id = ? AND dedupe_key LIKE 'renewal:%' ORDER BY created_at LIMIT 1`, admin.UserID).Scan(&notificationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var readAt sql.NullString
	if err := a.DB.QueryRowContext(ctx, `SELECT read_at FROM notifications WHERE id = ?`, notificationID).Scan(&readAt); err != nil {
		return err
	}
	if readAt.Valid {
		return nil
	}
	return a.Workflow.MarkNotificationRead(demoContext(ctx, "notification-read:"+notificationID), &admin, notificationID)
}

type demoCounts struct {
	employees     int
	devices       int
	accounts      int
	payments      int
	tasks         int
	notifications int
}

func loadDemoCounts(ctx context.Context, a *app.App) (demoCounts, error) {
	var counts demoCounts
	err := a.DB.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM employees),
		(SELECT COUNT(*) FROM devices),
		(SELECT COUNT(*) FROM accounts),
		(SELECT COUNT(*) FROM payments),
		(SELECT COUNT(*) FROM lifecycle_tasks),
		(SELECT COUNT(*) FROM notifications)`).Scan(&counts.employees, &counts.devices, &counts.accounts, &counts.payments, &counts.tasks, &counts.notifications)
	return counts, err
}

func demoDate(offset int) string {
	return time.Now().AddDate(0, 0, offset).Format("2006-01-02")
}

func demoServiceBounds(monthOffset, serviceMonths int) (string, string) {
	if serviceMonths <= 0 {
		serviceMonths = 1
	}
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, monthOffset, 0)
	end := start.AddDate(0, serviceMonths, -1)
	return start.Format("2006-01-02"), end.Format("2006-01-02")
}

func stringPointer(value string) *string {
	return &value
}

func optionalStringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
