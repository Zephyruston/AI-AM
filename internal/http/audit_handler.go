package http

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type auditEventItem struct {
	Seq              int64           `json:"seq"`
	EventID          string          `json:"eventId"`
	AggregateType    string          `json:"aggregateType"`
	AggregateID      string          `json:"aggregateId"`
	AggregateVersion int             `json:"aggregateVersion"`
	EventType        string          `json:"eventType"`
	ActorUserID      *string         `json:"actorUserId,omitempty"`
	ActorName        string          `json:"actorName"`
	OccurredAt       string          `json:"occurredAt"`
	Payload          json.RawMessage `json:"payload"`
	EventHash        string          `json:"eventHash"`
}

func ListAuditEvents(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		conditions := make([]string, 0, 4)
		args := make([]any, 0, 6)
		if accountID := c.Query("accountId"); accountID != "" {
			conditions = append(conditions, "e.aggregate_type = 'account' AND e.aggregate_id = ?")
			args = append(args, accountID)
		}
		if actorID := c.Query("actorUserId"); actorID != "" {
			conditions = append(conditions, "e.actor_user_id = ?")
			args = append(args, actorID)
		}
		if eventType := c.Query("eventType"); eventType != "" {
			conditions = append(conditions, "e.event_type = ?")
			args = append(args, eventType)
		}
		limit := 100
		if raw := c.Query("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 500 {
				limit = parsed
			}
		}
		offset := 0
		if raw := c.Query("offset"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
				offset = parsed
			}
		}
		query := `SELECT e.seq, e.event_id, e.aggregate_type, e.aggregate_id, e.aggregate_version, e.event_type, e.actor_user_id,
			COALESCE(u.display_name, e.actor_user_id, 'system'), e.occurred_at, e.payload_json, e.event_hash
			FROM domain_events e LEFT JOIN users u ON u.id = e.actor_user_id`
		if len(conditions) > 0 {
			query += " WHERE " + strings.Join(conditions, " AND ")
		}
		query += " ORDER BY e.seq DESC LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
		rows, err := db.QueryContext(c.Request.Context(), query, args...)
		if err != nil {
			handleError(c, err)
			return
		}
		defer rows.Close()
		items := make([]auditEventItem, 0, limit)
		for rows.Next() {
			var item auditEventItem
			var actor sql.NullString
			var payload []byte
			if err := rows.Scan(&item.Seq, &item.EventID, &item.AggregateType, &item.AggregateID, &item.AggregateVersion, &item.EventType, &actor, &item.ActorName, &item.OccurredAt, &payload, &item.EventHash); err != nil {
				handleError(c, err)
				return
			}
			if actor.Valid {
				value := actor.String
				item.ActorUserID = &value
			}
			item.Payload = json.RawMessage(payload)
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}
