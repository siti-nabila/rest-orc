package test_scenarios

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "audit exact nullable sparse DTO and precision", Run: auditDTO}, {Name: "audit pagination exact selectors cursor validation and ownership", Run: auditQuery}, {Name: "audit precise inclusive exclusive UTC instants", Run: auditTimes}}
}

func auditDTO(t *testing.T) {
	empty := ""
	id := uint64(17)
	item := domain.Item{ID: "9007199254740993", ActorUserID: &id, Action: "USER_CHANGED", TargetType: "USER", TargetID: "23", SafeAfter: &domain.Snapshot{}, OccurredAt: "2026-11-10T08:09:10.123456789Z"}
	p := domain.Page{Items: []domain.Item{item}, Total: 9007199254740993, Page: 1, Limit: 20, TotalPages: 1}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if json.Unmarshal(raw, &out) != nil || len(out) != 8 || string(out["total"]) != "9007199254740993" {
		t.Fatal(string(raw))
	}
	var items []map[string]json.RawMessage
	_ = json.Unmarshal(out["items"], &items)
	if len(items[0]) != 12 || string(items[0]["id"]) != `"9007199254740993"` || string(items[0]["safe_before"]) != "null" || string(items[0]["safe_after"]) != "{}" || string(items[0]["actor_service"]) != "null" {
		t.Fatal(string(raw))
	}
	s := domain.Snapshot{Version: "9223372036854775807", Name: &empty, Description: &empty, Address: &empty, Phone: &empty, CountryCode: &empty, RoleIDs: []string{"18446744073709551615", "1", "1"}, ApplicationID: "18446744073709551615", PermissionCodes: []string{"legacy code", "legacy code"}, NoOp: true}
	raw, _ = json.Marshal(s)
	if !strings.Contains(string(raw), `"country_code":""`) || !strings.Contains(string(raw), `"no_op":true`) || !strings.Contains(string(raw), `"role_ids":["18446744073709551615","1","1"]`) {
		t.Fatal(string(raw))
	}
	s = domain.Snapshot{RoleIDs: []string{}, PermissionCodes: []string{}}
	raw, _ = json.Marshal(s)
	if string(raw) != "{}" {
		t.Fatal(string(raw))
	}
	raw, _ = json.Marshal((domain.Page{}).Clone())
	if !strings.Contains(string(raw), `"items":[]`) {
		t.Fatal(string(raw))
	}
}

func auditQuery(t *testing.T) {
	q, err := domain.ParseQuery(nil)
	if err != nil || q.Page != 1 || q.Limit != 20 {
		t.Fatal(q, err)
	}
	for _, tc := range []struct {
		p, l        string
		page, limit int32
	}{{"0", "000", 1, 20}, {"0002", "0100", 2, 100}, {"2147483647", "1", 2147483647, 1}} {
		q, err = domain.ParseQuery(domain.Input{"page": {tc.p}, "limit": {tc.l}})
		if err != nil || q.Page != tc.page || q.Limit != tc.limit {
			t.Fatal(q, err)
		}
	}
	for _, key := range []string{"page", "limit"} {
		for _, raw := range []string{"", "-1", "+1", " 1", "1 ", "1.0", "１", "4294967296", "18446744073709551616"} {
			_, err = domain.ParseQuery(domain.Input{key: {raw}})
			fields(t, err, key)
		}
	}
	for _, tc := range []struct{ k, v string }{{"limit", "101"}, {"page", "2147483648"}, {"actor_user_id", ""}, {"actor_user_id", "0"}, {"actor_user_id", "2147483648"}, {"actor_user_id", "+1"}, {"actor_user_id", "１"}, {"target_id", "23"}, {"last_id", strings.Repeat("a", 4097)}} {
		_, err = domain.ParseQuery(domain.Input{tc.k: {tc.v}})
		fields(t, err, tc.k)
	}
	keys := []string{"page", "limit", "last_id", "actor_user_id", "actor_service", "action", "target_type", "target_id", "occurred_from", "occurred_before"}
	for _, key := range keys {
		_, err = domain.ParseQuery(domain.Input{key: {"", ""}})
		fields(t, err, key)
	}
	for _, key := range []string{"fields", "sort", "search", "search_fields", "search_mode", "keyword"} {
		_, err = domain.ParseQuery(domain.Input{key: {""}})
		fields(t, err, key)
	}
	input := domain.Input{"actor_user_id": {"00023"}, "actor_service": {"\u2003backend服务\t"}, "action": {"\tUnknown* Action\n"}, "target_type": {" RPC "}, "target_id": {" /session.v1.Service/Method "}, "last_id": {" opaque, %cursor "}, "ignored": {"bad", "duplicate"}}
	q, err = domain.ParseQuery(input)
	if err != nil || *q.ActorUserID != 23 || q.ActorService != "backend服务" || q.Action != "Unknown* Action" || q.TargetID != "/session.v1.Service/Method" || q.LastID != " opaque, %cursor " || input["actor_service"][0] != "\u2003backend服务\t" {
		t.Fatal(q, err)
	}
	input["actor_user_id"][0] = "99"
	if *q.ActorUserID != 23 {
		t.Fatal("aliased input")
	}
	copy, err := q.NormalizeAndValidate()
	if err != nil || copy.ActorUserID == q.ActorUserID {
		t.Fatal("pointer alias")
	}
	for _, tc := range []struct {
		k string
		n int
	}{{"actor_service", 100}, {"action", 100}, {"target_type", 50}, {"target_id", 100}} {
		valid := domain.Input{tc.k: {strings.Repeat("界", tc.n)}, "target_type": {"USER"}}
		if tc.k == "target_type" {
			valid[tc.k] = []string{strings.Repeat("界", tc.n)}
		}
		if _, err = domain.ParseQuery(valid); err != nil {
			t.Fatal(tc.k, err)
		}
		valid[tc.k] = []string{strings.Repeat("界", tc.n+1)}
		_, err = domain.ParseQuery(valid)
		fields(t, err, tc.k)
		for _, raw := range []string{"bad\x00text", "bad\ntext", string([]byte{255})} {
			valid[tc.k] = []string{raw}
			_, err = domain.ParseQuery(valid)
			fields(t, err, tc.k)
		}
	}
	q, err = domain.ParseQuery(domain.Input{"actor_service": {strings.Repeat(" ", 5000) + "Svc"}, "action": {"\u2003"}, "target_type": {" USER "}, "last_id": {strings.Repeat("x", 4096)}})
	if err != nil || q.ActorService != "Svc" || q.Action != "" {
		t.Fatal(q, err)
	}
	_, err = domain.ParseQuery(domain.Input{"page": {"bad"}, "limit": {"101"}, "actor_user_id": {"0"}, "actor_service": {"bad\x00text"}})
	fields(t, err, "page", "limit", "actor_user_id", "actor_service")
	for _, bad := range []domain.Query{{Page: -1}, {Limit: -1}, {Limit: 101}, {ActorUserID: new(uint64)}} {
		if _, err = bad.NormalizeAndValidate(); err == nil {
			t.Fatal("direct input accepted", bad)
		}
	}
}

