package test_scenarios

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Only a finite RPC protocol script: no identity store, policy resolver or persistence.
// Every HTTP step declares its expected RPCs before dispatch; local steps declare none.
type iamStep struct {
	method, bearer, version, key string
	input, output                proto.Message
	failure                      error
}
type iamJourney struct {
	t         *testing.T
	h         *transport
	app       *fiber.App
	mu        sync.Mutex
	steps     []iamStep
	index     int
	parent    context.Context
	original  metadata.MD
	token     string
	errorCode string
}

func newIAMJourney(t *testing.T) *iamJourney {
	t.Helper()
	j := &iamJourney{t: t, original: metadata.Pairs("x-request-id", "iam-journey", "authorization", "Bearer unrelated-parent")}
	parent, cancel := context.WithTimeout(metadata.NewOutgoingContext(context.Background(), j.original.Copy()), time.Minute)
	t.Cleanup(cancel)
	j.parent = parent
	cfg := secureConfig(t)
	j.token = cfg.ServiceToken
	j.h = newTransport(t, cfg, defaultServerTLS(t), func(ctx context.Context, req any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
		j.mu.Lock()
		defer j.mu.Unlock()
		if j.index >= len(j.steps) {
			t.Error("undeclared RPC after workflow boundary")
			return nil, status.Error(codes.Internal, "unexpected call")
		}
		step := j.steps[j.index]
		j.index++
		if info.FullMethod != step.method || !proto.Equal(req.(proto.Message), step.input) {
			t.Error("workflow method/payload differs at step", j.index)
		}
		md, _ := metadata.FromIncomingContext(ctx)
		for k, want := range map[string]string{"x-service-token": cfg.ServiceToken, "authorization": step.bearer, "version": step.version, "idempotency-key": step.key, "x-request-id": "iam-journey", locale.MetadataKey: "en"} {
			expected := []string(nil)
			if want != "" {
				expected = []string{want}
			}
			if !reflect.DeepEqual(md.Get(k), expected) {
				t.Error("workflow metadata differs", j.index, k)
			}
		}
		for _, k := range []string{"cookie", "namespace", "x-service-name", "user_id"} {
			if len(md.Get(k)) != 0 {
				t.Error("untrusted metadata forwarded", k)
			}
		}
		if step.failure != nil {
			return nil, step.failure
		}
		return proto.Clone(step.output), nil
	})
	j.app = shared.NewApp(t, j.h.client, func(c fiber.Ctx) error { c.SetContext(j.parent); return c.Next() })
	t.Cleanup(func() {
		j.mu.Lock()
		complete := j.index == len(j.steps)
		j.mu.Unlock()
		if !complete {
			t.Error("declared workflow not consumed")
		}
		calls, dials := j.h.snapshot()
		deadline, _ := parent.Deadline()
		if len(calls) > 0 && dials != 1 {
			t.Error("workflow did not reuse one connection")
		}
		for _, call := range calls {
			if call.tls != tls.VersionTLS13 || call.deadline.IsZero() || call.deadline.After(deadline) {
				t.Error("workflow TLS/deadline differs")
			}
		}
		after, _ := metadata.FromOutgoingContext(parent)
		if !reflect.DeepEqual(after, j.original) {
			t.Error("parent metadata mutated")
		}
		j.h.close(t)
	})
	return j
}
func (j *iamJourney) expect(steps ...iamStep) {
	j.t.Helper()
	j.mu.Lock()
	defer j.mu.Unlock()
	j.steps = append(j.steps, steps...)
}
func iamMe(bearer string, id int32, restricted bool, permissions ...string) iamStep {
	u := shared.MeUserData()
	u.Id = uint64(id)
	u.MustChangePassword = restricted
	u.Permissions = map[string]bool{}
	for _, permission := range permissions {
		u.Permissions[permission] = true
	}
	return iamStep{method: userv1.UserService_Me_FullMethodName, bearer: bearer, input: &emptypb.Empty{}, output: u}
}
func (j *iamJourney) send(method, path, payload, bearer, version, key string, cookies []*http.Cookie, csrf string, want int) (*http.Response, map[string]json.RawMessage) {
	j.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(payload))
	req.Header.Set("Origin", shared.BrowserOrigin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(locale.HTTPHeader, "en")
	for k, v := range map[string]string{"Authorization": bearer, "Version": version, "Idempotency-Key": key, "X-CSRF-Token": csrf, "X-Service-Token": browserToken, "Namespace": "forged"} {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	res, e := j.app.Test(req, fiber.TestConfig{})
	body := testutils.ResponseBody(j.t, res, e)
	if res.StatusCode != want {
		j.t.Fatalf("workflow %s %s: status %d, want %d; response %s", method, path, res.StatusCode, want, body)
	}
	assertNoSecrets(j.t, body, j.token)
	for _, secret := range []string{"new-password", "private-password", "private-refresh", "rotated-refresh", bearer} {
		if secret != "" && strings.Contains(body, secret) {
			j.t.Error("workflow response leaked a credential")
		}
	}
	if want == 429 || want == 503 {
		testutils.AssertServiceErrorResponse(j.t, res, body, want)
	}
	var envelope struct {
		Code string                     `json:"code"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if want == 200 {
		if e := json.Unmarshal([]byte(body), &envelope); e != nil {
			j.t.Fatal(e)
		}
	} else {
		if !strings.Contains(body, `"data":[]`) {
			j.t.Fatal("unsafe error envelope")
		}
		var failure struct {
			Code string `json:"code"`
		}
		if json.Unmarshal([]byte(body), &failure) != nil {
			j.t.Fatal("invalid error JSON")
		}
		j.errorCode = failure.Code
	}
	j.mu.Lock()
	complete := j.index == len(j.steps)
	j.mu.Unlock()
	if !complete {
		j.t.Fatal("HTTP step did not consume exactly its declared RPCs")
	}
	return res, envelope.Data
}
func iamString(t *testing.T, data map[string]json.RawMessage, key string) string {
	t.Helper()
	var out string
	if json.Unmarshal(data[key], &out) != nil || out == "" {
		t.Fatal("missing string field", key)
	}
	return out
}
func iamObject(t *testing.T, data map[string]json.RawMessage, key string) map[string]json.RawMessage {
	t.Helper()
	var out map[string]json.RawMessage
	if json.Unmarshal(data[key], &out) != nil || out == nil {
		t.Fatal("missing object", key)
	}
	return out
}
func iamID(t *testing.T, data map[string]json.RawMessage, key string) uint64 {
	t.Helper()
	var out uint64
	if json.Unmarshal(data[key], &out) != nil || out == 0 {
		t.Fatal("missing numeric identifier", key)
	}
	return out
}

func iamIssuedCookies(t *testing.T, res *http.Response) {
	t.Helper()
	if len(res.Cookies()) != 2 {
		t.Fatal("session did not issue exactly two cookies")
	}
	for _, c := range res.Cookies() {
		if c.Path != "/api/v1/auth" || c.Domain != "" || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.HttpOnly != (c.Name == "__Secure-refresh") || c.MaxAge <= 0 {
			t.Fatal("issued cookie attributes differ")
		}
	}
}
