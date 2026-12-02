package test_scenarios

import (
	"context"
	"crypto/tls"
	"reflect"
	"testing"
	"testing/synctest"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "iam failed intermediate step preserves stop boundary", Run: iamFailedIntermediateJourney},
		{Name: "iam browser login rotation denial and logout journey", Run: iamBrowserJourney},
		{Name: "iam policy grant evaluation disable revoke and audit journey", Run: iamPolicyJourney},
		{Name: "iam registration activation and fresh login journey", Run: iamRegistrationJourney},
		{Name: "iam admin-created restricted user password and fresh login journey", Run: iamRestrictedJourney},
		{Name: "evaluation mixed concurrent decisions metadata and existing features", Run: evaluationWireConcurrent},
		{Name: "evaluation exact generated TLS method payload and outcomes", Run: evaluationWireOutcomes},
		{Name: "evaluation localized safe registered structured retry and fallback errors", Run: evaluationWireErrors},
		{Name: "evaluation bounded ended contexts and cleanup", Run: evaluationWireContext},
		{Name: "audit mixed concurrent selectors snapshots errors and existing flows", Run: auditWireConcurrent},
		{Name: "audit generated TLS payload authority and outcomes", Run: auditWireOutcomes},
		{Name: "audit localized registered structured retry and fallback errors", Run: auditWireErrors},
		{Name: "audit bounded ended contexts and cleanup", Run: auditWireContext},
		{Name: "effective permission mixed concurrent users roles catalogs and public isolation", Run: effectiveWireConcurrent},
		{Name: "effective permission localized structured retry fallback and registered errors", Run: effectiveWireErrors},
		{Name: "effective permission generated SDK secure payloads defaults and safe outcomes", Run: effectiveWireOutcomes},
		{Name: "effective permission bounded context cancellation and cleanup", Run: effectiveWireContext},
		{Name: "role permissions concurrent clear no-op replay conflict and existing flows", Run: rolePermissionReplacementWireConcurrent},
		{Name: "role permissions exact TLS payload authority and constructor defaults", Run: rolePermissionReplacementWireOutcomes},
		{Name: "role permissions bounded cancellation deadlines and cleanup", Run: rolePermissionReplacementWireContext},
		{Name: "role permissions protected roles registered sets and version conflicts", Run: rolePermissionReplacementWireBusiness},
		{Name: "role permissions safe encoded locales retry and fallback", Run: rolePermissionReplacementWireErrors},
		{Name: "role status concurrent status no-op replay conflicts and existing flows", Run: roleStatusWireConcurrent},
		{Name: "role status exact TLS payload authority and constructor defaults", Run: roleStatusWireOutcomes},
		{Name: "role status bounded deadline cancellation and cleanup", Run: roleStatusWireContext},
		{Name: "role status protected roles version and replay errors", Run: roleStatusWireBusiness},
		{Name: "role status encoded locales retry and unknown-reason fallback", Run: roleStatusWireErrors},
		{Name: "role update mixed concurrent update replay conflict creation and read isolation", Run: roleUpdateWireConcurrent},
		{Name: "role update exact TLS method payload and constructor defaults", Run: roleUpdateWireOutcomes},
		{Name: "role update deadline cancellation and cleanup", Run: roleUpdateWireContext},
		{Name: "role update protected role version and replay business errors", Run: roleUpdateWireBusiness},
		{Name: "role update encoded locales retry and fallback", Run: roleUpdateWireErrors},
		{Name: "role creation mixed concurrent command replay conflict and read isolation", Run: roleCreationWireConcurrent},
		{Name: "role creation encoded backend eligibility replay and duplicate failures", Run: roleCreationWireBusiness},
		{Name: "role creation exact TLS method payload defaults and failures", Run: roleCreationWireOutcomes},
		{Name: "role creation bounded contexts cancellation and no retry", Run: roleCreationWireContext},
		{Name: "role creation encoded localized fields retry and unknown reason", Run: roleCreationWireErrors},
		{Name: "permission catalog encoded structured errors and unknown reason locales", Run: permissionWireErrors},
		{Name: "permission catalog mixed concurrent wire isolation", Run: permissionWireConcurrent},
		{Name: "permission catalog exact TLS wire default SDK and outcomes", Run: permissionWireOutcomes},
		{Name: "permission catalog bounded wire deadlines and cancellation", Run: permissionWireContext},
		{Name: "application catalog mixed concurrent wire isolation", Run: applicationWireConcurrent},
		{Name: "application catalog exact TLS wire default SDK and outcomes", Run: applicationWireOutcomes},
		{Name: "application catalog bounded wire deadlines and cancellation", Run: applicationWireContext},
		{Name: "mixed role catalog and existing user public session concurrent isolation", Run: roleWireConcurrent},
		{Name: "assignment mixed concurrent wire isolation", Run: assignmentWireConcurrent},
		{Name: "assignment exact wire TLS outcomes", Run: assignmentWireOutcomes},
		{Name: "application access mixed concurrent isolation", Run: accessWireConcurrent},
		{Name: "application access exact wire TLS outcomes", Run: accessWireOutcomes},
		{Name: "application access bounded wire contexts", Run: accessWireContext},
		{Name: "assignment bounded wire contexts", Run: assignmentWireContext},
		{Name: "role catalog generated SDK exact wire TLS outcomes", Run: roleWireOutcomes},
		{Name: "role reads bounded deadline cancellation ended contexts", Run: roleWireContext},
		{Name: "mixed creation replay conflict public profile detail status and sessions isolation", Run: creationWireConcurrent},
		{Name: "creation TLS exact payload authority outcomes and default SDK", Run: creationWireOutcomes},
		{Name: "creation bounded deadlines cancellation and ended contexts", Run: creationWireContext},
		{Name: "concurrent target profile no-op self profile detail status sessions public and users", Run: targetProfileWireConcurrent},
		{Name: "target profile generated SDK secure payload optional key and no-op", Run: targetProfileWireOutcomes},
		{Name: "target profile bounded deadlines cancellation and ended contexts", Run: targetProfileWireContext},
		{Name: "concurrent status detail sessions public auth and users stay isolated", Run: statusWireConcurrent},
		{Name: "user status generated SDK secure payload and outcomes", Run: statusWireOutcomes},
		{Name: "user status bounded deadlines cancellation and ended contexts", Run: statusWireContext},
		{Name: "concurrent detail admin self public auth and users stay isolated", Run: detailWireConcurrent},
		{Name: "user detail generated SDK exact payload secure context and failures", Run: detailWireOutcomes},
		{Name: "user detail bounded deadlines cancellation and no dispatch on ended context", Run: detailWireContext},
		{Name: "mixed concurrent admin self public auth and ListUsers stay isolated", Run: adminSessionsWireConcurrent},
		{Name: "admin session generated SDK TLS metadata and outcomes", Run: adminSessionsWireOutcomes},
		{Name: "admin session deadlines and cancellation", Run: adminSessionsWireContext},
		{Name: "self-session HTTP wire uses exact SDK methods and authoritative outcomes", Run: mySessionsWireOutcomes},
		{Name: "self-session wire deadlines cancellation and no retry", Run: mySessionsWireContext},
		{Name: "concurrent self-session and Me isolate owners metadata and cookies", Run: mySessionsWireConcurrent},
		{Name: "session wire deadlines and cancellation have no retries or browser effects", Run: sessionWireContext},
		{Name: "mixed concurrent refresh logout and Me remain isolated on one connection", Run: sessionWireConcurrent},
		{Name: "session SDK wire preserves exact proof mode method errors and secure context", Run: sessionWireOutcomes},
		{Name: "password HTTP uses generated SDK exact credentials and one secure connection", Run: passwordWireOutcomes},
		{Name: "password HTTP preserves bounded deadlines and cancellation without cleanup on failure", Run: passwordWireContext},
		{Name: "concurrent password credentials metadata results and cookies stay isolated", Run: passwordWireConcurrent},
		{Name: "profile HTTP dispatches generated SDK with exact mask and one secure shared connection", Run: profileWireOutcomes},
		{Name: "profile HTTP preserves bounded deadlines cancellation and cleanup", Run: profileWireContext},
		{Name: "concurrent profile requests isolate caller payload and metadata", Run: profileWireConcurrent},
		{Name: "Me HTTP uses one secure snapshot for non-admin and restricted users", Run: meHTTPSnapshots},
		{Name: "Me HTTP obtains fresh snapshots on one connection", Run: meHTTPFreshSnapshots},
		{Name: "Me HTTP missing bearer performs no RPC", Run: meHTTPMissingBearer},
		{Name: "Me HTTP failures preserve safe status locale and retry guidance", Run: meHTTPErrors},
		{Name: "Me HTTP retains request context deadlines and cancellation", Run: meHTTPContext},
		{Name: "Me HTTP concurrent snapshots and metadata stay isolated", Run: meHTTPConcurrent},
		{Name: "secure HTTP pipeline preserves public routes and caller identity", Run: secureHTTPOutcomes},
		{Name: "secure HTTP pipeline preserves downstream denials and conflicts", Run: secureHTTPErrors},
		{Name: "request deadlines and cancellation remain bounded", Run: contextBoundaries},
		{Name: "concurrent credentials remain isolated on one connection", Run: concurrentCredentials},
		{Name: "credentials change only on explicit client reconstruction", Run: credentialRotation},
		{Name: "TLS authentication rejects untrusted peers and downgrades", Run: tlsBoundaries},
		{Name: "conflicting service metadata fails before dispatch", Run: conflictingCredentials},
		{Name: "every auth RPC sends one server credential over TLS", Run: credentialsOnEveryRPC},
	}
}

