package mvp0_test

import (
	"encoding/json"
	"net/http"
	"net/url"
)

func (h rest) assertSeedHistory(token string) {
	h.t.Helper()
	type historyPage struct {
		Total      int    `json:"total"`
		NextCursor string `json:"next_cursor"`
		Items      []struct {
			ID           string                     `json:"id"`
			ActorService string                     `json:"actor_service"`
			RequestID    string                     `json:"request_id"`
			Action       string                     `json:"action"`
			SafeBefore   map[string]json.RawMessage `json:"safe_before"`
			SafeAfter    map[string]json.RawMessage `json:"safe_after"`
		} `json:"items"`
	}
	seen := map[string]bool{}
	seed, legacy := 0, 0
	path := "/audit-logs?limit=5"
	for {
		page := decode[historyPage](h.t, h.request(http.MethodGet, path, token, "", "", "", 200, "SS"))
		if len(page.Items) == 0 || len(page.Items) > 5 || page.Total < 8 {
			h.t.Fatal("unexpected unfiltered audit page size or total")
		}
		for _, item := range page.Items {
			if item.ID == "" || seen[item.ID] {
				h.t.Fatal("missing or duplicate event ID in paged history")
			}
			seen[item.ID] = true
			if item.ActorService != "database-migration" || item.RequestID != "migration:iam-catalog-v1" {
				continue
			}
			seed++
			if item.SafeAfter == nil {
				h.t.Fatal("missing seed audit snapshot")
			}
			for _, snapshot := range []map[string]json.RawMessage{item.SafeBefore, item.SafeAfter} {
				for _, key := range []string{"code", "is_system", "access_token"} {
					if _, ok := snapshot[key]; ok {
						h.t.Fatal("storage-only field leaked in audit snapshot")
					}
				}
			}
			if string(item.SafeAfter["name"]) == `"Old auditor"` || item.Action == "iam.role.permissions_changed.v1" && string(item.SafeAfter["permission_codes"]) == `["iam.audit.read"]` {
				legacy++
			}
		}
		if page.NextCursor == "" {
			if len(seen) != page.Total || seed != 8 || legacy != 3 {
				h.t.Fatalf("audit total/seed/legacy = %d/%d/%d; expected all events, 8 seed, 3 legacy", len(seen), seed, legacy)
			}
			return
		}
		path = "/audit-logs?limit=5&last_id=" + url.QueryEscape(page.NextCursor)
	}
}
