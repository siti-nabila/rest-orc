package dictionary

import (
	_ "embed"

	contractdictionary "github.com/siti-nabila/api-contracts/pkg/dictionary"
)

//go:embed validation_errors.yaml
var validationCatalog []byte

// Preserve the legacy namespace so moving the catalog does not change error identity.
var validationRegistry = contractdictionary.MustLoadYAML("users", validationCatalog)

var ErrInvalidPasswordCharacters = validationRegistry.MustNew("invalid_password_characters")

var (
	ErrPasswordMustDiffer       = validationRegistry.MustNew("password_must_differ")
	ErrInvalidProfileCharacters = validationRegistry.MustNew("invalid_profile_characters")
	ErrInvalidCountryCode       = validationRegistry.MustNew("invalid_country_code")
	ErrInvalidPhone             = validationRegistry.MustNew("invalid_phone")
)

var (
	ErrInvalidSessionID          = validationRegistry.MustNew("invalid_session_id")
	ErrInvalidSessionPagination  = validationRegistry.MustNew("invalid_session_pagination")
	ErrUnsupportedSessionControl = validationRegistry.MustNew("unsupported_session_control")
)

var (
	ErrInvalidSessionUserID         = validationRegistry.MustNew("invalid_session_user_id")
	ErrInvalidSessionIdempotencyKey = validationRegistry.MustNew("invalid_session_idempotency_key")
	ErrInvalidSessionVersion        = validationRegistry.MustNew("invalid_session_version")
)

var ErrInvalidUserID = validationRegistry.MustNew("invalid_user_id")

var ErrUsersMethodNotAllowed = validationRegistry.MustNew("method_not_allowed")

var ErrUnsupportedAccessControl = validationRegistry.MustNew("unsupported_access_control")

var (
	ErrInvalidUserStatus             = validationRegistry.MustNew("invalid_user_status")
	ErrInvalidStatusReasonCharacters = validationRegistry.MustNew("invalid_status_reason_characters")
)

var ErrInvalidInitialUserStatus = validationRegistry.MustNew("invalid_initial_user_status")

var (
	ErrInvalidRoleID          = validationRegistry.MustNew("invalid_role_id")
	ErrInvalidRolePagination  = validationRegistry.MustNew("invalid_role_pagination")
	ErrRepeatedRoleQuery      = validationRegistry.MustNew("repeated_role_query")
	ErrInvalidRoleApplication = validationRegistry.MustNew("invalid_role_application")
	ErrInvalidRoleStatuses    = validationRegistry.MustNew("invalid_role_statuses")
	ErrInvalidRoleKeyword     = validationRegistry.MustNew("invalid_role_keyword")
	ErrInvalidRoleCursor      = validationRegistry.MustNew("invalid_role_cursor")
	ErrUnsupportedRoleControl = validationRegistry.MustNew("unsupported_role_control")
)

var (
	ErrInvalidAssignmentRoleIDs     = validationRegistry.MustNew("invalid_assignment_role_ids")
	ErrInvalidAssignmentStatuses    = validationRegistry.MustNew("invalid_assignment_statuses")
	ErrUnsupportedAssignmentControl = validationRegistry.MustNew("unsupported_assignment_control")
)

var (
	ErrInvalidApplicationPagination  = validationRegistry.MustNew("invalid_application_pagination")
	ErrRepeatedApplicationQuery      = validationRegistry.MustNew("repeated_application_query")
	ErrInvalidApplicationStatuses    = validationRegistry.MustNew("invalid_application_statuses")
	ErrInvalidApplicationKeyword     = validationRegistry.MustNew("invalid_application_keyword")
	ErrInvalidApplicationCursor      = validationRegistry.MustNew("invalid_application_cursor")
	ErrUnsupportedApplicationControl = validationRegistry.MustNew("unsupported_application_control")
)

var (
	ErrInvalidPermissionPagination  = validationRegistry.MustNew("invalid_permission_pagination")
	ErrRepeatedPermissionQuery      = validationRegistry.MustNew("repeated_permission_query")
	ErrInvalidPermissionApplication = validationRegistry.MustNew("invalid_permission_application")
	ErrInvalidPermissionKeyword     = validationRegistry.MustNew("invalid_permission_keyword")
	ErrInvalidPermissionCursor      = validationRegistry.MustNew("invalid_permission_cursor")
	ErrUnsupportedPermissionControl = validationRegistry.MustNew("unsupported_permission_control")
)

var (
	ErrInvalidRoleDefinitionCode  = validationRegistry.MustNew("invalid_role_definition_code")
	ErrInvalidRoleName            = validationRegistry.MustNew("invalid_role_name")
	ErrInvalidRoleDescription     = validationRegistry.MustNew("invalid_role_description")
	ErrInvalidRolePermissionCodes = validationRegistry.MustNew("invalid_role_permission_codes")
	ErrRoleUpdateFieldsRequired   = validationRegistry.MustNew("role_update_fields_required")
	ErrInvalidRoleStatus          = validationRegistry.MustNew("invalid_role_status")
	ErrInvalidRoleStatusReason    = validationRegistry.MustNew("invalid_role_status_reason")
)

var (
	ErrRolePermissionSetRequired         = validationRegistry.MustNew("role_permission_set_required")
	ErrInvalidReplacementPermissionCodes = validationRegistry.MustNew("invalid_replacement_permission_codes")
)

var (
	ErrInvalidAuditPagination  = validationRegistry.MustNew("invalid_audit_pagination")
	ErrInvalidAuditCursor      = validationRegistry.MustNew("invalid_audit_cursor")
	ErrInvalidAuditSelector    = validationRegistry.MustNew("invalid_audit_selector")
	ErrAuditTargetTypeRequired = validationRegistry.MustNew("audit_target_type_required")
	ErrInvalidAuditTime        = validationRegistry.MustNew("invalid_audit_time")
	ErrInvalidAuditTimeRange   = validationRegistry.MustNew("invalid_audit_time_range")
	ErrUnsupportedAuditControl = validationRegistry.MustNew("unsupported_audit_control")
)

var (
	ErrInvalidEvaluationPermission = validationRegistry.MustNew("invalid_evaluation_permission")
	ErrEvaluationNamespaceMismatch = validationRegistry.MustNew("evaluation_namespace_mismatch")
)
