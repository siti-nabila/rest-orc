package domain

import (
	"strings"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

func ParseRoleStatusHeaders(keys, versions []string) (string, uint64, error) {
	key, err := ParseRoleCreationKey(keys)
	if err != nil {
		return "", 0, err
	}
	_, version, err := ParseRoleUpdateHeaders(nil, versions)
	if err != nil {
		return "", 0, err
	}
	return key, version, nil
}

// Status remains literal; only reason edge whitespace is normalized.
func (r ChangeRoleStatusRequest) NormalizeAndValidate() (ChangeRoleStatusRequest, error) {
	out := r
	out.Status = copyString(r.Status)
	if r.Reason != nil {
		value := strings.TrimSpace(*r.Reason)
		out.Reason = &value
	}
	if err := out.Validate(); err != nil {
		return ChangeRoleStatusRequest{}, err
	}
	return out, nil
}

func (r ChangeRoleStatusRequest) Validate() error {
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
	if r.Status == nil || !validStatus(*r.Status) {
		fields.Add("status", dictionary.ErrInvalidRoleStatus)
	}
	if r.Reason == nil || !validCreationText(*r.Reason, 3, 500) {
		fields.Add("reason", dictionary.ErrInvalidRoleStatusReason)
	}
	if !fields.Empty() {
		return fields
	}
	return nil
}
