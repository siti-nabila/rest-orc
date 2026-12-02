package test_scenarios

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "permission exact safe JSON views and int64 totals", Run: schemas}, {Name: "permission accepted query boundaries canonicalization and ownership", Run: validQueries}, {Name: "permission invalid fields duplicates unsupported controls and locales", Run: invalidQueries}}
}
func schemas(t *testing.T) {
	for _, tc := range []struct {
		v      any
		n      int
		checks map[string]string
	}{
		{domain.Permission{ID: 7, ApplicationID: 5, ApplicationCode: "clm", Code: "clm.document.read", Description: " Legacy\té "}, 5, map[string]string{"id": "7", "code": `"clm.document.read"`, "application_id": "5"}},
		{domain.PermissionOption{Value: "clm.document.read", Label: "clm.document.read - Read documents"}, 2, map[string]string{"value": `"clm.document.read"`}},
		{domain.PermissionPage[domain.Permission]{Items: []domain.Permission{}, Total: 9223372036854775807}, 8, map[string]string{"total": "9223372036854775807", "items": "[]", "has_next": "false", "has_prev": "false"}},
	} {
		b, e := json.Marshal(tc.v)
		var m map[string]json.RawMessage
		if e != nil || json.Unmarshal(b, &m) != nil || len(m) != tc.n {
			t.Fatal(string(b), e)
		}
		for k, w := range tc.checks {
			if string(m[k]) != w {
				t.Fatal(k, string(b))
			}
		}
	}
}
func validQueries(t *testing.T) {
	q, e := domain.ParsePermissionListQuery(nil)
	if e != nil || q.Page != 1 || q.Limit != 20 || q.ApplicationCode != "" {
		t.Fatal(q, e)
	}
	for _, row := range []struct{ k, v string }{{"page", "1"}, {"page", "2147483647"}, {"page", "0001"}, {"limit", "00100"}, {"limit", "1"}, {"keyword", strings.Repeat("x", 200)}, {"keyword", " \t\n\v\f\r"}, {"last_id", strings.Repeat("é", 1024)}, {"last_id", " opaque+/=% "}, {"last_id", ""}, {"application_code", "clm"}, {"application_code", "a"}, {"application_code", "a" + strings.Repeat("0", 49)}, {"keyword", "  app\t\n name "}} {
		t.Run(row.k+"/"+row.v, func(t *testing.T) {
			input := domain.PermissionListInput{row.k: {row.v}, "namespace": {"forged"}, "user_id": {"99"}}
			before, _ := json.Marshal(input)
			got, e := domain.ParsePermissionListQuery(input)
			if e != nil || got.Validate() != nil {
				t.Fatal(got, e)
			}
			if row.k == "keyword" && strings.TrimSpace(row.v) == "" && got.Keyword != "" {
				t.Fatal(got)
			}
			if row.k == "keyword" && strings.Contains(row.v, "app") && got.Keyword != "app name" {
				t.Fatal(got)
			}
			if row.k == "last_id" && got.LastID != row.v {
				t.Fatal("cursor changed")
			}
			after, _ := json.Marshal(input)
			if string(before) != string(after) {
				t.Fatal("input mutated")
			}
		})
	}
}
func invalidQueries(t *testing.T) {
	bad := func(input domain.PermissionListInput, keys ...string) {
		t.Helper()
		_, e := domain.ParsePermissionListQuery(input)
		var f cd.FieldErrors
		if !errors.As(e, &f) || len(f) != len(keys) {
			t.Fatal(input, f, e)
		}
		for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
			m := f.Messages(lang)
			for _, k := range keys {
				if len(m[k]) == 0 || m[k][0] == "" || strings.Contains(m[k][0], "private-sentinel") || lang != locale.English && m[k][0] == f.Messages(locale.English)[k][0] {
					t.Fatal(lang, k, m)
				}
			}
		}
	}
	for _, key := range []string{"page", "limit", "last_id", "keyword", "application_code"} {
		for _, values := range [][]string{nil, {}, {"1", "1"}} {
			bad(domain.PermissionListInput{key: values}, key)
		}
	}
	for _, key := range []string{"page", "limit"} {
		for _, raw := range []string{"", "0", "-1", "+1", " 1", "1 ", "1.2", "１", "2147483648", "99999999999999999999"} {
			bad(domain.PermissionListInput{key: {raw}}, key)
		}
	}
	bad(domain.PermissionListInput{"limit": {"101"}}, "limit")
	for _, raw := range []string{"", "CLM", " clm", "clm ", "1clm", "clm-app", "é", strings.Repeat("a", 51)} {
		bad(domain.PermissionListInput{"application_code": {raw}}, "application_code")
	}

	for _, raw := range []string{"é", "x\x00", "x\x7f", "x\x08", strings.Repeat("x", 201)} {
		bad(domain.PermissionListInput{"keyword": {raw}}, "keyword")
	}
	bad(domain.PermissionListInput{"last_id": {strings.Repeat("x", 2049)}}, "last_id")
	for _, key := range []string{"fields", "sort", "search", "search_fields", "search_mode", "statuses", "code", "created_from", "created_to", "updated_from", "updated_to"} {
		bad(domain.PermissionListInput{key: {""}}, key)
	}
	bad(domain.PermissionListInput{"page": {"0"}, "limit": {"101"}, "application_code": {"CLM"}, "keyword": {"private-sentinel\x00"}}, "page", "limit", "application_code", "keyword")
	for _, mutate := range []func(*domain.PermissionListQuery){func(q *domain.PermissionListQuery) { q.Page = 0 }, func(q *domain.PermissionListQuery) { q.Limit = 0 }, func(q *domain.PermissionListQuery) { q.Limit = 101 }, func(q *domain.PermissionListQuery) { q.Keyword = "é" }, func(q *domain.PermissionListQuery) { q.LastID = strings.Repeat("x", 2049) }, func(q *domain.PermissionListQuery) { q.ApplicationCode = "CLM" }} {
		q, _ := domain.ParsePermissionListQuery(nil)
		mutate(&q)
		if q.Validate() == nil {
			t.Fatal(q)
		}
	}
}
