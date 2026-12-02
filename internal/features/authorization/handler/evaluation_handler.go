package handler

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	"github.com/siti-nabila/rest-orc/internal/response"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type EvaluateUseCase interface {
	Execute(context.Context, domain.Actor, domain.Input) (domain.Decision, error)
}
type Handler struct {
	evaluate EvaluateUseCase
	writer   *response.Writer
}

func New(evaluate EvaluateUseCase, writer *response.Writer) (*Handler, error) {
	if evaluate == nil {
		return nil, dictionary.ErrAuthorizationHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrAuthorizationHandlerWriterRequired
	}
	return &Handler{evaluate: evaluate, writer: writer}, nil
}

// RegisterRoutes receives the already authenticated me group, not a second Me.
func (h *Handler) RegisterRoutes(meRoutes fiber.Router) {
	meRoutes.Add([]string{fiber.MethodGet, fiber.MethodHead}, "/access-evaluation", h.Evaluate)
}
func (h *Handler) Evaluate(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	p, ok := requestauth.PrincipalFromContext(c.Context())
	if !ok || p.ID == 0 {
		return common.ErrUnauthorized
	}
	input := domain.Input{}
	c.Request().URI().QueryArgs().VisitAll(func(k, v []byte) {
		key := string(k)
		if key == "application_code" || key == "permission_code" {
			input[key] = append(input[key], string(v))
		}
	})
	out, err := h.evaluate.Execute(c.Context(), domain.Actor{UserID: p.ID, MustChangePassword: p.MustChangePassword}, input)
	if err != nil {
		return err
	}
	return h.writer.Write(c, response.Result{Success: response.Success{Message: "Access evaluated successfully."}, Data: out})
}
