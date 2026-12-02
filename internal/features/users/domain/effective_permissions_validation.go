package domain

import (
	"strings"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

// ParseEffectivePermissionsQuery follows the RPC's blank/TrimSpace semantics,
// unlike catalog filters that require a nonblank, untrimmed code when present.
func ParseEffectivePermissionsQuery(input EffectivePermissionsInput) (EffectivePermissionsQuery, error) {
	values, exists := input["application_code"]
	if !exists {
		return EffectivePermissionsQuery{}, nil
	}
	if len(values) != 1 {
		return EffectivePermissionsQuery{}, cd.FieldErrors{"application_code": {dictionary.ErrRepeatedRoleQuery}}
	}
	q := EffectivePermissionsQuery{ApplicationCode: strings.TrimSpace(values[0])}
	if err := q.Validate(); err != nil {
		return EffectivePermissionsQuery{}, err
	}
	return q, nil
}

func (q EffectivePermissionsQuery) Validate() error {
	if q.ApplicationCode != "" && !validUserRoleApplication(q.ApplicationCode) {
		return cd.FieldErrors{"application_code": {dictionary.ErrInvalidRoleApplication}}
	}
	return nil
}

func (r UserEffectivePermissionsRequest) NormalizeAndValidate() (uint64, EffectivePermissionsQuery, error) {
	errs := cd.FieldErrors{}
	id, idErr := ParseUserDetailID(r.UserID)
	if idErr != nil {
		for key, values := range idErr.(cd.FieldErrors) {
			errs[key] = values
		}
	}
	q, queryErr := ParseEffectivePermissionsQuery(r.Input)
	if queryErr != nil {
		for key, values := range queryErr.(cd.FieldErrors) {
			errs[key] = values
		}
	}
	if !errs.Empty() {
		return 0, EffectivePermissionsQuery{}, errs
	}
	return id, q, nil
}
