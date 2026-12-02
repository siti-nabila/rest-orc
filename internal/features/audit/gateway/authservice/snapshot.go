package authservice

import (
	"regexp"
	"strconv"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
)

var sessionPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var reasonPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// A nil message and a present empty message remain distinct. Nonoptional
// protobuf defaults cannot recover original raw JSON presence; never invent it.
func auditSnapshot(s *auditv1.AuditSnapshot) (*domain.Snapshot, error) {
	if s == nil {
		return nil, nil
	}
	if s.Version < 0 || !historicalText(s.Status, 16, false) || s.SessionId != "" && !sessionPattern.MatchString(s.SessionId) || s.ReasonCode != "" && (!historicalText(s.ReasonCode, 100, false) || !reasonPattern.MatchString(s.ReasonCode)) {
		return nil, common.ErrInternalServerError
	}
	for _, f := range []struct {
		value *string
		max   int
	}{{s.Name, 100}, {s.Description, 100}, {s.Address, 250}, {s.Phone, 20}, {s.CountryCode, 4}} {
		if f.value != nil && !historicalText(*f.value, f.max, false) {
			return nil, common.ErrInternalServerError
		}
	}
	out := &domain.Snapshot{Status: s.Status, Name: copyPointer(s.Name), Description: copyPointer(s.Description), Address: copyPointer(s.Address), Phone: copyPointer(s.Phone), CountryCode: copyPointer(s.CountryCode), SessionID: s.SessionId, ReasonCode: s.ReasonCode, NoOp: s.NoOp}
	if s.Version > 0 {
		out.Version = strconv.FormatInt(s.Version, 10)
	}
	if s.ApplicationId > 0 {
		out.ApplicationID = strconv.FormatUint(s.ApplicationId, 10)
	}
	if len(s.RoleIds) > 0 {
		out.RoleIDs = make([]string, len(s.RoleIds))
		for i, id := range s.RoleIds {
			if id == 0 {
				return nil, common.ErrInternalServerError
			}
			out.RoleIDs[i] = strconv.FormatUint(id, 10)
		}
	}
	if len(s.PermissionCodes) > 0 {
		out.PermissionCodes = make([]string, len(s.PermissionCodes))
		for i, code := range s.PermissionCodes {
			if !historicalText(code, 150, true) {
				return nil, common.ErrInternalServerError
			}
			out.PermissionCodes[i] = code
		}
	}
	return out, nil
}