func credentialsOnEveryRPC(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := secureConfig(t)
		h := newTransport(t, cfg, defaultServerTLS(t), nil)
		defer h.close(t)
		request := &userv1.AuthRequest{Email: " User@Example.COM ", Password: "valid-password"}
		public := metadata.NewOutgoingContext(context.Background(), metadata.Pairs(locale.MetadataKey, "id-ID", "x-request-id", "public-request"))
		for index, invoke := range []func(context.Context, *userv1.AuthRequest) (*userv1.UserTokenResponse, error){h.client.Register, h.client.Login} {
			got, err := invoke(public, request)
			if err != nil || index == 0 && (got.GetToken() != "" || got.GetRegistrationId() != 17 || got.GetRegistrationStatus() != "PENDING") || index == 1 && got.GetToken() != "login-token" {
				t.Fatalf("public RPC failed: %v", err)
			}
		}
		md := metadata.Pairs("authorization", "Bearer user-test", locale.MetadataKey, "zh-CN", "x-request-id", "protected-request")
		ctx := metadata.NewOutgoingContext(context.Background(), md)
		me, err := h.client.Me(ctx)
		if err != nil || me.GetId() != 17 {
			t.Fatal("Me response mapping changed")
		}
		list, err := h.client.ListUsers(ctx, &userv1.ListUsersRequest{})
		if err != nil || list.GetTotal() != 1 {
			t.Fatal("ListUsers response mapping changed")
		}
		calls, dials := h.snapshot()
		if len(calls) != 4 || dials != 1 {
			t.Fatalf("RPCs/dials = %d/%d, want 4/1", len(calls), dials)
		}
		methods := []string{userv1.UserService_Register_FullMethodName, userv1.UserService_Login_FullMethodName, userv1.UserService_Me_FullMethodName, userv1.UserService_ListUsers_FullMethodName}
		for i, got := range calls {
			if got.method != methods[i] || got.tls != tls.VersionTLS13 || !reflect.DeepEqual(got.metadata.Get("x-service-token"), []string{cfg.ServiceToken}) {
				t.Error("method, negotiated TLS or service credential differs")
			}
			if got.deadline.IsZero() {
				t.Error("RPC has no configured deadline")
			}
			if i < 2 {
				if len(got.metadata.Get("authorization")) != 0 || !proto.Equal(got.request.(*userv1.AuthRequest), request) {
					t.Error("public RPC invented a bearer or changed raw arguments")
				}
				assertMetadata(t, got.metadata, locale.MetadataKey, "id-ID")
				assertMetadata(t, got.metadata, "x-request-id", "public-request")
			} else {
				assertMetadata(t, got.metadata, "authorization", "Bearer user-test")
				assertMetadata(t, got.metadata, locale.MetadataKey, "zh-CN")
				assertMetadata(t, got.metadata, "x-request-id", "protected-request")
			}
		}
		original, _ := metadata.FromOutgoingContext(ctx)
		if !reflect.DeepEqual(original, md) || len(md.Get("x-service-token")) != 0 {
			t.Error("caller metadata mutated")
		}
	})
}

func assertMetadata(t *testing.T, md metadata.MD, key, expected string) {
	t.Helper()
	if !reflect.DeepEqual(md.Get(key), []string{expected}) {
		t.Errorf("metadata %s was changed or duplicated", key)
	}
}
