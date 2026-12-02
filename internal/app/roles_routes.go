package app

import (
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	gateway "github.com/siti-nabila/rest-orc/internal/features/roles/gateway/authservice"
	"github.com/siti-nabila/rest-orc/internal/features/roles/handler"
	"github.com/siti-nabila/rest-orc/internal/features/roles/usecase"
	"github.com/siti-nabila/rest-orc/internal/response"
)

func registerRolesRoutes(routes routeGroups, client *authservice.Client, writer *response.Writer) error {
	g, err := gateway.New(client)
	if err != nil {
		return err
	}
	list, err := usecase.NewList(g)
	if err != nil {
		return err
	}
	get, err := usecase.NewGet(g)
	if err != nil {
		return err
	}
	h, err := handler.New(list, get, writer)
	if err != nil {
		return err
	}
	h.RegisterRoutes(routes.router, routes.authentication)
	creationGateway, err := gateway.NewRoleCreation(client)
	if err != nil {
		return err
	}
	create, err := usecase.NewCreateRole(creationGateway)
	if err != nil {
		return err
	}
	creationHandler, err := handler.NewRoleCreation(create, writer)
	if err != nil {
		return err
	}
	creationHandler.RegisterRoutes(routes.router, routes.authentication)
	updateGateway, err := gateway.NewRoleUpdate(client)
	if err != nil {
		return err
	}
	update, err := usecase.NewUpdateRole(updateGateway)
	if err != nil {
		return err
	}
	updateHandler, err := handler.NewRoleUpdate(update, writer)
	if err != nil {
		return err
	}
	updateHandler.RegisterRoutes(routes.router, routes.authentication)
	statusGateway, err := gateway.NewRoleStatus(client)
	if err != nil {
		return err
	}
	status, err := usecase.NewChangeRoleStatus(statusGateway)
	if err != nil {
		return err
	}
	statusHandler, err := handler.NewRoleStatus(status, writer)
	if err != nil {
		return err
	}
	statusHandler.RegisterRoutes(routes.router, routes.authentication)
	replacementGateway, err := gateway.NewRolePermissionReplacement(client)
	if err != nil {
		return err
	}
	replacement, err := usecase.NewReplaceRolePermissions(replacementGateway)
	if err != nil {
		return err
	}
	replacementHandler, err := handler.NewRolePermissionReplacement(replacement, writer)
	if err != nil {
		return err
	}
	replacementHandler.RegisterRoutes(routes.router, routes.authentication)
	return nil
}
