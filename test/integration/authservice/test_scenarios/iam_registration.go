package test_scenarios

import (
	"fmt"
	"testing"
	"testing/synctest"

	authv1 "github.com/siti-nabila/api-contracts/pb/auth/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func iamRegistrationJourney(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newIAMJourney(t)
		credentials := &userv1.AuthRequest{Email: "new@example.test", Password: "valid-password"}
		payload := `{"email":"new@example.test","password":"valid-password"}`
		j.expect(iamStep{method: userv1.UserService_Register_FullMethodName, input: credentials, output: shared.RegistrationResponse()})
		res, data := j.send("POST", "/api/v1/users/create", payload, "", "", "", nil, "", 200)
		id := iamID(t, data, "registration_id")
		if string(data["token"]) != `""` || iamString(t, data, "registration_status") != "PENDING" || len(res.Cookies()) != 0 {
			t.Fatal("pending registration issued a session")
		}
		j.expect(iamStep{method: userv1.UserService_Login_FullMethodName, input: credentials, failure: status.Error(codes.PermissionDenied, "private-backend-sentinel")})
		res, _ = j.send("POST", "/api/v1/users/login", payload, "", "", "", nil, "", 403)
		if len(res.Cookies()) != 0 {
			t.Fatal("denied login changed cookies")
		}
		operator := "Bearer operator"
		j.expect(iamMe(operator, 99, false, "iam.user.read"), iamStep{method: userv1.UserService_GetUser_FullMethodName, bearer: operator, input: &userv1.GetUserRequest{Id: id}, output: shared.UserDetailResponse(id)})
		_, data = j.send("GET", fmt.Sprintf("/api/v1/users/%d", id), "", operator, "", "", nil, "", 200)
		version := iamString(t, data, "version")
		var expected uint64
		fmt.Sscan(version, &expected)
		reason := "Approved registration"
		j.expect(iamMe(operator, 99, false, "iam.user.status.update"), iamStep{method: userv1.UserService_ChangeUserStatus_FullMethodName, bearer: operator, key: "activate-new", input: &userv1.ChangeUserStatusRequest{UserId: id, Status: ptr("ACTIVE"), Reason: reason, ExpectedUserVersion: &expected}, output: &userv1.ChangeUserStatusResponse{UserId: id, Status: "ACTIVE", Version: expected + 1, Changed: true}})
		_, data = j.send("PATCH", fmt.Sprintf("/api/v1/users/%d/status", id), `{"status":"ACTIVE","reason":"Approved registration"}`, operator, version, "activate-new", nil, "", 200)
		if string(data["changed"]) != "true" {
			t.Fatal("activation outcome lost")
		}
		j.expect(iamStep{method: userv1.UserService_Login_FullMethodName, input: credentials, output: shared.LoginTokenResponse()})
		res, data = j.send("POST", "/api/v1/users/login", payload, "", "", "", nil, "", 200)
		if iamString(t, data, "token") != "login-token" || len(res.Cookies()) != 2 {
			t.Fatal("fresh login transport lost")
		}
		iamIssuedCookies(t, res)
	})
}

