package test_scenarios

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func UpdateScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "update presence Unicode normalization and ownership", Run: updatePresence}, {Name: "update bounded technical preconditions", Run: updateHeaders}, {Name: "update localized semantic fields", Run: updateInvalid}}
}

func updatePresence(t *testing.T) {
	for _, raw := range []string{`{}`, `{"name":null,"description":null}`, `{"status":"ACTIVE"}`, `{"name":"a"}`, `{"description":""}`, `{"name":null,"description":" padded "}`, shared.RoleUpdateBody} {
		var body domain.UpdateRoleBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			t.Fatal(err)
		}
		r := shared.RoleUpdateRequest()
		r.Body = body
		out, err := r.NormalizeAndValidate()
		if body.Name == nil && body.Description == nil {
			if err == nil {
				t.Fatal("empty selection accepted", raw)
			}
			continue
		}
		if err != nil {
			t.Fatal(raw, err)
		}
		before, _ := json.Marshal(r)
		if out.Body.Name != nil {
			if *out.Body.Name != strings.TrimSpace(*body.Name) {
				t.Fatal(out)
			}
			*out.Body.Name = "mutation"
		}
		if out.Body.Description != nil {
			if *out.Body.Description != strings.TrimSpace(*body.Description) {
				t.Fatal(out)
			}
			*out.Body.Description = "mutation"
		}
		*out.IdempotencyKey = "mutation"
		after, _ := json.Marshal(r)
		if string(before) != string(after) {
			t.Fatal("input alias")
		}
	}
	r := shared.RoleUpdateRequest()
	*r.Body.Name = " \u2003" + strings.Repeat("审", 50) + " "
	*r.Body.Description = strings.Repeat("审", 100)
	if _, err := r.NormalizeAndValidate(); err != nil {
		t.Fatal(err)
	}
	*r.Body.Name = " a\t\n b\x01 "
	*r.Body.Description = " \t "
	out, err := r.NormalizeAndValidate()
	if err != nil || *out.Body.Name != "a\t\n b\x01" || *out.Body.Description != "" {
		t.Fatal(out, err)
	}
	text := "original"
	role := domain.Role{Description: &text, CreatedAt: &text, UpdatedAt: &text}
	clone := role.Clone()
	*clone.Description = "changed"
	if text != "original" {
		t.Fatal("response alias")
	}
	b, _ := json.Marshal(domain.UpdateRoleResponse{Role: role})
	var result map[string]json.RawMessage
	_ = json.Unmarshal(b, &result)
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(result["role"], &fields)
	if len(result) != 2 || string(result["changed"]) != "false" || len(fields) != 13 {
		t.Fatal(string(b))
	}
}

func updateHeaders(t *testing.T) {
	for _, version := range []string{"1", "0001", "9007199254740993", "9223372036854775807"} {
		for _, keys := range [][]string{nil, {"k"}, {" key,  1 "}, {strings.Repeat("k", 200)}} {
			key, v, err := domain.ParseRoleUpdateHeaders(keys, []string{version})
			if err != nil || v == 0 || (key == nil) != (len(keys) == 0) || key != nil && *key != keys[0] {
				t.Fatal(key, v, err)
			}
		}
	}
	for _, versions := range [][]string{nil, {}, {""}, {"0"}, {"-1"}, {"+1"}, {" 1"}, {"1 "}, {"1,2"}, {"1.0"}, {"１"}, {"9223372036854775808"}, {"18446744073709551616"}, {"1", "1"}} {
		if _, _, err := domain.ParseRoleUpdateHeaders(nil, versions); err == nil {
			t.Fatal(versions)
		}
	}
	for _, keys := range [][]string{{""}, {" "}, {"k", "k"}, {"é"}, {"k\t"}, {"\x7f"}, {strings.Repeat("k", 201)}} {
		if _, _, err := domain.ParseRoleUpdateHeaders(keys, []string{"1"}); err == nil {
			t.Fatal(keys)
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
	for _, edit := range []func(*domain.UpdateRoleRequest){func(r *domain.UpdateRoleRequest) { r.RoleID = 0 }, func(r *domain.UpdateRoleRequest) { r.RoleID = 2147483648 }, func(r *domain.UpdateRoleRequest) { r.Version = 0 }, func(r *domain.UpdateRoleRequest) { r.Version = 1 << 63 }, func(r *domain.UpdateRoleRequest) { *r.IdempotencyKey = "" }} {
		r := shared.RoleUpdateRequest()
		edit(&r)
		if r.Validate() == nil {
			t.Fatal(r)
		}
	}
}

func updateInvalid(t *testing.T) {
	for _, tc := range []struct{ field, value string }{{"name", ""}, {"name", " \t "}, {"name", strings.Repeat("审", 51)}, {"name", "secret\x00"}, {"name", string([]byte{255})}, {"description", strings.Repeat("审", 101)}, {"description", "secret\x00"}, {"description", string([]byte{255})}} {
		r := shared.RoleUpdateRequest()
		if tc.field == "name" {
			*r.Body.Name = tc.value
		} else {
			*r.Body.Description = tc.value
		}
		_, err := r.NormalizeAndValidate()
		var fields cd.FieldErrors
		if !errors.As(err, &fields) || len(fields[tc.field]) != 1 {
			t.Fatal(tc.field, err)
		}
		for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			msg := fields.Messages(lang)[tc.field][0]
			if msg == "" || strings.Contains(msg, "secret") || lang != locale.English && msg == fields.Messages(locale.English)[tc.field][0] {
				t.Fatal(lang, msg)
			}
		}
	}
	r := shared.RoleUpdateRequest()
	*r.Body.Name = ""
	*r.Body.Description = strings.Repeat("x", 101)
	_, err := r.NormalizeAndValidate()
	var fields cd.FieldErrors
	if !errors.As(err, &fields) || len(fields) != 2 {
		t.Fatal(fields, err)
	}
	r.Body = domain.UpdateRoleBody{}
	_, err = r.NormalizeAndValidate()
	if !errors.As(err, &fields) || !reflect.DeepEqual([]string{"fields"}, fieldNames(fields)) {
		t.Fatal(fields, err)
	}
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		if fields.Messages(lang)["fields"][0] == "" {
			t.Fatal(lang)
		}
	}
}

func fieldNames(fields cd.FieldErrors) []string {
	var names []string
	for k := range fields {
		names = append(names, k)
	}
	return names
}
