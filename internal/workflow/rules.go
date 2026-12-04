package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"aiam/internal/eventstore"
)

func (s *Service) RunRules(ctx context.Context) error {
	if err := s.runRenewalRules(ctx); err != nil {
		return err
	}
	if err := s.runIdleRules(ctx); err != nil {
		return err
	}
	if err := s.runDuplicateRules(ctx); err != nil {
		return err
	}
	if err := s.runOffboardingRules(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Service) runRenewalRules(ctx context.Context) error {
	thresholds, err := s.settingInts(ctx, "renewal_reminder_days", []int{30, 14, 7, 3})
	if err != nil {
		return err
	}
	sort.Sort(sort.Reverse(sort.IntSlice(thresholds)))
	admins, err := s.adminUserIDs(ctx)
	if err != nil {
		return err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, tool, plan_name, renewal_date FROM accounts WHERE status = 'active' AND renewal_date IS NOT NULL`)
	if err != nil {
		return err
	}
	type renewal struct {
		id   string
		tool string
		plan string
		date string
	}
	var renewals []renewal
	for rows.Next() {
		var item renewal
		if err := rows.Scan(&item.id, &item.tool, &item.plan, &item.date); err != nil {
			_ = rows.Close()
			return err
		}
		renewals = append(renewals, item)
	}
	_ = rows.Close()
	today := time.Now()
	for _, item := range renewals {
		date, err := time.Parse("2006-01-02", item.date)
		if err != nil {
			continue
		}
		daysUntil := int(date.Sub(today).Hours() / 24)
		dedupe := ""
		title := ""
		if daysUntil < 0 {
			dedupe = fmt.Sprintf("renewal:%s:%s:overdue:%s", item.id, item.date, today.Format("2006-01-02"))
			title = fmt.Sprintf("%s 账号已逾期 %d 天", item.tool, -daysUntil)
		} else {
			threshold := 0
			for _, candidate := range thresholds {
				if daysUntil <= candidate {
					threshold = candidate
				}
			}
			if threshold == 0 {
				continue
			}
			dedupe = fmt.Sprintf("renewal:%s:%s:%d", item.id, item.date, threshold)
			title = fmt.Sprintf("%s 账号将在 %d 天后续费", item.tool, daysUntil)
		}
		for _, adminID := range admins {
			if err := s.issueNotification(ctx, adminID, "renewal_due", title, item.plan+"，续费日 "+item.date, "/accounts/"+item.id, dedupe); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) runIdleRules(ctx context.Context) error {
	items, err := s.IdleAccounts(ctx)
	if err != nil {
		return err
	}
	desired := make(map[string]string)
	for _, item := range items {
		key := "idle:" + item.AccountID
		desired[key] = item.AccountID
		if err := s.raiseFlag(ctx, item.AccountID, key, "idle", map[string]any{"reason": item.Reason}); err != nil {
			return err
		}
	}
	return s.resolveStaleFlags(ctx, "idle", desired)
}

func (s *Service) runDuplicateRules(ctx context.Context) error {
	candidates, err := s.DuplicateCandidates(ctx)
	if err != nil {
		return err
	}
	desired := make(map[string]string)
	for _, candidate := range candidates {
		for _, accountID := range candidate.AccountIDs {
			key := "duplicate:" + candidate.Key + ":" + accountID
			desired[key] = accountID
			if err := s.raiseFlag(ctx, accountID, key, "duplicate", map[string]any{"candidateKey": candidate.Key, "reason": candidate.Reason}); err != nil {
				return err
			}
		}
	}
	return s.resolveStaleFlags(ctx, "duplicate", desired)
}

func (s *Service) runOffboardingRules(ctx context.Context) error {
	risks, err := s.OffboardingRisks(ctx)
	if err != nil {
		return err
	}
	desired := make(map[string]string)
	for _, risk := range risks {
		for _, accountID := range risk.AccountIDs {
			key := "offboarding:" + risk.EmployeeID + ":" + accountID
			desired[key] = accountID
			if err := s.raiseFlag(ctx, accountID, key, "offboarding_risk", map[string]any{"employeeId": risk.EmployeeID, "employeeName": risk.EmployeeName}); err != nil {
				return err
			}
		}
	}
	return s.resolveStaleFlags(ctx, "offboarding_risk", desired)
}

func (s *Service) raiseFlag(ctx context.Context, accountID, flagKey, flagType string, details map[string]any) error {
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM account_flags WHERE flag_key = ?`, flagKey).Scan(&status); err == nil && status == "active" {
		return nil
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	version, err := s.aggregateVersion(ctx, nil, "account_flag", flagKey)
	if err != nil {
		return err
	}
	payload := accountFlagRaisedPayload{FlagID: eventstore.NewID(ctx, "flag:"+flagKey), AccountID: accountID, FlagKey: flagKey, FlagType: flagType, Details: details}
	if err := s.appendSystem(ctx, "account_flag", flagKey, "AccountFlagRaised", version, payload); err != nil {
		return err
	}
	body, err := s.accountFlagNotificationBody(ctx, accountID, flagType, details)
	if err != nil {
		return err
	}
	admins, err := s.adminUserIDs(ctx)
	if err != nil {
		return err
	}
	for _, adminID := range admins {
		if err := s.issueNotification(ctx, adminID, "account_flag", "账号异常提醒", body, "/accounts/"+accountID, "flag:"+flagKey); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) accountFlagNotificationBody(ctx context.Context, accountID, flagType string, details map[string]any) (string, error) {
	var tool, plan string
	if err := s.db.QueryRowContext(ctx, `SELECT tool, plan_name FROM accounts WHERE id = ?`, accountID).Scan(&tool, &plan); err != nil {
		return "", err
	}
	label := tool
	if plan != "" {
		label += " " + plan
	}
	switch flagType {
	case "idle":
		reason, _ := details["reason"].(string)
		switch reason {
		case "no_active_assignee":
			return fmt.Sprintf("%s 账号暂无使用人，请确认是否继续保留。", label), nil
		case "usage_not_confirmed":
			return fmt.Sprintf("%s 账号超过 60 天未确认使用，请确认使用情况。", label), nil
		case "usage_never_confirmed":
			return fmt.Sprintf("%s 账号尚未确认使用情况，请确认是否继续保留。", label), nil
		default:
			return fmt.Sprintf("%s 账号可能处于闲置状态，请确认使用情况。", label), nil
		}
	case "duplicate":
		reason, _ := details["reason"].(string)
		if reason == "" {
			return fmt.Sprintf("%s 存在重复购买候选，请确认是否保留。", label), nil
		}
		return fmt.Sprintf("%s 存在重复购买候选（%s），请确认是否保留。", label, reason), nil
	case "offboarding_risk":
		employeeName, _ := details["employeeName"].(string)
		if employeeName == "" {
			employeeName = "离职员工"
		}
		return fmt.Sprintf("%s离职后仍关联 %s，请完成权限回收、登录关闭和共享账号改密。", employeeName, label), nil
	default:
		return fmt.Sprintf("%s 账号需要处理，请查看详情。", label), nil
	}
}

func (s *Service) resolveStaleFlags(ctx context.Context, flagType string, desired map[string]string) error {
	rows, err := s.db.QueryContext(ctx, `SELECT flag_key, account_id FROM account_flags WHERE flag_type = ? AND status = 'active'`, flagType)
	if err != nil {
		return err
	}
	type flag struct{ key, accountID string }
	var flags []flag
	for rows.Next() {
		var item flag
		if err := rows.Scan(&item.key, &item.accountID); err != nil {
			_ = rows.Close()
			return err
		}
		flags = append(flags, item)
	}
	_ = rows.Close()
	for _, item := range flags {
		if _, keep := desired[item.key]; keep {
			continue
		}
		version, err := s.aggregateVersion(ctx, nil, "account_flag", item.key)
		if err != nil {
			return err
		}
		if err := s.appendSystem(ctx, "account_flag", item.key, "AccountFlagResolved", version, accountFlagResolvedPayload{AccountID: item.accountID, FlagKey: item.key}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) settingInts(ctx context.Context, key string, fallback []int) ([]int, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = ?`, key).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return fallback, nil
		}
		return nil, err
	}
	var values []int
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return fallback, nil
	}
	if len(values) == 0 {
		return fallback, nil
	}
	return values, nil
}