func iamRestrictedJourney(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newIAMJourney(t)
		operator := "Bearer operator"
		target := shared.UserDetailResponse(23).User
		target.MustChangePassword = true
		target.Status = "PENDING"
		target.Email = "restricted@example.test"
		j.expect(iamMe(operator, 99, false, "iam.user.create"), iamStep{method: userv1.UserService_CreateUser_FullMethodName, bearer: operator, key: "create-restricted", input: &userv1.CreateUserRequest{Email: "restricted@example.test", Password: "valid-password", Name: "Restricted User", Phone: "0628123456789", CountryCode: ptr("+62"), Status: ptr("PENDING")}, output: &userv1.CreateUserResponse{User: target}})
		_, data := j.send("POST", "/api/v1/users", `{"email":"restricted@example.test","password":"valid-password","status":"PENDING","name":"Restricted User","phone":"00628123456789","country_code":"62"}`, operator, "", "create-restricted", nil, "", 200)
		user := iamObject(t, data, "user")
		id := iamID(t, user, "id")
		version := iamString(t, user, "version")
		var expected uint64
		fmt.Sscan(version, &expected)
		j.expect(iamMe(operator, 99, false, "iam.user.status.update"), iamStep{method: userv1.UserService_ChangeUserStatus_FullMethodName, bearer: operator, key: "activate-restricted", input: &userv1.ChangeUserStatusRequest{UserId: id, Status: ptr("ACTIVE"), Reason: "Approved", ExpectedUserVersion: &expected}, output: &userv1.ChangeUserStatusResponse{UserId: id, Status: "ACTIVE", Version: expected + 1, Changed: true}})
		j.send("PATCH", fmt.Sprintf("/api/v1/users/%d/status", id), `{"status":"ACTIVE","reason":"Approved"}`, operator, version, "activate-restricted", nil, "", 200)
		login := shared.LoginTokenResponse()
		login.MustChangePassword = true
		login.Token = "restricted-access"
		creds := &userv1.AuthRequest{Email: "restricted@example.test", Password: "valid-password"}
		j.expect(iamStep{method: userv1.UserService_Login_FullMethodName, input: creds, output: login})
		_, data = j.send("POST", "/api/v1/users/login", `{"email":"restricted@example.test","password":"valid-password"}`, "", "", "", nil, "", 200)
		bearer := "Bearer " + iamString(t, data, "token")
		j.expect(iamMe(bearer, int32(id), true))
		_, data = j.send("GET", "/api/v1/me", "", bearer, "", "", nil, "", 200)
		if iamID(t, data, "id") != id || string(data["must_change_password"]) != "true" {
			t.Fatal("restricted self identity lost")
		}
		for _, r := range []struct{ method, path, body string }{{"PATCH", "/api/v1/me/profile", `{"name":"Blocked"}`}, {"GET", "/api/v1/me/access-evaluation?application_code=clm&permission_code=clm.contract.read", ""}, {"GET", "/api/v1/roles", ""}} {
			j.expect(iamMe(bearer, int32(id), true, "iam.role.read"))
			j.send(r.method, r.path, r.body, bearer, "", "", nil, "", 403)
		}
		j.expect(iamMe(bearer, int32(id), true), iamStep{method: authv1.AuthService_ChangePassword_FullMethodName, bearer: bearer, input: &authv1.ChangePasswordRequest{CurrentPassword: "valid-password", NewPassword: "new-password"}, output: &authv1.ChangePasswordResponse{Changed: true, LoginRequired: true}})
		res, data := j.send("POST", "/api/v1/me/password", `{"current_password":"valid-password","new_password":"new-password"}`, bearer, "", "", nil, "", 200)
		if string(data["login_required"]) != "true" {
			t.Fatal("login-again flag lost")
		}
		testutils.AssertRefreshCookie(t, res, true)
		j.expect(iamStep{method: userv1.UserService_Me_FullMethodName, bearer: bearer, input: iamMe(bearer, int32(id), false).input, failure: status.Error(codes.Unauthenticated, "private-backend-sentinel")})
		j.send("GET", "/api/v1/me", "", bearer, "", "", nil, "", 401)
		fresh := shared.LoginTokenResponse()
		fresh.Token = "fresh-access"
		j.expect(iamStep{method: userv1.UserService_Login_FullMethodName, input: &userv1.AuthRequest{Email: creds.Email, Password: "new-password"}, output: fresh})
		_, data = j.send("POST", "/api/v1/users/login", `{"email":"restricted@example.test","password":"new-password"}`, "", "", "", nil, "", 200)
		if iamString(t, data, "token") == "restricted-access" || string(data["must_change_password"]) != "false" {
			t.Fatal("fresh session lost")
		}
	})
}

func ptr[T any](value T) *T { return &value }