func auditTimes(t *testing.T) {
	for _, raw := range []string{"0001-01-01T00:00:00Z", "9999-12-31T23:59:59.999999999Z", "2026-11-10T15:09:10.123456789+07:00", "2026-11-10T08:09:10Z"} {
		q, err := domain.ParseQuery(domain.Input{"occurred_from": {raw}})
		if err != nil || q.OccurredFrom == nil || q.OccurredBefore != nil || q.OccurredFrom.Location() != time.UTC {
			t.Fatal(q, err)
		}
	}
	for n := 1; n <= 9; n++ {
		raw := "2026-11-10T08:09:10." + strings.Repeat("1", n) + "Z"
		q, err := domain.ParseQuery(domain.Input{"occurred_before": {raw}})
		at, _ := time.Parse(time.RFC3339Nano, raw)
		if err != nil || !q.OccurredBefore.Equal(at) {
			t.Fatal(q, err)
		}
	}
	for _, raw := range []string{"", "2026-11-10", "2026-11-10T08:09:10", "2026-11-10t08:09:10z", "2026-02-30T00:00:00Z", "2026-11-10T08:09:10.1234567890Z", "2026-11-10T08:09:10,1Z", "2026-11-10T08:09:10+24:00", "2026-11-10T08:09:10+00:60", "0000-01-01T00:00:00Z", "0001-01-01T00:00:00+01:00", "9999-12-31T23:59:59-01:00"} {
		_, err := domain.ParseQuery(domain.Input{"occurred_from": {raw}})
		fields(t, err, "occurred_from")
	}
	input := domain.Input{"occurred_from": {"2026-11-10T15:09:10.000000001+07:00"}, "occurred_before": {"2026-11-10T08:09:10.000000002Z"}}
	q, err := domain.ParseQuery(input)
	if err != nil || q.OccurredFrom.Nanosecond() != 1 || q.OccurredBefore.Nanosecond() != 2 {
		t.Fatal(q, err)
	}
	owned, err := q.NormalizeAndValidate()
	if err != nil || owned.OccurredFrom == q.OccurredFrom || owned.OccurredBefore == q.OccurredBefore {
		t.Fatal("aliased times")
	}
	for _, raw := range []string{"2026-11-10T08:09:10.000000001Z", "2026-11-10T08:09:10Z"} {
		input["occurred_before"] = []string{raw}
		_, err = domain.ParseQuery(input)
		fields(t, err, "occurred_before")
	}
	_, err = domain.ParseQuery(domain.Input{"occurred_from": {"bad"}, "occurred_before": {"bad"}})
	fields(t, err, "occurred_from", "occurred_before")
}
func fields(t *testing.T, err error, keys ...string) {
	t.Helper()
	var f cd.FieldErrors
	if !errors.As(err, &f) || len(f) != len(keys) {
		t.Fatal(err, keys)
	}
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		for _, key := range keys {
			messages := f.Messages(lang)[key]
			if len(messages) == 0 || reflect.DeepEqual(messages, []string{""}) {
				t.Fatal(lang, key, messages)
			}
		}
	}
}
