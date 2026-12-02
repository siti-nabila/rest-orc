package handler

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	"github.com/siti-nabila/rest-orc/internal/response"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type PermissionListUseCase interface {
	Execute(context.Context, domain.PermissionActor, domain.PermissionListInput) (domain.PermissionPage[domain.Permission], error)
}
type PermissionCatalogHandler struct {
	list   PermissionListUseCase
	writer *response.Writer
}

func New(list PermissionListUseCase, writer *response.Writer) (*PermissionCatalogHandler, error) {
	if list == nil {
		return nil, dictionary.ErrPermissionsHandlerUseCaseRequired
	}
	if writer == nil {
		return nil, dictionary.ErrPermissionsHandlerWriterRequired
	}
	return &PermissionCatalogHandler{list: list, writer: writer}, nil
}
func (h *PermissionCatalogHandler) RegisterRoutes(router fiber.Router, authentication fiber.Handler) {
	router.Get("/permissions/options", authentication, h.Options)
	router.Get("/permissions", authentication, h.List)
}
func permissionReadInput(c fiber.Ctx) (domain.PermissionActor, domain.PermissionListInput, error) {
	c.Set(fiber.HeaderCacheControl, "no-store")
	p, ok := requestauth.PrincipalFromContext(c.Context())
	if !ok || p.ID == 0 {
		return domain.PermissionActor{}, nil, common.ErrUnauthorized
	}
	input := domain.PermissionListInput{}
	c.Request().URI().QueryArgs().VisitAll(func(k, v []byte) { key := string(k); input[key] = append(input[key], string(v)) })
	return domain.PermissionActor{UserID: p.ID, MustChangePassword: p.MustChangePassword, Permissions: p.Permissions}, input, nil
}
func (h *PermissionCatalogHandler) List(c fiber.Ctx) error {
	a, input, err := permissionReadInput(c)
	if err != nil {
		return err
	}
	out, err := h.list.Execute(c.Context(), a, input)
	if err != nil {
		return err
	}
	return h.writer.Write(c, response.Result{Success: response.Success{Message: "Permissions retrieved successfully."}, Data: out})
}
func (h *PermissionCatalogHandler) Options(c fiber.Ctx) error {
	a, input, err := permissionReadInput(c)
	if err != nil {
		return err
	}
	page, err := h.list.Execute(c.Context(), a, input)
	if err != nil {
		return err
	}
	items := make([]domain.PermissionOption, len(page.Items))
	for i, permission := range page.Items {
		items[i] = domain.PermissionOption{Value: permission.Code, Label: permission.Code + " - " + permission.Description}
	}
	out := domain.PermissionPage[domain.PermissionOption]{
		Items: items, Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: page.TotalPages,
		HasNext: page.HasNext, HasPrev: page.HasPrev, NextCursor: page.NextCursor,
	}
	return h.writer.Write(c, response.Result{Success: response.Success{Message: "Permission options retrieved successfully."}, Data: out})
}
