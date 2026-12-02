package handler

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	"github.com/siti-nabila/rest-orc/internal/response"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type ListUseCase interface {
	Execute(context.Context, domain.Actor, domain.Input) (domain.Page, error)
}
type Handler struct {
	list   ListUseCase
	writer *response.Writer
}

func New(list ListUseCase, writer *response.Writer) (*Handler, error) {
	if list == nil {
		return nil, dictionary.ErrAuditHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrAuditHandlerWriterRequired
	}
	return &Handler{list: list, writer: writer}, nil
}
func (h *Handler) RegisterRoutes(router fiber.Router, authentication fiber.Handler) {
	router.Add([]string{fiber.MethodGet, fiber.MethodHead}, "/audit-logs", authentication, h.List)
}
func (h *Handler) List(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	p, ok := requestauth.PrincipalFromContext(c.Context())
	if !ok || p.ID == 0 {
		return common.ErrUnauthorized
	}
	input := domain.Input{}
	c.Request().URI().QueryArgs().VisitAll(func(k, v []byte) {
		key := string(k)
		input[key] = append(input[key], string(v))
	})
	out, err := h.list.Execute(c.Context(), domain.Actor{UserID: p.ID, MustChangePassword: p.MustChangePassword, Permissions: p.Permissions}, input)
	if err != nil {
		return err
	}
	return h.writer.Write(c, response.Result{Success: response.Success{Message: "Audit logs retrieved successfully."}, Data: out})
}
