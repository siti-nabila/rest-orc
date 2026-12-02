package test_scenarios

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "six precise decision fields and strict safe values", Run: decisions}, {Name: "required exact selectors normalization duplicates and localized fields", Run: queries}}
}
func validDecision(t *testing.T) domain.Decision {
	t.Helper()
	var b struct{ Data domain.Decision }
	if e := json.Unmarshal([]byte(fixtures.AccessDecisionBody), &b); e != nil {
		t.Fatal(e)
	}
	return b.Data
}
func decisions(t *testing.T) {
	d := validDecision(t)
	if e := d.Validate(17); e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(d)
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(b, &fields)
	if len(fields) != 6 || string(fields["allowed"]) != "false" || string(fields["user_id"]) != "17" || string(fields["user_version"]) != `"9007199254740993"` {
		t.Fatal(string(b))
	}
	for _, reason := range []string{domain.ReasonAllowed, domain.ReasonPermissionMissing, domain.ReasonApplicationInactive, domain.ReasonApplicationAccessRequired} {
		for _, allowed := range []bool{false, true} {
			v := d
			v.Reason = reason
			v.Allowed = allowed
			e := v.Validate(17)
			if (e == nil) != (allowed == (reason == domain.ReasonAllowed)) {
				t.Fatal(v, e)
			}
		}
	}
	for _, v := range []string{"1", "9007199254740993", "9223372036854775807"} {
		d.UserVersion = v
		if e := d.Validate(17); e != nil {
			t.Fatal(e)
		}
	}
	for name, mutate := range map[string]func(*domain.Decision){"unknown": func(d *domain.Decision) { d.Reason = "UNKNOWN" }, "wrong user": func(d *domain.Decision) { d.UserID = 18 }, "empty sid": func(d *domain.Decision) { d.SID = "" }, "uppercase": func(d *domain.Decision) { d.SID = strings.ToUpper(d.SID) }, "bad time": func(d *domain.Decision) { d.EvaluatedAt = "not-time" }, "zero time": func(d *domain.Decision) { d.EvaluatedAt = "0001-01-01T00:00:00Z" }, "timestamp overflow": func(d *domain.Decision) { d.EvaluatedAt = "10000-01-01T00:00:00Z" }, "noncanonical time": func(d *domain.Decision) { d.EvaluatedAt = "2026-11-10T15:09:10.123456789+07:00" }} {
		t.Run(name, func(t *testing.T) {
			d := validDecision(t)
			mutate(&d)
			if e := d.Validate(17); !errors.Is(e, common.ErrInternalServerError) {
				t.Fatal(d, e)
			}
		})
	}
	for _, v := range []string{"", "0", "-1", "+1", "01", "9223372036854775808", "18446744073709551616", "１"} {
		d := validDecision(t)
		d.UserVersion = v
		if e := d.Validate(17); !errors.Is(e, common.ErrInternalServerError) {
			t.Fatal(d, e)
		}
	}
	for _, id := range []uint64{0, 2147483648} {
		d := validDecision(t)
		d.UserID = id
		if e := d.Validate(id); e == nil {
			t.Fatal(d)
		}
	}
	d = validDecision(t)
	d.UserID = 2147483647
	if e := d.Validate(d.UserID); e != nil {
		t.Fatal(e)
	}
}
func queries(t *testing.T) {
	valid := domain.Input{"application_code": {"\u2003clm\t"}, "permission_code": {" clm.document.status.update\n"}, "user_id": {"99"}, "namespace": {"iam"}, "fields": {"private"}}
	q, e := domain.ParseQuery(valid)
	if e != nil || q.ApplicationCode != "clm" || q.PermissionCode != "clm.document.status.update" || valid["application_code"][0] != "\u2003clm\t" {
		t.Fatal(q, e)
	}
	valid["application_code"][0] = "iam"
	if q.ApplicationCode != "clm" {
		t.Fatal("input alias")
	}
	for _, in := range []domain.Input{nil, {}, {"application_code": nil, "permission_code": nil}} {
		_, e = domain.ParseQuery(in)
		checkFields(t, e, "application_code", "permission_code")
	}
	for _, key := range []string{"application_code", "permission_code"} {
		for _, bad := range []string{"", " ", "UPPER", "bad*code", "é", "１", "a\x00b", "a\nb", "%63lm", "clm..read", "clm."} {
			in := domain.Input{"application_code": {"clm"}, "permission_code": {"clm.document.read"}}
			in[key] = []string{bad}
			_, e = domain.ParseQuery(in)
			checkFields(t, e, key)
		}
		for _, values := range [][]string{{"clm", "clm"}, {"", ""}, {"one", "two", "three"}} {
			in := domain.Input{"application_code": {"clm"}, "permission_code": {"clm.document.read"}}
			in[key] = values
			_, e = domain.ParseQuery(in)
			checkFields(t, e, key)
		}
	}
	_, e = domain.ParseQuery(domain.Input{"application_code": {"clm"}, "permission_code": {"iam.user.read"}})
	checkFields(t, e, "permission_code")
	app := strings.Repeat("a", 50)
	permission := app + "." + strings.Repeat("b", 97) + ".r"
	q, e = domain.ParseQuery(domain.Input{"application_code": {app}, "permission_code": {permission}})
	if e != nil || len(q.PermissionCode) != 150 {
		t.Fatal(q, e)
	}
	for _, in := range []domain.Input{{"application_code": {app + "a"}, "permission_code": {permission}}, {"application_code": {app}, "permission_code": {permission + "r"}}} {
		_, e = domain.ParseQuery(in)
		if e == nil {
			t.Fatal(in)
		}
	}
	_, e = domain.ParseQuery(domain.Input{"application_code": {"BAD"}, "permission_code": {"BAD"}})
	checkFields(t, e, "application_code", "permission_code")
	q, e = domain.ParseQuery(domain.Input{"application_code": {strings.Repeat(" ", 5000) + "clm"}, "permission_code": {"clm.resource.read"}})
	if e != nil || q.ApplicationCode != "clm" {
		t.Fatal(q, e)
	}
	for _, bad := range []domain.Query{{}, {ApplicationCode: "clm", PermissionCode: "clm.read"}, {ApplicationCode: "clm", PermissionCode: "iam.user.read"}} {
		if _, e := bad.NormalizeAndValidate(); e == nil {
			t.Fatal(bad)
		}
	}
}
func checkFields(t *testing.T, e error, keys ...string) {
	t.Helper()
	var f cd.FieldErrors
	if !errors.As(e, &f) || len(f) != len(keys) {
		t.Fatal(e, keys)
	}
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		for _, key := range keys {
			values := f.Messages(lang)[key]
			if len(values) != 1 || reflect.DeepEqual(values, []string{""}) {
				t.Fatal(lang, key, values)
			}
		}
	}
}
