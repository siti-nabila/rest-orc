package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	gateway "github.com/siti-nabila/rest-orc/internal/features/users/gateway/authservice"
	"github.com/siti-nabila/rest-orc/internal/features/users/handler"
	"github.com/siti-nabila/rest-orc/internal/features/users/usecase"
	"github.com/siti-nabila/rest-orc/internal/response"
)

func registerEffectivePermissionsRoutes(routes routeGroups, meRoutes fiber.Router, client *authservice.Client, writer *response.Writer) error {
	g, err := gateway.NewEffectivePermissions(client)
	if err != nil {
		return err
	}
	self, err := usecase.NewGetMyEffectivePermissions(g)
	if err != nil {
		return err
	}
	target, err := usecase.NewGetUserEffectivePermissions(g)
	if err != nil {
		return err
	}
	h, err := handler.NewEffectivePermissions(self, target, writer)
	if err != nil {
		return err
	}
	h.RegisterSelfRoutes(meRoutes)
	h.RegisterTargetRoutes(routes.router, routes.authentication)
	return nil
}
