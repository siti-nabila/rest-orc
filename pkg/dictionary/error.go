package dictionary

import (
	_ "embed"

	errorpackage "github.com/siti-nabila/error-package"
)

var (
	//go:embed err_list.yaml
	errorList []byte

	errorPack = mustLoadErrorDictionary(errorList)

	ErrInvalidBrowserOrigins        = errorPack.New("invalid_browser_origins")
	ErrInvalidCSRFSecret            = errorPack.New("invalid_csrf_secret")
	ErrSessionDependencyRequired    = errorPack.New("session_dependency_required")
	ErrSessionRequestRequired       = errorPack.New("session_request_required")
	ErrSessionResultInvalid         = errorPack.New("session_result_invalid")
	ErrBrowserPolicyRequired        = errorPack.New("browser_policy_required")
	ErrCSRFGenerationFailed         = errorPack.New("csrf_generation_failed")
	ErrValueRequired                = errorPack.New("value_required")
	ErrPortOutOfRange               = errorPack.New("port_out_of_range")
	ErrValueNotPositive             = errorPack.New("value_not_positive")
	ErrAbsoluteURLRequired          = errorPack.New("absolute_url_required")
	ErrUnsupportedURLScheme         = errorPack.New("unsupported_url_scheme")
	ErrHTTPSRequired                = errorPack.New("https_required")
	ErrTLSEnabledForHTTPS           = errorPack.New("tls_enabled_for_https")
	ErrInvalidServiceToken          = errorPack.New("invalid_service_token")
	ErrServiceCredentialsRequireTLS = errorPack.New("service_credentials_require_tls")

	ErrApplicationConfigurationRequired   = errorPack.New("application_configuration_required")
	ErrListenContextRequired              = errorPack.New("listen_context_required")
	ErrHTTPRoundTripperRequired           = errorPack.New("http_round_tripper_required")
	ErrHTTPRequestContextRequired         = errorPack.New("http_request_context_required")
	ErrHTTPRequestRequired                = errorPack.New("http_request_required")
	ErrHTTPRequestURLRequired             = errorPack.New("http_request_url_required")
	ErrHTTPResponseBodyRequired           = errorPack.New("http_response_body_required")
	ErrUserProfileServiceRequired         = errorPack.New("user_profile_service_required")
	ErrUpdateUserRequestRequired          = errorPack.New("update_user_request_required")
	ErrUpdateUserResponseRequired         = errorPack.New("update_user_response_required")
	ErrUserStatusServiceRequired          = errorPack.New("user_status_service_required")
	ErrChangeUserStatusRequestRequired    = errorPack.New("change_user_status_request_required")
	ErrChangeUserStatusResponseRequired   = errorPack.New("change_user_status_response_required")
	ErrUserDetailServiceRequired          = errorPack.New("user_detail_service_required")
	ErrGetUserRequestRequired             = errorPack.New("get_user_request_required")
	ErrGetUserResponseRequired            = errorPack.New("get_user_response_required")
	ErrGRPCProfileServiceRequired         = errorPack.New("grpc_profile_service_required")
	ErrGRPCProfileRequestRequired         = errorPack.New("grpc_profile_request_required")
	ErrGRPCProfileResponseRequired        = errorPack.New("grpc_profile_response_required")
	ErrGRPCPasswordServiceRequired        = errorPack.New("grpc_password_service_required")
	ErrGRPCChangePasswordRequestRequired  = errorPack.New("grpc_change_password_request_required")
	ErrGRPCChangePasswordResponseRequired = errorPack.New("grpc_change_password_response_required")
	ErrGRPCAuthTransportRequired          = errorPack.New("grpc_auth_transport_required")
	ErrGRPCAuthServiceRequired            = errorPack.New("grpc_auth_service_required")
	ErrGRPCAuthRequestContextRequired     = errorPack.New("grpc_auth_request_context_required")
	ErrGRPCAuthListUsersRequestRequired   = errorPack.New("grpc_auth_list_users_request_required")
	ErrGRPCAuthMeResponseRequired         = errorPack.New("grpc_auth_me_response_required")
	ErrGRPCAuthListUsersResponseRequired  = errorPack.New(
		"grpc_auth_list_users_response_required",
	)
	ErrUsersRepositoryClientRequired    = errorPack.New("users_repository_client_required")
	ErrUsersRepositoryContextRequired   = errorPack.New("users_repository_context_required")
	ErrUsersRepositoryListItemRequired  = errorPack.New("users_repository_list_item_required")
	ErrUsersGatewayClientRequired       = ErrUsersRepositoryClientRequired
	ErrUsersGatewayContextRequired      = ErrUsersRepositoryContextRequired
	ErrUsersGatewayListItemRequired     = ErrUsersRepositoryListItemRequired
	ErrAuthenticatorClientRequired      = errorPack.New("authenticator_client_required")
	ErrAuthenticatorContextRequired     = errorPack.New("authenticator_context_required")
	ErrAuthenticationMiddlewareRequired = errorPack.New(
		"authentication_middleware_required",
	)
	ErrUsersUseCaseRepositoryRequired     = errorPack.New("users_usecase_repository_required")
	ErrUsersUseCaseGatewayRequired        = ErrUsersUseCaseRepositoryRequired
	ErrUsersUseCaseContextRequired        = errorPack.New("users_usecase_context_required")
	ErrUsersHandlerUseCaseRequired        = errorPack.New("users_handler_usecase_required")
	ErrUsersHandlerResponseWriterRequired = errorPack.New(
		"users_handler_response_writer_required",
	)
	// Auth guards retain the existing error identities after the ownership move.
	ErrAuthGatewayClientRequired         = ErrUsersGatewayClientRequired
	ErrAuthGatewayContextRequired        = ErrUsersGatewayContextRequired
	ErrAuthUseCaseGatewayRequired        = ErrUsersUseCaseGatewayRequired
	ErrAuthUseCaseContextRequired        = ErrUsersUseCaseContextRequired
	ErrAuthHandlerUseCaseRequired        = ErrUsersHandlerUseCaseRequired
	ErrAuthHandlerResponseWriterRequired = errorPack.New("auth_handler_response_writer_required")
	ErrGRPCAuthRegisterRequestRequired   = errorPack.New("grpc_auth_register_request_required")
	ErrGRPCAuthRegisterResponseRequired  = errorPack.New("grpc_auth_register_response_required")
	ErrGRPCAuthLoginRequestRequired      = errorPack.New("grpc_auth_login_request_required")
	ErrGRPCAuthLoginResponseRequired     = errorPack.New("grpc_auth_login_response_required")
)

