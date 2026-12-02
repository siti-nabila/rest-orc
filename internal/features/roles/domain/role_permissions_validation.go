package domain

import (
	"slices"
	"strings"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

func ParseRolePermissionReplacementHeaders(keys, versions []string) (string, uint64, error) {
	return ParseRoleStatusHeaders(keys, versions)
}

// NormalizeAndValidate preserves required set presence and owns all mutable input.
func (r ReplaceRolePermissionsRequest) NormalizeAndValidate() (ReplaceRolePermissionsRequest, error) {
	out := r
	if r.Permissions != nil {
		codes := make([]string, len(r.Permissions.Codes))
		for i, code := range r.Permissions.Codes {
			codes[i] = strings.TrimSpace(code)
		}
		slices.Sort(codes)
		out.Permissions = &PermissionSet{Codes: slices.Compact(codes)}
	}
	if r.Reason != nil {
		value := strings.TrimSpace(*r.Reason)
		out.Reason = &value
	}
	if err := out.Validate(); err != nil {
		return ReplaceRolePermissionsRequest{}, err
	}
	return out, nil
}

func (r ReplaceRolePermissionsRequest) Validate() error {
	if !ValidateID(r.RoleID) {
		return cd.FieldErrors{"role_id": {dictionary.ErrInvalidRoleID}}
	}
	if err := ValidateRoleCreationKey(r.IdempotencyKey); err != nil {
		return err
	}
	if r.Version == 0 || r.Version > 9223372036854775807 {
		return cd.FieldErrors{"version": {dictionary.ErrInvalidSessionVersion}}
	}
	fields := cd.FieldErrors{}
	if r.Permissions == nil {
		fields.Add("permissions", dictionary.ErrRolePermissionSetRequired)
	} else {
		for _, code := range r.Permissions.Codes {
			if len(code) > 150 || !permissionDefinitionPattern.MatchString(code) {
				fields.Add("permissions.codes", dictionary.ErrInvalidReplacementPermissionCodes)
				break
			}
		}
	}
	if r.Reason == nil || !validCreationText(*r.Reason, 3, 500) {
		fields.Add("reason", dictionary.ErrInvalidRoleStatusReason)
	}
	if !fields.Empty() {
		return fields
	}
	return nil
}
