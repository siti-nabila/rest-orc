package mvp0_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/rest-orc/internal/app"
	"github.com/siti-nabila/rest-orc/internal/config"
	appfixtures "github.com/siti-nabila/rest-orc/test/app/fixtures"
)

const users = "/users?page=1&limit=20"

// TestMVP0IAM must be driven by the grpc-auth harness using a fresh owned PostgreSQL schema.
// No database configuration or deployment credentials belong in this process.
func TestMVP0IAM(t *testing.T) {
	browser := startBrowserFixture(t)
	h := startREST(t, browser)
	admin := h.login("admin")
	auditor := h.login("auditor")
	operator := h.login("operator")
	multi := h.login("multi")
	member := h.login("member")

	adminMe := h.me(admin)
	assertGrants(t, adminMe, "iam.audit.read", "iam.permission.read", "iam.role.create", "iam.role.permission.update", "iam.role.read", "iam.role.update", "iam.session.read", "iam.session.revoke", "iam.user.application.grant", "iam.user.application.revoke", "iam.user.create", "iam.user.read", "iam.user.role.grant", "iam.user.role.revoke", "iam.user.status.update", "iam.user.update")
	if !slices.Contains(adminMe.RoleCodes, 2) {
		t.Fatal("recovery administrator fixture lacks role 2")
	}
	auditorMe := h.me(auditor)
	assertGrants(t, auditorMe, "iam.audit.read", "iam.permission.read", "iam.role.read", "iam.user.read")
	operatorMe := h.me(operator)
	assertGrants(t, operatorMe, "iam.user.create", "iam.user.read")
	memberMe := h.me(member)
	assertGrants(t, memberMe)
	target := fmt.Sprintf("/users/%d", memberMe.ID)

	baseline := h.list(admin)
	for _, actor := range []string{auditor, operator} {
		if !bytes.Equal(h.list(actor), baseline) {
			t.Fatal("ListUsers returned different data for equivalent read grants")
		}
		h.request(http.MethodHead, users, actor, "", "", "", 200, "")
	}
	for _, path := range []string{"/roles?application_code=iam", "/permissions?application_code=iam"} {
		h.request(http.MethodGet, path, auditor, "", "", "", 200, "SS")
	}
	h.assertSeedHistory(auditor)
	h.request(http.MethodGet, "/audit-logs", member, "", "", "", 403, "FB")
	h.request(http.MethodPost, "/roles", auditor, `{"application_code":"iam","code":"iam.mvp0_operator","name":"MVP0 operator","permission_codes":[]}`, "", "auditor-denied", 403, "FB")
	h.request(http.MethodGet, users, member, "", "", "", 403, "FB")
	h.request(http.MethodHead, users, member, "", "", "", 403, "")
	browser.check(h, "initial", operator, member)
	t.Log("HTTP GET/HEAD parity: admin, auditor, operator succeed; Member denied")

	created := decode[roleResult](t, h.request(http.MethodPost, "/roles", admin,
		`{"application_code":" iam ","code":" iam.mvp0_operator ","name":" MVP0 operator ","permission_codes":["iam.user.create","iam.user.read"]}`, "", "role-create", 200, "SS"))
	role := created.Role
	if role.ID == 0 || role.RoleCode <= 2 || role.Code != "iam.mvp0_operator" || role.Name != "MVP0 operator" || role.ApplicationCode != "iam" || role.Status != "ACTIVE" || role.IsSystem || role.Version != "1" || len(created.Permissions) != 2 || created.Permissions[0].Code != "iam.user.create" || created.Permissions[1].Code != "iam.user.read" {
		t.Fatal("unexpected custom IAM creation result")
	}
	rolePath := fmt.Sprintf("/roles/%d", role.ID)
	updated := decode[roleResult](t, h.request(http.MethodPatch, rolePath, admin, `{"name":"MVP0 updated"}`, role.Version, "role-update", 200, "SS"))
	if !updated.Changed || updated.Role.ID != role.ID || updated.Role.Name != "MVP0 updated" || updated.Role.Version != "2" {
		t.Fatal("custom role update did not advance exactly one version")
	}
	h.request(http.MethodPatch, rolePath, admin, `{"name":"MVP0 updated"}`, role.Version, "role-stale", 409, "VC")

	// The delegate holds both custom-role grants, but only one of the Auditor's four.
	assertGrants(t, h.me(multi), "iam.user.create", "iam.user.read", "iam.user.role.grant", "iam.user.role.revoke")
	assignment := fmt.Sprintf(`{"role_ids":["%d"],"reason":"Synthetic test assignment"}`, role.ID)
	h.request(http.MethodPost, target+"/roles/grant", multi, fmt.Sprintf(`{"role_ids":["%d"],"reason":"Synthetic test assignment"}`, auditorMe.roleID(t, "iam.auditor")), memberMe.Version, "subset-denied", 403, "FB")
	granted := h.request(http.MethodPost, target+"/roles/grant", multi, assignment, memberMe.Version, "member-grant", 200, "SS")
	grant := decode[assignmentResult](t, granted)
	assertAssignment(t, grant, memberMe.ID, role.ID, memberMe.Version)
	if replay := h.request(http.MethodPost, target+"/roles/grant", multi, assignment, memberMe.Version, "member-grant", 200, "SS"); !bytes.Equal(replay, granted) {
		t.Fatal("grant replay did not return original result")
	}
	h.request(http.MethodPost, target+"/roles/grant", multi, strings.Replace(assignment, "assignment", "conflict", 1), memberMe.Version, "member-grant", 409, "IC")

	memberWithRole := h.me(member)
	assertGrants(t, memberWithRole, "iam.user.create", "iam.user.read")
	if memberWithRole.roleID(t, role.Code) != role.ID || memberWithRole.Version != grant.Version || !bytes.Equal(h.list(member), baseline) {
		t.Fatal("same Member session did not gain read parity after role assignment")
	}
	h.request(http.MethodHead, users, member, "", "", "", 200, "")
	browser.check(h, "parity", operator, member)
	h.request(http.MethodGet, target, member, "", "", "", 200, "SS")
	h.request(http.MethodPatch, target+"/profile", member, `{"name":"Forbidden edit"}`, grant.Version, "member-update-denied", 403, "FB")
	h.request(http.MethodPost, target+"/applications/clm/grant", member, assignment, grant.Version, "member-app-denied", 403, "FB")

	createdUser := decode[struct {
		User struct {
			ID                 uint64            `json:"id"`
			Status             string            `json:"status"`
			MustChangePassword bool              `json:"must_change_password"`
			Roles              []roleRef         `json:"roles"`
			Applications       []json.RawMessage `json:"application_access"`
		} `json:"user"`
	}](t, h.request(http.MethodPost, "/users", member,
		fmt.Sprintf(`{"email":"mvp0-created@example.test","password":"secret12","name":"MVP Created","phone":"812345678901","country_code":"62","role_ids":["%d"],"permissions":{"iam.role.create":true},"application_access":["clm"]}`, role.ID), "", "member-create-user", 200, "SS")).User
	if createdUser.ID == 0 || createdUser.Status != "PENDING" || !createdUser.MustChangePassword || len(createdUser.Roles) != 1 || createdUser.Roles[0].Code != "iam.member" || len(createdUser.Applications) != 0 {
		t.Fatal("user creation did not preserve pending, restricted, Member-only baseline")
	}
	t.Log("Custom IAM create/update, delegation denial, grant replay/conflict, Member-only user creation passed")

	cleared := decode[roleResult](t, h.request(http.MethodPut, rolePath+"/permissions", admin, `{"permissions":{"codes":[]},"reason":"Synthetic mapping removal"}`, updated.Role.Version, "role-clear", 200, "SS"))
	if !cleared.Changed || cleared.Role.ID != role.ID || cleared.Role.Version != "3" || len(cleared.Permissions) != 0 {
		t.Fatal("custom IAM mapping removal did not advance exactly one version")
	}
	stillAssigned := h.me(member)
	assertGrants(t, stillAssigned)
	if stillAssigned.Version != grant.Version || stillAssigned.roleID(t, role.Code) != role.ID {
		t.Fatal("mapping removal unexpectedly changed user version or assignment")
	}
	h.request(http.MethodGet, users, member, "", "", "", 403, "FB")
	h.request(http.MethodHead, users, member, "", "", "", 403, "")
	browser.check(h, "revoked", "", member)

	revoked := decode[assignmentResult](t, h.request(http.MethodPost, target+"/roles/revoke", multi, assignment, grant.Version, "member-revoke", 200, "SS"))
	assertAssignment(t, revoked, memberMe.ID, role.ID, grant.Version)
	afterRevoke := h.me(member)
	assertGrants(t, afterRevoke)
	for _, assigned := range afterRevoke.Roles {
		if assigned.RoleID == role.ID && assigned.Status == "ACTIVE" {
			t.Fatal("revoked custom role remains assigned")
		}
	}
	if afterRevoke.Version != revoked.Version {
		t.Fatal("Me did not observe assignment revocation")
	}
	disabled := decode[struct {
		RoleID  uint64 `json:"role_id"`
		Status  string `json:"status"`
		Version string `json:"version"`
		Changed bool   `json:"changed"`
	}](t, h.request(http.MethodPatch, rolePath+"/status", admin, `{"status":"DISABLED","reason":"Synthetic role disable"}`, cleared.Role.Version, "role-disable", 200, "SS"))
	if disabled.RoleID != role.ID || disabled.Status != "DISABLED" || disabled.Version != "4" || !disabled.Changed {
		t.Fatal("unexpected custom IAM disable result")
	}

	h.auditCount(auditor, "role", role.ID, "ROLE_CREATED", 1)
	h.auditCount(auditor, "role", role.ID, "ROLE_UPDATED", 2)
	h.auditCount(admin, "role", role.ID, "ROLE_PERMISSIONS_CHANGED", 1)
	h.auditCount(admin, "user", memberMe.ID, "USER_ROLES_GRANTED", 1)
	h.auditCount(admin, "user", memberMe.ID, "USER_ROLES_REVOKED", 1)
	h.auditCount(admin, "user", createdUser.ID, "USER_CREATED", 1)
	t.Log("Same-session loss of read, assignment revoke, role disable and seven success audits verified via REST")
}

