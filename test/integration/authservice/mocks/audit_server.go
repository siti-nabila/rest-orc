package mocks

import (
	"context"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

type AuditServer struct {
	auditv1.UnimplementedAuditServiceServer
}

func (*AuditServer) ListAuditLogs(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
	return shared.AuditLogResponse(), nil
}
