package domain

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	cd "github.com/siti-nabila/api-contracts/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

var instantPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func ParseQuery(input Input) (Query, error) {
	q := Query{}
	errs := cd.FieldErrors{}
	for _, key := range []string{"fields", "sort", "search", "search_fields", "search_mode", "keyword"} {
		if _, ok := input[key]; ok {
			errs.Add(key, dictionary.ErrUnsupportedAuditControl)
		}
	}
	for _, key := range []string{"page", "limit", "last_id", "actor_user_id", "actor_service", "action", "target_type", "target_id", "occurred_from", "occurred_before"} {
		values, ok := input[key]
		if !ok {
			continue
		}
		if len(values) != 1 {
			errs.Add(key, dictionary.ErrRepeatedRoleQuery)
			continue
		}
		raw := values[0]
		switch key {
		case "page", "limit":
			max := uint64(2147483647)
			if key == "limit" {
				max = 100
			}
			n, err := strconv.ParseUint(raw, 10, 32)
			if !asciiDigits(raw) || err != nil || n > max {
				errs.Add(key, dictionary.ErrInvalidAuditPagination)
			} else if key == "page" {
				q.Page = int32(n)
			} else {
				q.Limit = int32(n)
			}
		case "actor_user_id":
			n, err := strconv.ParseUint(raw, 10, 31)
			if !asciiDigits(raw) || err != nil || n == 0 {
				errs.Add(key, dictionary.ErrInvalidUserID)
			} else {
				q.ActorUserID = &n
			}
		case "last_id":
			q.LastID = raw
		case "actor_service":
			q.ActorService = raw
		case "action":
			q.Action = raw
		case "target_type":
			q.TargetType = raw
		case "target_id":
			q.TargetID = raw
		case "occurred_from", "occurred_before":
			at, err := parseInstant(raw)
			if err != nil {
				errs.Add(key, dictionary.ErrInvalidAuditTime)
			} else if key == "occurred_from" {
				q.OccurredFrom = &at
			} else {
				q.OccurredBefore = &at
			}
		}
	}
	normal, err := q.NormalizeAndValidate()
	if fields, ok := err.(cd.FieldErrors); ok {
		for key, values := range fields {
			errs[key] = append(errs[key], values...)
		}
	}
	if !errs.Empty() {
		return Query{}, errs
	}
	return normal, nil
}

// NormalizeAndValidate owns optional pointers and mirrors the RPC's defaults.
// Cursor format/query binding and SQL time-bound comparisons stay downstream.
func (q Query) NormalizeAndValidate() (Query, error) {
	errs := cd.FieldErrors{}
	if q.Page < 0 {
		errs.Add("page", dictionary.ErrInvalidAuditPagination)
	} else if q.Page == 0 {
		q.Page = 1
	}
	if q.Limit < 0 || q.Limit > 100 {
		errs.Add("limit", dictionary.ErrInvalidAuditPagination)
	} else if q.Limit == 0 {
		q.Limit = 20
	}
	if len(q.LastID) > 4096 {
		errs.Add("last_id", dictionary.ErrInvalidAuditCursor)
	}
	if q.ActorUserID != nil {
		q.ActorUserID = copyPointer(q.ActorUserID)
		if *q.ActorUserID == 0 || *q.ActorUserID > 2147483647 {
			errs.Add("actor_user_id", dictionary.ErrInvalidUserID)
		}
	}
	for _, f := range []struct {
		key   string
		value *string
		max   int
	}{{"actor_service", &q.ActorService, 100}, {"action", &q.Action, 100}, {"target_type", &q.TargetType, 50}, {"target_id", &q.TargetID, 100}} {
		*f.value = strings.TrimSpace(*f.value)
		if !utf8.ValidString(*f.value) || utf8.RuneCountInString(*f.value) > f.max || strings.ContainsFunc(*f.value, unicode.IsControl) {
			errs.Add(f.key, dictionary.ErrInvalidAuditSelector)
		}
	}
	if q.TargetID != "" && q.TargetType == "" {
		errs.Add("target_id", dictionary.ErrAuditTargetTypeRequired)
	}
	for _, f := range []struct {
		key   string
		value **time.Time
	}{{"occurred_from", &q.OccurredFrom}, {"occurred_before", &q.OccurredBefore}} {
		if *f.value != nil {
			at := (**f.value).UTC()
			*f.value = &at
			if at.Year() < 1 || at.Year() > 9999 {
				errs.Add(f.key, dictionary.ErrInvalidAuditTime)
			}
		}
	}
	if q.OccurredFrom != nil && q.OccurredBefore != nil && !q.OccurredFrom.Before(*q.OccurredBefore) {
		errs.Add("occurred_before", dictionary.ErrInvalidAuditTimeRange)
	}
	if !errs.Empty() {
		return Query{}, errs
	}
	return q, nil
}
func parseInstant(raw string) (time.Time, error) {
	if !instantPattern.MatchString(raw) {
		return time.Time{}, dictionary.ErrInvalidAuditTime
	}
	at, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, err
	}
	at = at.UTC()
	if at.Year() < 1 || at.Year() > 9999 {
		return time.Time{}, dictionary.ErrInvalidAuditTime
	}
	return at, nil
}
func asciiDigits(s string) bool {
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