type rest struct {
	t      *testing.T
	client *http.Client
	base   string
	origin string
}

func startREST(t *testing.T, browser *browserFixture) rest {
	t.Helper()
	target, ca := os.Getenv("MVP0_IAM_GRPC_TARGET"), os.Getenv("MVP0_IAM_GRPC_CA_FILE")
	token := os.Getenv("MVP0_IAM_GRPC_SERVICE_TOKEN")
	if target == "" && ca == "" && token == "" {
		t.Skip("run from the isolated grpc-auth PostgreSQL harness")
	}
	host, port, err := net.SplitHostPort(target)
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || portErr != nil || portNumber == 0 || host != "127.0.0.1" || ca == "" {
		t.Fatal("MVP0 requires a 127.0.0.1 gRPC endpoint and fixture CA file")
	}
	if token == "" {
		// grpc-auth tests/shared/fixtures.ServiceToken(1) uses these synthetic bytes.
		token = base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
	}
	cfg := appfixtures.ValidConfig()
	if browser != nil {
		cfg.Browser.AllowedOrigins = []string{browser.allowed}
	}
	cfg.Clients.AuthGRPC.Target = target
	cfg.Clients.AuthGRPC.ServiceToken = token
	cfg.Clients.AuthGRPC.TLS = config.TLSConfig{Enabled: true, ServerName: "auth.test", CAFile: ca}
	application, err := app.New(cfg)
	if err != nil {
		t.Fatal("failed to initialize REST app with fixture TLS configuration")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		_ = application.Close()
		t.Fatal("failed to bind REST loopback listener")
	}
	base := "http://" + listener.Addr().String()
	if browser != nil {
		base = "https://localhost:" + strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
		listener = browser.https(listener)
	}
	done := make(chan error, 1)
	go func() {
		done <- application.HTTPServer.Listener(listener, fiber.ListenConfig{DisableStartupMessage: true})
	}()
	client := &http.Client{Transport: &http.Transport{}, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	t.Cleanup(func() {
		client.CloseIdleConnections()
		if err := application.Close(); err != nil {
			t.Error("failed to close REST app")
		}
		_ = listener.Close()
		if err := <-done; err != nil {
			t.Error("REST listener failed")
		}
	})
	return rest{t: t, client: client, base: base + "/api/v1", origin: cfg.Browser.AllowedOrigins[0]}
}

func (h rest) request(method, path, token, body, version, key string, wantStatus int, wantCode string) json.RawMessage {
	h.t.Helper()
	req, err := http.NewRequest(method, h.base+path, strings.NewReader(body))
	if err != nil {
		h.t.Fatal("failed to construct fixture HTTP request")
	}
	req.Header.Set("Origin", h.origin)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if version != "" {
		req.Header.Set("Version", version)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := h.client.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: HTTP request failed", method, path)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		h.t.Fatalf("%s %s: HTTP body read failed", method, path)
	}
	var envelope struct {
		Code string          `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if method != http.MethodHead && json.Unmarshal(raw, &envelope) != nil {
		h.t.Fatalf("%s %s: invalid response envelope (status %d)", method, path, res.StatusCode)
	}
	if res.StatusCode != wantStatus || envelope.Code != wantCode {
		// Never print response bodies, headers, credentials or arbitrary error text.
		h.t.Fatalf("%s %s (command %q): status %d (want %d), expected envelope code %q matches: %t", method, path, key, res.StatusCode, wantStatus, wantCode, envelope.Code == wantCode)
	}
	if res.Header.Get("Access-Control-Allow-Origin") != h.origin || (path != "/users/login" && len(res.Header.Values("Set-Cookie")) != 0) {
		h.t.Fatalf("%s %s: CORS or unexpected cookie effect", method, path)
	}
	if method == http.MethodHead && len(raw) != 0 || method != http.MethodHead && wantStatus >= 400 && string(envelope.Data) != "[]" {
		h.t.Fatalf("%s %s: unexpected response data", method, path)
	}
	return envelope.Data
}

func decode[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal("unexpected JSON response shape")
	}
	return result
}

func (h rest) login(actor string) string {
	h.t.Helper()
	out := decode[struct {
		Token              string `json:"token"`
		TokenType          string `json:"token_type"`
		MustChangePassword bool   `json:"must_change_password"`
	}](h.t, h.request(http.MethodPost, "/users/login", "", `{"email":"iam-`+actor+`@example.test","password":"secret12"}`, "", "", 200, "SS"))
	if out.Token == "" || out.TokenType != "Bearer" || out.MustChangePassword {
		h.t.Fatalf("fixture %s did not receive an unrestricted session", actor)
	}
	return out.Token
}

func (h rest) list(token string) json.RawMessage {
	h.t.Helper()
	raw := h.request(http.MethodGet, users, token, "", "", "", 200, "SS")
	page := decode[struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}](h.t, raw)
	if len(page.Items) < 5 || page.Total != len(page.Items) {
		h.t.Fatal("ListUsers did not return the synthetic users")
	}
	return raw
}

type roleRef struct {
	RoleID uint64 `json:"role_id"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

type me struct {
	ID                 uint64          `json:"id"`
	Version            string          `json:"version"`
	RoleCodes          []int32         `json:"role_codes"`
	Roles              []roleRef       `json:"roles"`
	Permissions        map[string]bool `json:"permissions"`
	MustChangePassword bool            `json:"must_change_password"`
}

func (h rest) me(token string) me {
	h.t.Helper()
	return decode[me](h.t, h.request(http.MethodGet, "/me", token, "", "", "", 200, "SS"))
}

func (m me) roleID(t *testing.T, code string) uint64 {
	t.Helper()
	for _, role := range m.Roles {
		if role.Code == code && role.Status == "ACTIVE" && role.RoleID != 0 {
			return role.RoleID
		}
	}
	t.Fatalf("active fixture role %s not found", code)
	return 0
}

func assertGrants(t *testing.T, actor me, grants ...string) {
	t.Helper()
	want := make(map[string]bool, len(grants))
	for _, grant := range grants {
		want[grant] = true
	}
	if actor.ID == 0 || actor.Version == "" || actor.MustChangePassword || actor.Permissions == nil || !maps.Equal(actor.Permissions, want) {
		t.Fatal("unexpected Me identity, restriction or permissions")
	}
	if len(grants) != 16 && slices.Contains(actor.RoleCodes, 2) {
		t.Fatal("non-admin fixture holds role 2")
	}
}

type roleResult struct {
	Role struct {
		ID              uint64 `json:"id"`
		RoleCode        int32  `json:"role_code"`
		Code            string `json:"code"`
		Name            string `json:"name"`
		ApplicationCode string `json:"application_code"`
		Status          string `json:"status"`
		Version         string `json:"version"`
		IsSystem        bool   `json:"is_system"`
	} `json:"role"`
	Permissions []struct {
		Code string `json:"code"`
	} `json:"permissions"`
	Changed bool `json:"changed"`
}

type assignmentResult struct {
	UserID         uint64   `json:"user_id"`
	Version        string   `json:"version"`
	ChangedRoleIDs []uint64 `json:"changed_role_ids"`
	Changed        bool     `json:"changed"`
}

func assertAssignment(t *testing.T, got assignmentResult, user, role uint64, previous string) {
	t.Helper()
	v, err := strconv.ParseUint(previous, 10, 64)
	if err != nil || got.Version != strconv.FormatUint(v+1, 10) || got.UserID != user || !got.Changed || !slices.Equal(got.ChangedRoleIDs, []uint64{role}) {
		t.Fatal("assignment did not advance exactly one version for the selected role and user")
	}
}

func (h rest) auditCount(token, target string, id uint64, action string, want int) {
	h.t.Helper()
	page := decode[struct {
		Total int `json:"total"`
		Items []struct {
			Action     string `json:"action"`
			TargetType string `json:"target_type"`
			TargetID   string `json:"target_id"`
		} `json:"items"`
	}](h.t, h.request(http.MethodGet, fmt.Sprintf("/audit-logs?target_type=%s&target_id=%d&action=%s", target, id, action), token, "", "", "", 200, "SS"))
	if page.Total != want || len(page.Items) != want {
		h.t.Fatalf("%s audit count = %d; want %d", action, page.Total, want)
	}
	for _, item := range page.Items {
		if item.Action != action || item.TargetType != target || item.TargetID != strconv.FormatUint(id, 10) {
			h.t.Fatalf("%s audit does not match selected target", action)
		}
	}
}
