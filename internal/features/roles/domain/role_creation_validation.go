package domain

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

var roleDefinitionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)
var permissionDefinitionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){2,}$`)

func ParseRoleCreationKey(values []string) (string, error) {
	if len(values) != 1 {
		return "", cd.FieldErrors{"idempotency_key": {dictionary.ErrInvalidSessionIdempotencyKey}}
	}
	if err := ValidateRoleCreationKey(values[0]); err != nil {
		return "", err
	}
	return values[0], nil
}

func ValidateRoleCreationKey(key string) error {
	valid := len(key) >= 1 && len(key) <= 200 && strings.TrimSpace(key) != ""
	for i := range len(key) {
		if key[i] < 0x20 || key[i] > 0x7e {
			valid = false
		}
	}
	if !valid {
		return cd.FieldErrors{"idempotency_key": {dictionary.ErrInvalidSessionIdempotencyKey}}
	}
	return nil
}

// NormalizeAndValidate owns every pointer and slice without changing caller input.
func (r CreateRoleRequest) NormalizeAndValidate() (CreateRoleRequest, error) {
	if err := ValidateRoleCreationKey(r.IdempotencyKey); err != nil {
		return CreateRoleRequest{}, err
	}
	app, code, name := creationText(r.Body.ApplicationCode), creationText(r.Body.Code), creationText(r.Body.Name)
	var description *string
	if r.Body.Description != nil {
		value := strings.TrimSpace(*r.Body.Description)
		description = &value
	}
	codes := make([]string, len(r.Body.PermissionCodes))
	for i, value := range r.Body.PermissionCodes {
		codes[i] = strings.TrimSpace(value)
	}
	slices.Sort(codes)
	codes = slices.Compact(codes)
	out := CreateRoleRequest{Body: CreateRoleBody{ApplicationCode: &app, Code: &code, Name: &name, Description: description, PermissionCodes: codes}, IdempotencyKey: r.IdempotencyKey}
	if err := out.Validate(); err != nil {
		return CreateRoleRequest{}, err
	}
	return out, nil
}

// Validate also protects direct gateway consumers; it does not normalize values.
func (r CreateRoleRequest) Validate() error {
	if err := ValidateRoleCreationKey(r.IdempotencyKey); err != nil {
		return err
	}
	errFields := cd.FieldErrors{}
	b := r.Body
	app, code := "", ""
	if b.ApplicationCode != nil {
		app = *b.ApplicationCode
	}
	if b.Code != nil {
		code = *b.Code
	}
	if !validApplication(app) {
		errFields.Add("application_code", dictionary.ErrInvalidRoleApplication)
	}
	if len(code) > 100 || !roleDefinitionPattern.MatchString(code) || !strings.HasPrefix(code, app+".") {
		errFields.Add("code", dictionary.ErrInvalidRoleDefinitionCode)
	}
	if b.Name == nil || !validCreationText(*b.Name, 1, 50) {
		errFields.Add("name", dictionary.ErrInvalidRoleName)
	}
	if b.Description != nil && !validCreationText(*b.Description, 0, 100) {
		errFields.Add("description", dictionary.ErrInvalidRoleDescription)
	}
	for _, permission := range b.PermissionCodes {
		if len(permission) > 150 || !permissionDefinitionPattern.MatchString(permission) || !strings.HasPrefix(permission, app+".") {
			errFields.Add("permission_codes", dictionary.ErrInvalidRolePermissionCodes)
			break
		}
	}
	if !errFields.Empty() {
		return errFields
	}
	return nil
}

func creationText(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func validCreationText(s string, min, max int) bool {
	if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
		return false
	}
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= min && n <= max
}