func mustLoadErrorDictionary(data []byte) errorpackage.DictionaryPack {
	errorpackage.SetLanguage(string(errorpackage.English))

	dictionary := errorpackage.NewErrYamlPackage()
	if err := dictionary.LoadBytes(data); err != nil {
		panic(err)
	}
	return dictionary
}

var (
	ErrUserCreationServiceRequired = errorPack.New("user_creation_service_required")
	ErrCreateUserRequestRequired   = errorPack.New("create_user_request_required")
	ErrCreateUserResponseRequired  = errorPack.New("create_user_response_required")
)

var (
	ErrRolesUseCaseGatewayRequired = errorPack.New("roles_usecase_gateway_required")
	ErrRolesGatewayClientRequired  = errorPack.New("roles_gateway_client_required")
	ErrRolesGatewayContextRequired = errorPack.New("roles_gateway_context_required")
	ErrRolesHandlerUseCaseRequired = errorPack.New("roles_handler_usecase_required")
	ErrRolesHandlerWriterRequired  = errorPack.New("roles_handler_writer_required")
)

var (
	ErrRoleCatalogServiceRequired = errorPack.New("role_catalog_service_required")
	ErrListRolesRequestRequired   = errorPack.New("list_roles_request_required")
	ErrListRolesResponseRequired  = errorPack.New("list_roles_response_required")
	ErrGetRoleRequestRequired     = errorPack.New("get_role_request_required")
	ErrGetRoleResponseRequired    = errorPack.New("get_role_response_required")
)

var (
	ErrUserRoleManagementServiceRequired = errorPack.New("user_role_management_service_required")
	ErrListUserRolesRequestRequired      = errorPack.New("list_user_roles_request_required")
	ErrListUserRolesResponseRequired     = errorPack.New("list_user_roles_response_required")
	ErrGrantUserRolesRequestRequired     = errorPack.New("grant_user_roles_request_required")
	ErrGrantUserRolesResponseRequired    = errorPack.New("grant_user_roles_response_required")
	ErrRevokeUserRolesRequestRequired    = errorPack.New("revoke_user_roles_request_required")
	ErrRevokeUserRolesResponseRequired   = errorPack.New("revoke_user_roles_response_required")
)

var (
	ErrApplicationCatalogServiceRequired  = errorPack.New("application_catalog_service_required")
	ErrListApplicationsRequestRequired    = errorPack.New("list_applications_request_required")
	ErrListApplicationsResponseRequired   = errorPack.New("list_applications_response_required")
	ErrApplicationsUseCaseGatewayRequired = errorPack.New("applications_usecase_gateway_required")
	ErrApplicationsGatewayClientRequired  = errorPack.New("applications_gateway_client_required")
	ErrApplicationsGatewayContextRequired = errorPack.New("applications_gateway_context_required")
	ErrApplicationsHandlerUseCaseRequired = errorPack.New("applications_handler_usecase_required")
	ErrApplicationsHandlerWriterRequired  = errorPack.New("applications_handler_writer_required")
)

