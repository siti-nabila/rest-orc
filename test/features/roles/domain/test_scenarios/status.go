package test_scenarios

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func StatusScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "literal status Unicode reason presence ownership and result shape", Run: statusDomain}, {Name: "required status headers and direct preconditions", Run: statusPreconditions}}
}
func statusDomain(t *testing.T) {
	for _, raw := range []string{`{}`, `{"status":null,"reason":null}`, `{"status":"ACTIVE"}`, `{"reason":"reason"}`, shared.RoleStatusBody} {
		var body domain.ChangeRoleStatusBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			t.Fatal(err)
		}
		r := shared.RoleStatusRequest()
		r.Status, r.Reason = body.Status, body.Reason
		out, err := r.NormalizeAndValidate()
		if body.Status == nil || body.Reason == nil {
			if err == nil {
				t.Fatal(raw)
			}
			continue
		}
		if err != nil || *out.Status != "DISABLED" || *out.Reason != "暂停审核员" {
			t.Fatal(out, err)
		}
		*out.Status = "ACTIVE"
		*out.Reason = "changed"
		if *r.Status != "DISABLED" || *r.Reason != " 暂停审核员 \t " {
			t.Fatal("pointer alias")
		}
	}
	for _, raw := range []string{`{"status":false}`, `{"status":[]}`, `{"reason":1}`, `{"reason":{}}`} {
		var body domain.ChangeRoleStatusBody
		if json.Unmarshal([]byte(raw), &body) == nil {
			t.Fatal(raw)
		}
	}
	for _, status := range []string{"ACTIVE", "DISABLED"} {
		for _, reason := range []string{" 审核员 ", strings.Repeat("审", 500), " \u2003a\t\nb\x01c\u2003 "} {
			r := shared.RoleStatusRequest()
			r.Status = &status
			r.Reason = &reason
			out, err := r.NormalizeAndValidate()
			if err != nil || *out.Status != status || *out.Reason != strings.TrimSpace(reason) {
				t.Fatal(out, err)
			}
		}
	}
	for _, tc := range []struct{ field, value string }{{"status", ""}, {"status", "active"}, {"status", " ACTIVE"}, {"status", "DISABLED "}, {"status", "SUSPENDED"}, {"reason", ""}, {"reason", " \t "}, {"reason", "审员"}, {"reason", strings.Repeat("审", 501)}, {"reason", "secret\x00"}, {"reason", string([]byte{255})}} {
		r := shared.RoleStatusRequest()
		if tc.field == "status" {
			r.Status = &tc.value
		} else {
			r.Reason = &tc.value
		}
		_, err := r.NormalizeAndValidate()
		var fields cd.FieldErrors
		if !errors.As(err, &fields) || len(fields[tc.field]) != 1 {
			t.Fatal(tc, err)
		}
		for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			message := fields.Messages(lang)[tc.field][0]
			if message == "" || strings.Contains(message, "secret") || lang != locale.English && message == fields.Messages(locale.English)[tc.field][0] {
				t.Fatal(lang, message)
			}
		}
	}
	r := shared.RoleStatusRequest()
	r.Status = nil
	r.Reason = nil
	_, err := r.NormalizeAndValidate()
	var fields cd.FieldErrors
	if !errors.As(err, &fields) || len(fields) != 2 {
		t.Fatal(fields, err)
	}
	b, _ := json.Marshal(domain.ChangeRoleStatusResponse{RoleID: 10, Status: "DISABLED", Version: "9007199254740993"})
	var m map[string]json.RawMessage
	_ = json.Unmarshal(b, &m)
	if len(m) != 4 || string(m["role_id"]) != "10" || string(m["version"]) != `"9007199254740993"` || string(m["changed"]) != "false" {
		t.Fatal(string(b))
	}
}
func statusPreconditions(t *testing.T) {
	for _, v := range []string{"1", "0001", "9007199254740993", "9223372036854775807"} {
		for _, key := range []string{"k", " key,  1 ", strings.Repeat("k", 200)} {
			got, n, err := domain.ParseRoleStatusHeaders([]string{key}, []string{v})
			if err != nil || got != key || n == 0 {
				t.Fatal(got, n, err)
			}
		}
	}
	for _, values := range [][]string{nil, {}, {""}, {"0"}, {"-1"}, {"+1"}, {" 1"}, {"1 "}, {"1,2"}, {"1.0"}, {"１"}, {"9223372036854775808"}, {"18446744073709551616"}, {"1", "1"}} {
		if _, _, err := domain.ParseRoleStatusHeaders([]string{"k"}, values); err == nil {
			t.Fatal(values)
		}
	}
	for _, keys := range [][]string{nil, {}, {""}, {" "}, {"k", "k"}, {"é"}, {"\tk"}, {"k\x7f"}, {strings.Repeat("k", 201)}} {
		if _, _, err := domain.ParseRoleStatusHeaders(keys, []string{"1"}); err == nil {
			t.Fatal(keys)
		}
	}
	for _, edit := range []func(*domain.ChangeRoleStatusRequest){func(r *domain.ChangeRoleStatusRequest) { r.RoleID = 0 }, func(r *domain.ChangeRoleStatusRequest) { r.RoleID = 2147483648 }, func(r *domain.ChangeRoleStatusRequest) { r.Version = 0 }, func(r *domain.ChangeRoleStatusRequest) { r.Version = 1 << 63 }, func(r *domain.ChangeRoleStatusRequest) { r.IdempotencyKey = "" }} {
		r := shared.RoleStatusRequest()
		edit(&r)
		if r.Validate() == nil {
			t.Fatal(r)
		}
	}
	for _, id := range []string{"1", "00010", "2147483647"} {
		if _, err := domain.ParseRoleID(id); err != nil {
			t.Fatal(id, err)
		}
	}
	for _, id := range []string{"0", "-1", "+1", " 1", "1.0", "１", "2147483648", "options", "clm.reviewer"} {
		if _, err := domain.ParseRoleID(id); err == nil {
			t.Fatal(id)
		}
	}
}
