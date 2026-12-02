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

type RoleCreationUseCase interface {
	Execute(context.Context, domain.Actor, domain.CreateRoleRequest) (domain.Detail, error)
}

type RoleCreationHandler struct {
	usecase RoleCreationUseCase
	writer  *response.Writer
}

func NewRoleCreation(usecase RoleCreationUseCase, writer *response.Writer) (*RoleCreationHandler, error) {
	if usecase == nil {
		return nil, dictionary.ErrRolesHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrRolesHandlerWriterRequired
	}
	return &RoleCreationHandler{usecase: usecase, writer: writer}, nil
}

func (h *RoleCreationHandler) RegisterRoutes(router fiber.Router, authentication fiber.Handler) {
	router.Post("/roles", authentication, h.Create)
}

func (h *RoleCreationHandler) Create(ctx fiber.Ctx) error {
	actor, err := actorFromRequest(ctx)
	if err != nil {
		return err
	}
	// Preserve the parsed header value; HTTP processing may already remove edge OWS.
	values := ctx.Request().Header.PeekAll("Idempotency-Key")
	keys := make([]string, len(values))
	for i, value := range values {
		keys[i] = string(value)
	}
	key, err := domain.ParseRoleCreationKey(keys)
	if err != nil {
		return err
	}
	raw := bytes.TrimSpace(ctx.Body())
	if len(raw) == 0 || raw[0] != '{' || !utf8.Valid(ctx.Body()) {
		return fiber.ErrBadRequest
	}
	var body domain.CreateRoleBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return fiber.ErrBadRequest
	}
	result, err := h.usecase.Execute(ctx.Context(), actor, domain.CreateRoleRequest{Body: body, IdempotencyKey: key})
	if err != nil {
		return err
	}
	return h.writer.Write(ctx, response.Result{Success: response.Success{Message: "Role created successfully."}, Data: result})
}
