package domain

import (
	"regexp"
	"strings"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

var applicationPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var permissionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*([.][a-z][a-z0-9_]*){2,}$`)

func ParseQuery(input Input) (Query, error) {
	q := Query{}
	errs := cd.FieldErrors{}
	for _, field := range []struct {
		key    string
		target *string
	}{{"application_code", &q.ApplicationCode}, {"permission_code", &q.PermissionCode}} {
		values, exists := input[field.key]
		if !exists {
			continue
		}
		if len(values) != 1 {
			errs.Add(field.key, dictionary.ErrRepeatedRoleQuery)
			continue
		}
		*field.target = values[0]
	}
	normal, err := q.NormalizeAndValidate()
	if fields, ok := err.(cd.FieldErrors); ok {
		for key, values := range fields {
			if _, exists := errs[key]; !exists {
				errs[key] = values
			}
		}
	}
	if !errs.Empty() {
		return Query{}, errs
	}
	return normal, nil
}

// Evaluation requires both codes; blank never selects all namespaces.
func (q Query) NormalizeAndValidate() (Query, error) {
	q.ApplicationCode = strings.TrimSpace(q.ApplicationCode)
	q.PermissionCode = strings.TrimSpace(q.PermissionCode)
	errs := cd.FieldErrors{}
	appValid := len(q.ApplicationCode) >= 1 && len(q.ApplicationCode) <= 50 && applicationPattern.MatchString(q.ApplicationCode)
	permissionValid := len(q.PermissionCode) >= 1 && len(q.PermissionCode) <= 150 && permissionPattern.MatchString(q.PermissionCode)
	if !appValid {
		errs.Add("application_code", dictionary.ErrInvalidRoleApplication)
	}
	if !permissionValid {
		errs.Add("permission_code", dictionary.ErrInvalidEvaluationPermission)
	}
	if appValid && permissionValid && !strings.HasPrefix(q.PermissionCode, q.ApplicationCode+".") {
		errs.Add("permission_code", dictionary.ErrEvaluationNamespaceMismatch)
	}
	if !errs.Empty() {
		return Query{}, errs
	}
	return q, nil
}
