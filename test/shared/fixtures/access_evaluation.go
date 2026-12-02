package fixtures

import (
	"time"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func AccessDecisionResponse(self uint64) *authorizationv1.EvaluateAccessResponse {
	return &authorizationv1.EvaluateAccessResponse{Reason: authorizationv1.AccessDecisionReason_ACCESS_DECISION_REASON_PERMISSION_MISSING, UserId: self, Sid: "abcdefab-abcd-abcd-abcd-abcdefabcdef", UserVersion: 9007199254740993, EvaluatedAt: timestamppb.New(time.Date(2026, 11, 10, 8, 9, 10, 123456789, time.UTC))}
}

const AccessDecisionBody = `{"code":"SS","message":"Access evaluated successfully.","data":{"allowed":false,"reason":"PERMISSION_MISSING","user_id":17,"sid":"abcdefab-abcd-abcd-abcd-abcdefabcdef","user_version":"9007199254740993","evaluated_at":"2026-11-10T08:09:10.123456789Z"}}`

// Fresh response allocations let gateway, HTTP and TLS require complete failure.
func InvalidAccessDecisionCases() map[string]func(*authorizationv1.EvaluateAccessResponse) {
	return map[string]func(*authorizationv1.EvaluateAccessResponse){
		"unspecified reason":   func(r *authorizationv1.EvaluateAccessResponse) { r.Reason = 0 },
		"unknown reason":       func(r *authorizationv1.EvaluateAccessResponse) { r.Reason = 99 },
		"negative reason":      func(r *authorizationv1.EvaluateAccessResponse) { r.Reason = -1 },
		"false allowed reason": func(r *authorizationv1.EvaluateAccessResponse) { r.Reason = 1 },
		"true denial reason":   func(r *authorizationv1.EvaluateAccessResponse) { r.Allowed = true },
		"wrong self":           func(r *authorizationv1.EvaluateAccessResponse) { r.UserId = 18 },
		"zero self":            func(r *authorizationv1.EvaluateAccessResponse) { r.UserId = 0 },
		"overflow self":        func(r *authorizationv1.EvaluateAccessResponse) { r.UserId = 2147483648 },
		"zero version":         func(r *authorizationv1.EvaluateAccessResponse) { r.UserVersion = 0 },
		"overflow version":     func(r *authorizationv1.EvaluateAccessResponse) { r.UserVersion = 9223372036854775808 },
		"empty sid":            func(r *authorizationv1.EvaluateAccessResponse) { r.Sid = "" },
		"uppercase sid":        func(r *authorizationv1.EvaluateAccessResponse) { r.Sid = "ABCDEFAB-abcd-abcd-abcd-abcdefabcdef" },
		"malformed sid":        func(r *authorizationv1.EvaluateAccessResponse) { r.Sid = "not-a-session" },
		"missing timestamp":    func(r *authorizationv1.EvaluateAccessResponse) { r.EvaluatedAt = nil },
		"zero timestamp":       func(r *authorizationv1.EvaluateAccessResponse) { r.EvaluatedAt = timestamppb.New(time.Time{}) },
		"invalid timestamp":    func(r *authorizationv1.EvaluateAccessResponse) { r.EvaluatedAt = &timestamppb.Timestamp{Nanos: -1} },
		"overflow timestamp": func(r *authorizationv1.EvaluateAccessResponse) {
			r.EvaluatedAt = &timestamppb.Timestamp{Seconds: 253402300800}
		},
	}
}
