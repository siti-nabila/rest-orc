package test_scenarios

import (
	"net/http"
	"testing"
	"testing/synctest"

	authv1 "github.com/siti-nabila/api-contracts/pb/auth/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func iamBrowserJourney(t *testing.T) {
	for _, mode := range []string{"bearer", "cookie"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				j := newIAMJourney(t)
				j.expect(iamStep{method: userv1.UserService_Login_FullMethodName, input: &userv1.AuthRequest{Email: "browser@example.test", Password: "valid-password"}, output: shared.LoginTokenResponse()})
				res, data := j.send("POST", "/api/v1/users/login", `{"email":"browser@example.test","password":"valid-password"}`, "", "", "", nil, "", 200)
				iamIssuedCookies(t, res)
				cookies := res.Cookies()
				bearer := "Bearer " + iamString(t, data, "token")
				var refresh *http.Cookie
				for _, c := range cookies {
					if c.Name == "__Secure-refresh" {
						refresh = c
					}
				}
				if refresh == nil {
					t.Fatal("missing refresh cookie")
				}
				res, data = j.send("GET", "/api/v1/auth/csrf", "", "", "", "", []*http.Cookie{refresh}, "", 200)
				proof := iamString(t, data, "csrf_token")
				cookies = append([]*http.Cookie{refresh}, res.Cookies()...)
				rotated := shared.LoginTokenResponse()
				rotated.Token = "rotated-access"
				rotated.RefreshToken = "rotated-refresh"
				j.expect(iamStep{method: authv1.AuthService_RefreshSession_FullMethodName, input: &authv1.RefreshSessionRequest{RefreshToken: refresh.Value}, output: rotated})
				res, data = j.send("POST", "/api/v1/auth/refresh", `{"refresh_token":"forged"}`, bearer, "", "", cookies, proof, 200)
				iamIssuedCookies(t, res)
				cookies = res.Cookies()
				bearer = "Bearer " + iamString(t, data, "token")
				var rotatedProof string
				for _, c := range cookies {
					if c.Name == "__Secure-csrf" {
						rotatedProof = c.Value
					}
					if c.Name == "__Secure-refresh" {
						refresh = c
					}
				}
				oldProofCookies := []*http.Cookie{refresh, {Name: "__Secure-csrf", Value: proof}}
				res, _ = j.send("POST", "/api/v1/auth/refresh", "", "", "", "", oldProofCookies, proof, 403)
				testutils.AssertRefreshCookie(t, res, false)
				// A separately scripted authoritative revocation/reuse denial preserves browser state.
				j.expect(iamStep{method: authv1.AuthService_RefreshSession_FullMethodName, input: &authv1.RefreshSessionRequest{RefreshToken: refresh.Value}, failure: status.Error(codes.Unauthenticated, "private-backend-sentinel")})
				res, _ = j.send("POST", "/api/v1/auth/refresh", "", "", "", "", cookies, rotatedProof, 401)
				testutils.AssertRefreshCookie(t, res, false)
				logout := &authv1.LogoutRequest{}
				selected := bearer
				if mode == "cookie" {
					selected = ""
					logout.RefreshToken = ptr(refresh.Value)
				}
				j.expect(iamStep{method: authv1.AuthService_Logout_FullMethodName, bearer: selected, input: logout, output: &authv1.LogoutResponse{Changed: false}})
				res, _ = j.send("POST", "/api/v1/auth/logout", "", selected, "", "", cookies, rotatedProof, 200)
				testutils.AssertRefreshCookie(t, res, true)
				j.expect(iamStep{method: userv1.UserService_Me_FullMethodName, bearer: bearer, input: iamMe(bearer, 17, false).input, failure: status.Error(codes.Unauthenticated, "private-backend-sentinel")})
				j.send("GET", "/api/v1/me", "", bearer, "", "", nil, "", 401)
			})
		})
	}
}
