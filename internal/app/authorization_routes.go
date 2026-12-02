package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	gateway "github.com/siti-nabila/rest-orc/internal/features/authorization/gateway/authservice"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/handler"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/usecase"
	"github.com/siti-nabila/rest-orc/internal/response"
)

func registerAuthorizationRoutes(meRoutes fiber.Router, client *authservice.Client, writer *response.Writer) error {
	g, err := gateway.New(client)
	if err != nil {
		return err
	}
	evaluate, err := usecase.NewEvaluate(g)
	if err != nil {
		return err
	}
	h, err := handler.New(evaluate, writer)
	if err != nil {
		return err
	}
	h.RegisterRoutes(meRoutes)
	return nil
}