var (
	ErrUserApplicationAccessServiceRequired      = errorPack.New("user_application_access_service_required")
	ErrApplicationAccessServiceRequired          = errorPack.New("application_access_service_required")
	ErrListUserApplicationAccessRequestRequired  = errorPack.New("list_user_application_access_request_required")
	ErrListUserApplicationAccessResponseRequired = errorPack.New("list_user_application_access_response_required")
	ErrGrantApplicationAccessRequestRequired     = errorPack.New("grant_application_access_request_required")
	ErrGrantApplicationAccessResponseRequired    = errorPack.New("grant_application_access_response_required")
	ErrRevokeApplicationAccessRequestRequired    = errorPack.New("revoke_application_access_request_required")
	ErrRevokeApplicationAccessResponseRequired   = errorPack.New("revoke_application_access_response_required")
)

var (
	ErrPermissionCatalogServiceRequired  = errorPack.New("permission_catalog_service_required")
	ErrListPermissionsRequestRequired    = errorPack.New("list_permissions_request_required")
	ErrListPermissionsResponseRequired   = errorPack.New("list_permissions_response_required")
	ErrPermissionsUseCaseGatewayRequired = errorPack.New("permissions_usecase_gateway_required")
	ErrPermissionsGatewayClientRequired  = errorPack.New("permissions_gateway_client_required")
	ErrPermissionsGatewayContextRequired = errorPack.New("permissions_gateway_context_required")
	ErrPermissionsHandlerUseCaseRequired = errorPack.New("permissions_handler_usecase_required")
	ErrPermissionsHandlerWriterRequired  = errorPack.New("permissions_handler_writer_required")
)

var (
	ErrRoleCreationServiceRequired      = errorPack.New("role_creation_service_required")
	ErrCreateRoleRequestRequired        = errorPack.New("create_role_request_required")
	ErrCreateRoleResponseRequired       = errorPack.New("create_role_response_required")
	ErrRoleUpdateServiceRequired        = errorPack.New("role_update_service_required")
	ErrUpdateRoleRequestRequired        = errorPack.New("update_role_request_required")
	ErrUpdateRoleResponseRequired       = errorPack.New("update_role_response_required")
	ErrRoleStatusServiceRequired        = errorPack.New("role_status_service_required")
	ErrChangeRoleStatusRequestRequired  = errorPack.New("change_role_status_request_required")
	ErrChangeRoleStatusResponseRequired = errorPack.New("change_role_status_response_required")
)

var (
	ErrRolePermissionReplacementServiceRequired = errorPack.New("role_permission_replacement_service_required")
	ErrReplaceRolePermissionsRequestRequired    = errorPack.New("replace_role_permissions_request_required")
	ErrReplaceRolePermissionsResponseRequired   = errorPack.New("replace_role_permissions_response_required")
)

var (
	ErrEffectivePermissionsServiceRequired        = errorPack.New("effective_permissions_service_required")
	ErrGetMyEffectivePermissionsRequestRequired   = errorPack.New("get_my_effective_permissions_request_required")
	ErrGetUserEffectivePermissionsRequestRequired = errorPack.New("get_user_effective_permissions_request_required")
	ErrEffectivePermissionsResponseRequired       = errorPack.New("effective_permissions_response_required")
)

var ErrAuditUseCaseGatewayRequired = errorPack.New("audit_usecase_gateway_required")

var (
	ErrAuditLogServiceRequired       = errorPack.New("audit_log_service_required")
	ErrListAuditLogsRequestRequired  = errorPack.New("list_audit_logs_request_required")
	ErrListAuditLogsResponseRequired = errorPack.New("list_audit_logs_response_required")
	ErrAuditGatewayClientRequired    = errorPack.New("audit_gateway_client_required")
	ErrAuditGatewayContextRequired   = errorPack.New("audit_gateway_context_required")
	ErrAuditHandlerUseCaseRequired   = errorPack.New("audit_handler_usecase_required")
	ErrAuditHandlerWriterRequired    = errorPack.New("audit_handler_writer_required")
)

var (
	ErrAuthorizationUseCaseGatewayRequired = errorPack.New("authorization_usecase_gateway_required")
	ErrAccessEvaluationServiceRequired     = errorPack.New("access_evaluation_service_required")
	ErrEvaluateAccessRequestRequired       = errorPack.New("evaluate_access_request_required")
	ErrEvaluateAccessResponseRequired      = errorPack.New("evaluate_access_response_required")
	ErrAuthorizationGatewayClientRequired  = errorPack.New("authorization_gateway_client_required")
	ErrAuthorizationGatewayContextRequired = errorPack.New("authorization_gateway_context_required")
	ErrAuthorizationHandlerUseCaseRequired = errorPack.New("authorization_handler_usecase_required")
	ErrAuthorizationHandlerWriterRequired  = errorPack.New("authorization_handler_writer_required")
)
