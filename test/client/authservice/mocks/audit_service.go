package mocks

import (
	"context"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	"google.golang.org/grpc"
)

type AuditLogService struct {
	List func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error)
}

func (s *AuditLogService) ListAuditLogs(c context.Context, r *auditv1.ListAuditLogsRequest, _ ...grpc.CallOption) (*auditv1.ListAuditLogsResponse, error) {
	if s.List == nil {
		panic("unexpected ListAuditLogs")
	}
	return s.List(c, r)
}
