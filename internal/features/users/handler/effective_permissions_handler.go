package handler

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	"github.com/siti-nabila/rest-orc/internal/response"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type MyEffectivePermissionsUseCase interface {
	Execute(context.Context, domain.EffectivePermissionsActor, domain.EffectivePermissionsInput) (domain.EffectivePermissions, error)
}
type UserEffectivePermissionsUseCase interface {
	Execute(context.Context, domain.EffectivePermissionsActor, domain.UserEffectivePermissionsRequest) (domain.EffectivePermissions, error)
}
type EffectivePermissionsHandler struct {
	self   MyEffectivePermissionsUseCase
	target UserEffectivePermissionsUseCase
	writer *response.Writer
}

func NewEffectivePermissions(self MyEffectivePermissionsUseCase, target UserEffectivePermissionsUseCase, writer *response.Writer) (*EffectivePermissionsHandler, error) {
	if self == nil || target == nil {
		return nil, dictionary.ErrUsersHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrUsersHandlerResponseWriterRequired
	}
	return &EffectivePermissionsHandler{self: self, target: target, writer: writer}, nil
}

// RegisterSelfRoutes uses the already authenticated me group, avoiding a second Me.
func (h *EffectivePermissionsHandler) RegisterSelfRoutes(meRoutes fiber.Router) {
	meRoutes.Add([]string{fiber.MethodGet, fiber.MethodHead}, "/effective-permissions", h.GetMyEffectivePermissions)
}
func (h *EffectivePermissionsHandler) RegisterTargetRoutes(router fiber.Router, authentication fiber.Handler) {
	router.Add([]string{fiber.MethodGet, fiber.MethodHead}, "/users/:user_id/effective-permissions", authentication, h.GetUserEffectivePermissions)
}

func effectivePermissionsActor(c fiber.Ctx) (domain.EffectivePermissionsActor, error) {
	c.Set(fiber.HeaderCacheControl, "no-store")
	p, ok := requestauth.PrincipalFromContext(c.Context())
	if !ok || p.ID == 0 {
		return domain.EffectivePermissionsActor{}, common.ErrUnauthorized
	}
	return domain.EffectivePermissionsActor{UserID: p.ID, MustChangePassword: p.MustChangePassword, Permissions: p.Permissions}, nil
}
func effectivePermissionsInput(c fiber.Ctx) domain.EffectivePermissionsInput {
	input := domain.EffectivePermissionsInput{}
	c.Request().URI().QueryArgs().VisitAll(func(k, v []byte) {
		if string(k) == "application_code" {
			input["application_code"] = append(input["application_code"], string(v))
		}
	})
	return input
}
func (h *EffectivePermissionsHandler) GetMyEffectivePermissions(c fiber.Ctx) error {
	a, err := effectivePermissionsActor(c)
	if err != nil {
		return err
	}
	out, err := h.self.Execute(c.Context(), a, effectivePermissionsInput(c))
	if err != nil {
		return err
	}
	return h.writer.Write(c, response.Result{Success: response.Success{Message: "Effective permissions retrieved successfully."}, Data: out})
}
func (h *EffectivePermissionsHandler) GetUserEffectivePermissions(c fiber.Ctx) error {
	a, err := effectivePermissionsActor(c)
	if err != nil {
		return err
	}
	out, err := h.target.Execute(c.Context(), a, domain.UserEffectivePermissionsRequest{UserID: c.Params("user_id"), Input: effectivePermissionsInput(c)})
	if err != nil {
		return err
	}
	return h.writer.Write(c, response.Result{Success: response.Success{Message: "Effective permissions retrieved successfully."}, Data: out})
}
