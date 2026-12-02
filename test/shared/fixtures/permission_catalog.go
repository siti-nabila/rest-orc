package fixtures

import (
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
)

func PermissionItem() *permissionv1.PermissionItem {
	return &permissionv1.PermissionItem{Id: 7, ApplicationId: 5, ApplicationCode: "clm", Code: "clm.document.read", Description: " Legacy NAME\té "}
}
func PermissionList() *permissionv1.ListPermissionsResponse {
	return &permissionv1.ListPermissionsResponse{Items: []*permissionv1.PermissionItem{PermissionItem()}, Meta: &paginatorv1.PageMeta{Page: 1, Limit: 20, Total: 1, TotalPages: 1}}
}

const PermissionJSON = `{"id":7,"application_id":5,"application_code":"clm","code":"clm.document.read","description":" Legacy NAME\té "}`
