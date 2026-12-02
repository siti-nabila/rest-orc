package test_scenarios

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func CreationScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "creation Unicode normalization set semantics presence and ownership", Run: creationNormalization}, {Name: "creation definition key bounds safe localized field errors", Run: creationInvalid}}
}

func creationNormalization(t *testing.T) {
	input := shared.RoleCreationRequest()
	before, _ := json.Marshal(input)
	out, err := input.NormalizeAndValidate()
	if err != nil || *out.Body.Name != "审核员" || *out.Body.Code != "clm.reviewer" || *out.Body.ApplicationCode != "clm" || out.Body.Description == nil || *out.Body.Description != "" || !reflect.DeepEqual(out.Body.PermissionCodes, []string{"clm.contract.read", "clm.contract.update"}) || out.IdempotencyKey != " key, 1 " {
		t.Fatal(out, err)
	}
	*out.Body.Name, *out.Body.Description, out.Body.PermissionCodes[0] = "changed", "changed", "changed"
	after, _ := json.Marshal(input)
	if string(before) != string(after) {
		t.Fatal("mutated caller")
	}
	for _, raw := range []string{`{}`, `{"description":null,"permission_codes":null}`, `{"description":"","permission_codes":[]}`} {
		var b domain.CreateRoleBody
		if err := json.Unmarshal([]byte(raw), &b); err != nil {
			t.Fatal(err)
		}
		b.ApplicationCode, b.Code, b.Name = input.Body.ApplicationCode, input.Body.Code, input.Body.Name
		got, err := (domain.CreateRoleRequest{Body: b, IdempotencyKey: "k"}).NormalizeAndValidate()
		if err != nil || len(got.Body.PermissionCodes) != 0 || (got.Body.Description != nil) != strings.Contains(raw, `"description":""`) {
			t.Fatal(got, err)
		}
	}
	for _, edit := range []func(*domain.CreateRoleRequest){
		func(r *domain.CreateRoleRequest) {
			*r.Body.Name = strings.Repeat("审", 50)
			*r.Body.Description = strings.Repeat("审", 100)
		},
		func(r *domain.CreateRoleRequest) {
			*r.Body.Name = " a\t\n b\x01 "
			*r.Body.Description = " internal\r\ntext "
		},
		func(r *domain.CreateRoleRequest) {
			*r.Body.ApplicationCode = "a" + strings.Repeat("b", 49)
			*r.Body.Code = *r.Body.ApplicationCode + "." + strings.Repeat("c", 49)
			r.Body.PermissionCodes = nil
		},
		func(r *domain.CreateRoleRequest) {
			r.Body.PermissionCodes = []string{"clm." + strings.Repeat("a", 141) + ".read"}
		},
		func(r *domain.CreateRoleRequest) {
			r.Body.PermissionCodes = nil
			for i := 0; i < 40; i++ {
				r.Body.PermissionCodes = append(r.Body.PermissionCodes, fmt.Sprintf("clm.resource_%d.read", i))
			}
		},
	} {
		r := shared.RoleCreationRequest()
		edit(&r)
		if got, err := r.NormalizeAndValidate(); err != nil || got.Validate() != nil {
			t.Fatal(got, err)
		}
	}
	for _, key := range []string{"k", " key, 1 ", strings.Repeat("k", 200)} {
		if got, err := domain.ParseRoleCreationKey([]string{key}); err != nil || got != key {
			t.Fatal(got, err)
		}
	}
}

func creationInvalid(t *testing.T) {
	for _, tc := range []struct {
		field string
		edit  func(*domain.CreateRoleRequest)
	}{
		{"application_code", func(r *domain.CreateRoleRequest) { r.Body.ApplicationCode = nil }},
		{"application_code", func(r *domain.CreateRoleRequest) { *r.Body.ApplicationCode = "CLM" }},
		{"application_code", func(r *domain.CreateRoleRequest) { *r.Body.ApplicationCode = strings.Repeat("a", 51) }},
		{"code", func(r *domain.CreateRoleRequest) { r.Body.Code = nil }},
		{"code", func(r *domain.CreateRoleRequest) { *r.Body.Code = "clm.extra.reviewer" }},
		{"code", func(r *domain.CreateRoleRequest) { *r.Body.Code = "iam.reviewer" }},
		{"code", func(r *domain.CreateRoleRequest) { *r.Body.Code = "clm." + strings.Repeat("a", 97) }},
		{"name", func(r *domain.CreateRoleRequest) { r.Body.Name = nil }},
		{"name", func(r *domain.CreateRoleRequest) { *r.Body.Name = "  " }},
		{"name", func(r *domain.CreateRoleRequest) { *r.Body.Name = strings.Repeat("审", 51) }},
		{"name", func(r *domain.CreateRoleRequest) { *r.Body.Name = string([]byte{255}) }},
		{"name", func(r *domain.CreateRoleRequest) { *r.Body.Name = "private-sentinel\x00" }},
		{"description", func(r *domain.CreateRoleRequest) { *r.Body.Description = strings.Repeat("审", 101) }},
		{"description", func(r *domain.CreateRoleRequest) { *r.Body.Description = "a\x00b" }},
		{"permission_codes", func(r *domain.CreateRoleRequest) { r.Body.PermissionCodes = []string{""} }},
		{"permission_codes", func(r *domain.CreateRoleRequest) { r.Body.PermissionCodes = []string{"iam.role.read"} }},
		{"permission_codes", func(r *domain.CreateRoleRequest) { r.Body.PermissionCodes = []string{"clm.Read"} }},
		{"permission_codes", func(r *domain.CreateRoleRequest) {
			r.Body.PermissionCodes = []string{"clm." + strings.Repeat("a", 142) + ".read"}
		}},
	} {
		t.Run(tc.field, func(t *testing.T) {
			r := shared.RoleCreationRequest()
			tc.edit(&r)
			_, err := r.NormalizeAndValidate()
			var fields cd.FieldErrors
			if !errors.As(err, &fields) || len(fields[tc.field]) == 0 {
				t.Fatal(fields, err)
			}
			for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
				message := fields.Messages(lang)[tc.field][0]
				if message == "" || strings.Contains(message, "private-sentinel") || lang != locale.English && message == fields.Messages(locale.English)[tc.field][0] {
					t.Fatal(lang, message)
				}
			}
		})
	}
	for _, values := range [][]string{nil, {}, {""}, {" "}, {"k", "k"}, {"\tk"}, {"é"}, {"k\x7f"}, {strings.Repeat("k", 201)}} {
		if _, err := domain.ParseRoleCreationKey(values); err == nil {
			t.Fatal(values)
		}
	}
	r := shared.RoleCreationRequest()
	r.Body = domain.CreateRoleBody{}
	_, err := r.NormalizeAndValidate()
	var fields cd.FieldErrors
	if !errors.As(err, &fields) || len(fields) != 3 {
		t.Fatal(fields, err)
	}
}
