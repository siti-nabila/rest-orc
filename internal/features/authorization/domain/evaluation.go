package domain

import (
	"context"
	"regexp"
	"strconv"
	"time"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
)

const (
	ReasonAllowed                   = "ALLOWED"
	ReasonPermissionMissing         = "PERMISSION_MISSING"
	ReasonApplicationInactive       = "APPLICATION_INACTIVE"
	ReasonApplicationAccessRequired = "APPLICATION_ACCESS_REQUIRED"
)

type Actor struct {
	UserID             uint64
	MustChangePassword bool
}

// Input contains already URL-decoded values, retaining supported duplicates.
type Input map[string][]string
type Query struct{ ApplicationCode, PermissionCode string }

// Decision is one point-in-time backend evaluation, never an access ticket.
// SID is informational. UserVersion is an entity version, not a policy revision;
// its decimal string preserves signed BIGINT precision above JavaScript's 2^53.
type Decision struct {
	Allowed     bool   `json:"allowed"`
	Reason      string `json:"reason"`
	UserID      uint64 `json:"user_id"`
	SID         string `json:"sid"`
	UserVersion string `json:"user_version"`
	EvaluatedAt string `json:"evaluated_at"`
}

type EvaluateAccessGateway interface {
	EvaluateAccess(context.Context, uint64, Query) (Decision, error)
}

var sessionPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func ValidUserID(id uint64) bool { return id > 0 && id <= 2147483647 }

// Validate also protects the usecase boundary when a gateway is injected.
// It does not compare entity versions/session metadata against a separate Me.
func (d Decision) Validate(expectedSelf uint64) error {
	if !ValidUserID(expectedSelf) || d.UserID != expectedSelf || !sessionPattern.MatchString(d.SID) {
		return common.ErrInternalServerError
	}
	switch d.Reason {
	case ReasonAllowed, ReasonPermissionMissing, ReasonApplicationInactive, ReasonApplicationAccessRequired:
	default:
		return common.ErrInternalServerError
	}
	if d.Allowed != (d.Reason == ReasonAllowed) {
		return common.ErrInternalServerError
	}
	version, err := strconv.ParseUint(d.UserVersion, 10, 63)
	if err != nil || version == 0 || strconv.FormatUint(version, 10) != d.UserVersion {
		return common.ErrInternalServerError
	}
	at, err := time.Parse(time.RFC3339Nano, d.EvaluatedAt)
	if err != nil || at.IsZero() || at.UTC().Year() < 1 || at.UTC().Year() > 9999 || at.UTC().Format(time.RFC3339Nano) != d.EvaluatedAt {
		return common.ErrInternalServerError
	}
	return nil
}
