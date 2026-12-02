package fixtures

import userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"

func EffectivePermissionsResponse(id uint64) *userv1.GetEffectivePermissionsResponse {
	return &userv1.GetEffectivePermissionsResponse{UserId: id, UserStatus: "ACTIVE", Version: 9007199254740993, Permissions: []*userv1.EffectivePermission{
		{Code: "sales.invoice.read", Roles: []*userv1.EffectivePermissionRole{{RoleId: 10, Code: "sales_reader"}, {RoleId: 12, Code: "sales_reviewer"}}},
		{Code: "sales.invoice.write", Roles: []*userv1.EffectivePermissionRole{{RoleId: 12, Code: "sales_reviewer"}}},
	}}
}

const EffectivePermissionsBody = `{"code":"SS","message":"Effective permissions retrieved successfully.","data":{"user_id":23,"user_status":"ACTIVE","version":"9007199254740993","permissions":[{"code":"sales.invoice.read","roles":[{"role_id":10,"code":"sales_reader"},{"role_id":12,"code":"sales_reviewer"}]},{"code":"sales.invoice.write","roles":[{"role_id":12,"code":"sales_reviewer"}]}]}}`

// InvalidEffectivePermissionsCases is shared by gateway, HTTP and TLS assertions.
// Each consumer starts from a fresh valid result; no global mutable data is kept.
func InvalidEffectivePermissionsCases() map[string]func(*userv1.GetEffectivePermissionsResponse) {
	return map[string]func(*userv1.GetEffectivePermissionsResponse){
		"wrong target":         func(r *userv1.GetEffectivePermissionsResponse) { r.UserId = 99 },
		"zero target":          func(r *userv1.GetEffectivePermissionsResponse) { r.UserId = 0 },
		"overflow target":      func(r *userv1.GetEffectivePermissionsResponse) { r.UserId = 2147483648 },
		"zero version":         func(r *userv1.GetEffectivePermissionsResponse) { r.Version = 0 },
		"overflow version":     func(r *userv1.GetEffectivePermissionsResponse) { r.Version = 9223372036854775808 },
		"invalid state":        func(r *userv1.GetEffectivePermissionsResponse) { r.UserStatus = "INVALID" },
		"nil permission":       func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0] = nil },
		"empty permission":     func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Code = "" },
		"wildcard":             func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Code = "sales.*" },
		"missing namespace":    func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Code = "read" },
		"empty namespace":      func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Code = ".read" },
		"empty suffix":         func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Code = "sales." },
		"wrong namespace":      func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Code = "iam.user.read" },
		"missing sources":      func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Roles = nil },
		"nil source":           func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Roles[0] = nil },
		"zero source id":       func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Roles[0].RoleId = 0 },
		"overflow source id":   func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Roles[0].RoleId = 2147483648 },
		"empty source code":    func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Roles[0].Code = "" },
		"duplicate permission": func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[1].Code = r.Permissions[0].Code },
		"unsorted permissions": func(r *userv1.GetEffectivePermissionsResponse) {
			r.Permissions[0], r.Permissions[1] = r.Permissions[1], r.Permissions[0]
		},
		"duplicate source": func(r *userv1.GetEffectivePermissionsResponse) { r.Permissions[0].Roles[1].RoleId = 10 },
		"unsorted sources": func(r *userv1.GetEffectivePermissionsResponse) {
			r.Permissions[0].Roles[0], r.Permissions[0].Roles[1] = r.Permissions[0].Roles[1], r.Permissions[0].Roles[0]
		},
	}
}
