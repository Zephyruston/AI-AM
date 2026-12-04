package workflow

import (
	"context"
	"database/sql"
	"errors"

	"aiam/internal/auth"
)

func (s *Service) ListRoleTemplates(ctx context.Context) ([]RoleTemplate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, is_active, created_at, updated_at, version FROM role_templates ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var templates []RoleTemplate
	for rows.Next() {
		template, err := scanRoleTemplate(rows)
		if err != nil {
			return nil, err
		}
		items, err := s.templateItems(ctx, template.ID)
		if err != nil {
			return nil, err
		}
		template.Items = toRoleTemplateItems(items)
		templates = append(templates, template)
	}
	return templates, rows.Err()
}

func (s *Service) GetRoleTemplate(ctx context.Context, templateID string) (RoleTemplate, error) {
	template, err := scanRoleTemplate(s.db.QueryRowContext(ctx, `SELECT id, name, description, is_active, created_at, updated_at, version FROM role_templates WHERE id = ?`, templateID))
	if errors.Is(err, sql.ErrNoRows) {
		return RoleTemplate{}, authNotFoundError()
	}
	if err != nil {
		return RoleTemplate{}, err
	}
	items, err := s.templateItems(ctx, templateID)
	if err != nil {
		return RoleTemplate{}, err
	}
	template.Items = toRoleTemplateItems(items)
	return template, nil
}

func toRoleTemplateItems(items []roleTemplateItemPayload) []RoleTemplateItem {
	result := make([]RoleTemplateItem, 0, len(items))
	for _, item := range items {
		result = append(result, RoleTemplateItem{ID: item.ID, Tool: item.Tool, PlanName: item.PlanName, Strategy: item.Strategy, TaskTitle: item.TaskTitle, Instructions: item.Instructions, SortOrder: item.SortOrder})
	}
	return result
}

func scanRoleTemplate(row scanner) (RoleTemplate, error) {
	var template RoleTemplate
	var description sql.NullString
	var active int
	var createdAt, updatedAt string
	if err := row.Scan(&template.ID, &template.Name, &description, &active, &createdAt, &updatedAt, &template.Version); err != nil {
		return RoleTemplate{}, err
	}
	template.Description = description.String
	template.IsActive = active == 1
	template.CreatedAt = parseTime(createdAt)
	template.UpdatedAt = parseTime(updatedAt)
	return template, nil
}

func authNotFoundError() error {
	return auth.ErrNotFound
}
