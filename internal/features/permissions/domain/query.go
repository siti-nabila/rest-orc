package domain

import (
	"regexp"
	"strconv"
	"strings"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

var applicationPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ParsePermissionListQuery reads decoded values without mutating the caller or decoding cursors.
func ParsePermissionListQuery(input PermissionListInput) (PermissionListQuery, error) {
	q := PermissionListQuery{Page: 1, Limit: 20}
	errs := cd.FieldErrors{}
	for _, key := range []string{"statuses", "fields", "sort", "search", "search_fields", "search_mode", "created_from", "created_to", "updated_from", "updated_to", "code"} {
		if _, ok := input[key]; ok {
			errs.Add(key, dictionary.ErrUnsupportedPermissionControl)
		}
	}
	for _, key := range []string{"page", "limit", "keyword", "application_code", "last_id"} {
		values, ok := input[key]
		if !ok {
			continue
		}
		if len(values) != 1 {
			errs.Add(key, dictionary.ErrRepeatedPermissionQuery)
			continue
		}
		value := values[0]
		switch key {
		case "page", "limit":
			max := int64(2147483647)
			if key == "limit" {
				max = 100
			}
			n, err := strconv.ParseInt(value, 10, 32)
			if !digits(value) || err != nil || n < 1 || n > max {
				errs.Add(key, dictionary.ErrInvalidPermissionPagination)
			} else if key == "page" {
				q.Page = int32(n)
			} else {
				q.Limit = int32(n)
			}
		case "application_code":
			if !validApplication(value) {
				errs.Add(key, dictionary.ErrInvalidPermissionApplication)
			} else {
				q.ApplicationCode = value
			}
		case "keyword":
			if !validKeyword(value) {
				errs.Add(key, dictionary.ErrInvalidPermissionKeyword)
			} else {
				q.Keyword = strings.Join(strings.Fields(value), " ")
			}
		case "last_id":
			if len(value) > 2048 {
				errs.Add(key, dictionary.ErrInvalidPermissionCursor)
			} else {
				q.LastID = value
			}
		}
	}
	if !errs.Empty() {
		return PermissionListQuery{}, errs
	}
	return q, nil
}

// Validate checks a typed direct gateway request without normalizing it again.
func (q PermissionListQuery) Validate() error {
	errs := cd.FieldErrors{}
	if q.Page < 1 {
		errs.Add("page", dictionary.ErrInvalidPermissionPagination)
	}
	if q.Limit < 1 || q.Limit > 100 {
		errs.Add("limit", dictionary.ErrInvalidPermissionPagination)
	}
	if q.ApplicationCode != "" && !validApplication(q.ApplicationCode) {
		errs.Add("application_code", dictionary.ErrInvalidPermissionApplication)
	}
	if !validKeyword(q.Keyword) {
		errs.Add("keyword", dictionary.ErrInvalidPermissionKeyword)
	}
	if len(q.LastID) > 2048 {
		errs.Add("last_id", dictionary.ErrInvalidPermissionCursor)
	}
	if !errs.Empty() {
		return errs
	}
	return nil
}
func digits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
func validApplication(s string) bool {
	return len(s) >= 1 && len(s) <= 50 && applicationPattern.MatchString(s)
}
func validKeyword(s string) bool {
	if len(s) > 200 {
		return false
	}
	for i := range len(s) {
		b := s[i]
		if !(b >= 0x20 && b <= 0x7e || b >= 0x09 && b <= 0x0d) {
			return false
		}
	}
	return true
}
