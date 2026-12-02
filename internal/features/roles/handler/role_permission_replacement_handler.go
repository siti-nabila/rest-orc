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

type RolePermissionReplacementUseCase interface {
	Execute(context.Context, domain.Actor, domain.ReplaceRolePermissionsRequest) (domain.ReplaceRolePermissionsResponse, error)
}

type RolePermissionReplacementHandler struct {
	usecase RolePermissionReplacementUseCase
	writer  *response.Writer
}

func NewRolePermissionReplacement(usecase RolePermissionReplacementUseCase, writer *response.Writer) (*RolePermissionReplacementHandler, error) {
	if usecase == nil {
		return nil, dictionary.ErrRolesHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrRolesHandlerWriterRequired
	}
	return &RolePermissionReplacementHandler{usecase: usecase, writer: writer}, nil
}

func (h *RolePermissionReplacementHandler) RegisterRoutes(router fiber.Router, authentication fiber.Handler) {
	router.Put("/roles/:role_id/permissions", authentication, h.ReplacePermissions)
}

func (h *RolePermissionReplacementHandler) ReplacePermissions(ctx fiber.Ctx) error {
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
	key, version, err := domain.ParseRolePermissionReplacementHeaders(keyValues, versionValues)
	if err != nil {
		return err
	}
	raw := bytes.TrimSpace(ctx.Body())
	if len(raw) == 0 || raw[0] != '{' || !utf8.Valid(ctx.Body()) {
		return fiber.ErrBadRequest
	}
	var body domain.ReplaceRolePermissionsBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return fiber.ErrBadRequest
	}
	result, err := h.usecase.Execute(ctx.Context(), actor, domain.ReplaceRolePermissionsRequest{RoleID: target, Version: version, IdempotencyKey: key, Permissions: body.Permissions, Reason: body.Reason})
	if err != nil {
		return err
	}
	return h.writer.Write(ctx, response.Result{Success: response.Success{Message: "Role permissions replaced successfully."}, Data: result})
}
