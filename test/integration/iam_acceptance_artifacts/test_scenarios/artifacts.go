package test_scenarios

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/auth"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type header struct{ Key, Value string }
type item struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Item    []item `json:"item"`
	Request struct {
		Method      string
		URL         string
		Header      []header
		Description string
		Auth        struct{ Type string }
		Body        *struct{ Mode, Raw string }
	}
	Behavior struct {
		DisableCookies  bool
		FollowRedirects bool
		StrictSSL       bool
	} `json:"protocolProfileBehavior"`
}
type step struct {
	ID           string `json:"id"`
	Seq          int    `json:"seq"`
	Operation    string `json:"operation"`
	Actor        string `json:"actor"`
	Status       int    `json:"status"`
	Code         string `json:"code"`
	Owner        string `json:"owner"`
	RoleTarget   bool   `json:"roleTarget"`
	SessionOwned bool   `json:"sessionOwned"`
	Jar          bool   `json:"jar"`
	Key          bool   `json:"key"`
	Version      string `json:"version"`
}
type collection struct {
	Info     struct{ Schema, Name string }
	Item     []item
	Variable []struct {
		Key   string
		Value string
	}
	Event []struct {
		Listen string
		Script struct{ Exec []string }
	}
}

func All() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "IAM profile covers its thirty-five independent operation contracts", Run: inventory},
		{Name: "actors cookies and mutation preconditions are explicit", Run: boundaries},
		{Name: "distributable environment has no private runtime values", Run: environment},
		{Name: "embedded Postman scripts retain static safety guards", Run: scripts},
		{Name: "runbook links operation and scenario evidence", Run: documents},
	}
}
func root() string {
	_, p, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(p), "../../../.."))
}
func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root(), p))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func load(t *testing.T) (collection, []item, map[string]step) {
	t.Helper()
	var c collection
	if err := json.Unmarshal(read(t, "test/acceptance/postman/iam-local.postman_collection.json"), &c); err != nil {
		t.Fatal(err)
	}
	var steps map[string]step
	for _, v := range c.Variable {
		if v.Key == "acceptance_steps" {
			if err := json.Unmarshal([]byte(v.Value), &steps); err != nil {
				t.Fatal(err)
			}
		}
	}
	var items []item
	for _, f := range c.Item {
		if !strings.HasPrefix(f.Name, "LIVE-") {
			t.Fatal("unexpected folder", f.Name)
		}
		items = append(items, f.Item...)
	}
	if len(steps) != len(items) || len(items) < 40 {
		t.Fatal("missing request metadata")
	}
	return c, items, steps
}
func inventory(t *testing.T) {
	c, items, steps := load(t)
	if c.Info.Schema != "https://schema.getpostman.com/json/collection/v2.1.0/collection.json" {
		t.Fatal("unsupported schema")
	}
	expected := map[string]fixtures.IAMOperation{}
	for _, op := range fixtures.IAMOperations() {
		expected[op.ID] = op
	}
	found := map[string]bool{}
	ids := map[string]bool{}
	names := map[string]bool{}
	for i, it := range items {
		s, ok := steps[it.Name]
		if !ok || s.Seq != i || s.ID == "" || ids[it.ID] || names[it.Name] {
			t.Fatal("duplicate or unordered item", it.Name)
		}
		ids[it.ID] = true
		names[it.Name] = true
		if s.Operation == "liveness" {
			if it.Request.Method != "GET" || it.Request.URL != "{{base_url}}/livez" {
				t.Fatal("bad liveness")
			}
			continue
		}
		op, ok := expected[s.Operation]
		if !ok {
			t.Fatal("unsupported operation", s.Operation)
		}
		path := strings.Split(strings.TrimPrefix(it.Request.URL, "{{base_url}}"), "?")[0]
		path = regexp.MustCompile(`\{\{(?:subject|restricted)_id\}\}`).ReplaceAllString(path, ":user_id")
		path = strings.ReplaceAll(path, "{{role_id}}", ":role_id")
		path = strings.ReplaceAll(path, "{{reference_role_id}}", ":role_id")
		path = strings.ReplaceAll(path, "{{session_target}}", ":session_id")
		path = strings.ReplaceAll(path, "{{application_code}}", ":application_code")
		if path != op.Path || it.Request.Method != op.Method {
			t.Errorf("wrong method/path for %s: %s %s", s.ID, it.Request.Method, path)
		}
		for _, ref := range []string{op.Spec, op.Source, op.Scenario} {
			if !strings.Contains(it.Request.Description, ref) {
				t.Error("missing reference", s.ID, ref)
			}
			read(t, ref)
		}
		found[s.Operation] = true
	}
	omitted := map[string]bool{"role-update": true, "role-status": true, "role-permissions": true, "user-roles-grant": true, "user-roles-revoke": true}
	for id := range expected {
		if found[id] == omitted[id] {
			t.Errorf("IAM profile operation coverage differs for %s", id)
		}
	}
	if len(found) != 35 {
		t.Fatal("incomplete operation coverage", len(found))
	}
}
func boundaries(t *testing.T) {
	_, items, steps := load(t)
	for _, it := range items {
		s := steps[it.Name]
		if s.Operation == "me" && s.Status == 401 {
			want := auth.ErrInvalidSession.Code()
			if s.Actor == "public" {
				want = common.ErrUnauthorized.Code()
			}
			if s.Code != want {
				t.Fatalf("session rejection code differs for %s: got %s, want %s", s.ID, s.Code, want)
			}
		}
		h := map[string]string{}
		for _, v := range it.Request.Header {
			key := strings.ToLower(v.Key)
			if _, ok := h[key]; ok {
				t.Fatal("duplicate header", s.ID, key)
			}
			h[key] = v.Value
		}
		if it.Request.Auth.Type != "noauth" || it.Behavior.FollowRedirects || !it.Behavior.StrictSSL {
			t.Fatal("unsafe transport/auth inheritance", s.ID)
		}
		if it.Behavior.DisableCookies == s.Jar {
			t.Fatal("jar mode differs", s.ID)
		}
		if s.Actor == "operator" && !it.Behavior.DisableCookies {
			t.Fatal("operator cookie jar enabled", s.ID)
		}
		if _, ok := h["authorization"]; ok != (s.Actor == "operator" || s.Actor == "subject" || s.Actor == "restricted" || s.Actor == "malformed") {
			t.Fatal("ambiguous bearer mode", s.ID)
		}
		if s.Key != (h["idempotency-key"] == "{{command_key}}") {
			t.Fatal("wrong key source", s.ID)
		}
		if (s.Version != "") != (h["version"] != "") {
			t.Fatal("wrong Version source", s.ID)
		}
		if _, ok := h["x-service-token"]; ok {
			t.Fatal("client caller token leak")
		}
		method := it.Request.Method
		if method != "GET" && method != "HEAD" && s.Status == 200 && !strings.HasPrefix(s.Operation, "role-") && strings.Contains(it.Request.URL, "/users/{{") && s.Owner == "" {
			t.Fatal("unguarded user mutation", s.ID)
		}
		if method != "GET" && strings.Contains(it.Request.URL, "/roles/{{role_id}}") && !s.RoleTarget {
			t.Fatal("unguarded role mutation", s.ID)
		}
		if strings.Contains(it.Request.URL, "{{session_target}}") && !s.SessionOwned {
			t.Fatal("unguarded session target", s.ID)
		}
	}
}
func environment(t *testing.T) {
	var e struct {
		Values []struct {
			Key, Value, Type string
			Enabled          bool
		}
	}
	if err := json.Unmarshal(read(t, "test/acceptance/postman/iam-local.postman_environment.json"), &e); err != nil {
		t.Fatal(err)
	}
	allowed := map[string]string{"execution_mode": "runner", "application_page": "1", "permission_page": "1", "application_code": "iam", "permission_code": "iam.user.read"}
	keys := map[string]bool{}
	for _, v := range e.Values {
		if keys[v.Key] || !v.Enabled {
			t.Fatal("bad environment key", v.Key)
		}
		keys[v.Key] = true
		if v.Value != allowed[v.Key] {
			t.Fatal("runtime value in template", v.Key)
		}
		if strings.Contains(v.Key, "service_token") || strings.Contains(v.Key, "refresh") {
			t.Fatal("server/refresh credential must not enter environment")
		}
		if (strings.Contains(v.Key, "password") || v.Key == "manual_state" || v.Key == "access_token") && v.Type != "secret" {
			t.Fatal("private value not marked secret", v.Key)
		}
	}
	for _, k := range []string{"base_url", "origin", "admin_email", "admin_password", "subject_password", "new_subject_password", "application_code", "permission_code", "manual_state", "access_token"} {
		if !keys[k] {
			t.Fatal("missing required input", k)
		}
	}
}
func scripts(t *testing.T) {
	c, _, steps := load(t)
	var cacheChecks map[string]struct {
		Operation string `json:"operation"`
		NoStore   bool   `json:"noStore"`
	}
	for _, variable := range c.Variable {
		if variable.Key == "acceptance_steps" {
			if err := json.Unmarshal([]byte(variable.Value), &cacheChecks); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name := range steps {
		meta := cacheChecks[name]
		if (meta.Operation == "my-profile" || meta.Operation == "me") && meta.NoStore {
			t.Errorf("%s: own profile/Me contract has no mandatory no-store assertion", name)
		}
		if (meta.Operation == "login" || meta.Operation == "applications") && !meta.NoStore {
			t.Errorf("%s: lifecycle/catalog no-store assertion was removed", name)
		}
	}
	if len(c.Event) != 2 || c.Event[0].Listen != "prerequest" || c.Event[1].Listen != "test" {
		t.Fatal("expected inherited pre-request and test scripts")
	}
	pre := strings.Join(c.Event[0].Script.Exec, "\n")
	post := strings.Join(c.Event[1].Script.Exec, "\n")
	manualPreEnd := strings.Index(pre, "return; // Ordinary Send:")
	manualPostEnd := strings.Index(post, "return; // Preserve the real response;")
	if manualPreEnd < 0 || manualPreEnd > strings.Index(pre, "const meta =") || manualPostEnd < 0 || manualPostEnd > strings.Index(post, "const meta =") {
		t.Fatal("manual mode must exit before acceptance metadata and state checks")
	}
	if strings.Contains(pre[:manualPreEnd], "skipRequest") || strings.Contains(post[:manualPostEnd], "env.set(") {
		t.Fatal("manual Send must neither skip dispatch nor persist response/state values")
	}
	if strings.Count(pre+post, "if (env.get('execution_mode') === 'acceptance') env.set('manual_state'") != 2 {
		t.Fatal("only ordered acceptance Send may persist acceptance state")
	}
	for _, guard := range []string{"pm.execution.skipRequest()", "state.halted = true", "state.ownedUsers.includes", "state.operator.id", "'iam.user.read'", "manual_state"} {
		if !strings.Contains(pre, guard) {
			t.Errorf("missing pre-request safety guard %q", guard)
		}
	}
	for _, guard := range []string{"state.pending === meta.id", "state.cursor === meta.seq", "pm.response.headers.get('Cache-Control') === 'no-store'", "required_permissions", "checkPrivateFields(body)", "value === body.errors && meta.status === 400", "credential exposed in validation message"} {
		if !strings.Contains(post, guard) {
			t.Errorf("missing response safety guard %q", guard)
		}
	}
	safeDiagnostic := "console.error('Acceptance stopped: ' + reason); // Controlled prerequisite reason only; never log inputs, state or responses."
	if strings.Count(pre, safeDiagnostic) != 1 || strings.Index(pre, safeDiagnostic) > strings.Index(pre, "pm.execution.skipRequest()") {
		t.Fatal("safe prerequisite diagnostic must run before skipping the request")
	}
	withoutDiagnostic := strings.Replace(pre, safeDiagnostic, "", 1)
	if regexp.MustCompile(`pm\.(sendRequest|execution\.runRequest)|console\.|collectionVariables\.(set|unset)\(`).MatchString(withoutDiagnostic + post) {
		t.Fatal("hidden requests, unapproved logging or shared state writes in scripts")
	}
}
func documents(t *testing.T) {
	_, _, steps := load(t)
	doc := string(read(t, "docs/iam-live-acceptance.md"))
	evidence := string(read(t, "docs/iam-live-acceptance-evidence.md"))
	for _, s := range steps {
		if !strings.Contains(doc, s.ID) {
			t.Error("scenario missing from guide", s.ID)
		}
	}
	for _, op := range fixtures.IAMOperations() {
		if !strings.Contains(doc, "| "+op.ID+" |") {
			t.Error("operation missing from matrix", op.ID)
		}
	}
	if !strings.Contains(evidence, "NOT_RUN") || !strings.Contains(evidence, "DEP-01") {
		t.Fatal("evidence levels missing")
	}
	for _, p := range []string{"docs/iam-live-acceptance.md", "docs/iam-live-acceptance-evidence.md"} {
		for _, m := range regexp.MustCompile(`\]\(([^)]+)\)`).FindAllStringSubmatch(string(read(t, p)), -1) {
			link := strings.Split(m[1], "#")[0]
			if link == "" || strings.Contains(link, "://") {
				continue
			}
			if _, err := os.Stat(filepath.Join(root(), filepath.Dir(p), link)); err != nil {
				t.Error("broken link", p, link)
			}
		}
	}
}
