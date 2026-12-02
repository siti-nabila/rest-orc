package domain

import (
	"strconv"
	"strings"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

// ParseRoleUpdateHeaders distinguishes an omitted key from a supplied empty key.
func ParseRoleUpdateHeaders(keys, versions []string) (*string, uint64, error) {
	if len(versions) != 1 {
		return nil, 0, cd.FieldErrors{"version": {dictionary.ErrInvalidSessionVersion}}
	}
	version, err := strconv.ParseUint(versions[0], 10, 63)
	if !digits(versions[0]) || err != nil || version == 0 {
		return nil, 0, cd.FieldErrors{"version": {dictionary.ErrInvalidSessionVersion}}
	}
	if len(keys) == 0 {
		return nil, version, nil
	}
	key, err := ParseRoleCreationKey(keys)
	if err != nil {
		return nil, 0, err
	}
	return &key, version, nil
}

// NormalizeAndValidate copies every selected value without mutating the caller.
func (r UpdateRoleRequest) NormalizeAndValidate() (UpdateRoleRequest, error) {
	out := r
	if r.Body.Name != nil {
		value := strings.TrimSpace(*r.Body.Name)
		out.Body.Name = &value
	}
	if r.Body.Description != nil {
		value := strings.TrimSpace(*r.Body.Description)
		out.Body.Description = &value
	}
	out.IdempotencyKey = copyString(r.IdempotencyKey)
	if err := out.Validate(); err != nil {
		return UpdateRoleRequest{}, err
	}
	return out, nil
}

// Validate also guards direct gateway callers; it does not normalize values.
func (r UpdateRoleRequest) Validate() error {
	if !ValidateID(r.RoleID) {
		return cd.FieldErrors{"role_id": {dictionary.ErrInvalidRoleID}}
	}
	if r.Version == 0 || r.Version > 9223372036854775807 {
		return cd.FieldErrors{"version": {dictionary.ErrInvalidSessionVersion}}
	}
	if r.IdempotencyKey != nil {
		if err := ValidateRoleCreationKey(*r.IdempotencyKey); err != nil {
			return err
		}
	}
	fields := cd.FieldErrors{}
	if r.Body.Name == nil && r.Body.Description == nil {
		fields.Add("fields", dictionary.ErrRoleUpdateFieldsRequired)
	}
	if r.Body.Name != nil && !validCreationText(*r.Body.Name, 1, 50) {
		fields.Add("name", dictionary.ErrInvalidRoleName)
	}
	if r.Body.Description != nil && !validCreationText(*r.Body.Description, 0, 100) {
		fields.Add("description", dictionary.ErrInvalidRoleDescription)
	}
	if !fields.Empty() {
		return fields
	}
	return nil
}
