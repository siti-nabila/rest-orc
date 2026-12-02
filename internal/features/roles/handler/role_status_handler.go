package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/internal/response"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type RoleStatusUseCase interface {
	Execute(context.Context, domain.Actor, domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error)
}

type RoleStatusHandler struct {
	usecase RoleStatusUseCase
	writer  *response.Writer
}

func NewRoleStatus(usecase RoleStatusUseCase, writer *response.Writer) (*RoleStatusHandler, error) {
	if usecase == nil {
		return nil, dictionary.ErrRolesHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrRolesHandlerWriterRequired
	}
	return &RoleStatusHandler{usecase: usecase, writer: writer}, nil
}

func (h *RoleStatusHandler) RegisterRoutes(router fiber.Router, authentication fiber.Handler) {
	router.Patch("/roles/:role_id/status", authentication, h.ChangeStatus)
}

func (h *RoleStatusHandler) ChangeStatus(ctx fiber.Ctx) error {
	actor, err := actorFromRequest(ctx)
	if err != nil {
		return err
	}
	target, err := domain.ParseRoleID(ctx.Params("role_id"))
	if err != nil {
		return err
	}
	keys := ctx.Request().Header.PeekAll("Idempotency-Key")
	keyValues := make([]string, len(keys))
	for i, value := range keys {
		keyValues[i] = string(value)
	}
	// PeekAll reuses its result slice; own key values before reading Version.
	versions := ctx.Request().Header.PeekAll("Version")
	versionValues := make([]string, len(versions))
	for i, value := range versions {
		versionValues[i] = string(value)
	}
	key, version, err := domain.ParseRoleStatusHeaders(keyValues, versionValues)
	if err != nil {
		return err
	}
	raw := bytes.TrimSpace(ctx.Body())
	if len(raw) == 0 || raw[0] != '{' || !utf8.Valid(ctx.Body()) {
		return fiber.ErrBadRequest
	}
	var body domain.ChangeRoleStatusBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return fiber.ErrBadRequest
	}
	result, err := h.usecase.Execute(ctx.Context(), actor, domain.ChangeRoleStatusRequest{RoleID: target, Version: version, IdempotencyKey: key, Status: body.Status, Reason: body.Reason})
	if err != nil {
		return err
	}
	return h.writer.Write(ctx, response.Result{Success: response.Success{Message: "Role status changed successfully."}, Data: result})
}
