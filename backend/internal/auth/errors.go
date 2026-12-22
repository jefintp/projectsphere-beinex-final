package auth

import "fmt"

type Error struct {
	Status  int
	Code    string
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

var (
	ErrInvalidRequest        = &Error{Status: 400, Code: "invalid_request", Message: "The request is invalid."}
	ErrCurrentPassword       = &Error{Status: 400, Code: "current_password_invalid", Message: "The current password is incorrect."}
	ErrPayloadTooLarge       = &Error{Status: 413, Code: "payload_too_large", Message: "The uploaded file exceeds the allowed size."}
	ErrUnsupportedMediaType  = &Error{Status: 415, Code: "unsupported_media_type", Message: "This file type is not allowed."}
	ErrInvalidLogin          = &Error{Status: 401, Code: "invalid_credentials", Message: "Email or password is incorrect."}
	ErrUnauthorized          = &Error{Status: 401, Code: "unauthorized", Message: "Authentication is required."}
	ErrInvalidToken          = &Error{Status: 401, Code: "invalid_token", Message: "The access token is invalid or expired."}
	ErrForbidden             = &Error{Status: 403, Code: "forbidden", Message: "You are not allowed to perform this action."}
	ErrNotFound              = &Error{Status: 404, Code: "resource_not_found", Message: "The requested resource was not found."}
	ErrInvalidRole           = &Error{Status: 400, Code: "invalid_role", Message: "The requested organization role is not valid."}
	ErrConflict              = &Error{Status: 409, Code: "account_conflict", Message: "An account with those details already exists."}
	ErrProjectMemberConflict = &Error{
		Status:  409,
		Code:    "project_member_conflict",
		Message: "This user is already a member of the project.",
	}
	ErrArchivedProject = &Error{
		Status:  409,
		Code:    "project_archived",
		Message: "Project members cannot be changed while the project is archived.",
	}
	ErrTaskStatusConflict = &Error{
		Status:  409,
		Code:    "task_status_conflict",
		Message: "The task status has changed or the requested transition is not permitted.",
	}
	ErrCommentConflict = &Error{
		Status:  409,
		Code:    "comment_conflict",
		Message: "The comment could not be saved due to a conflicting record.",
	}
	ErrTaskHasDependents = &Error{
		Status:  409,
		Code:    "task_has_dependents",
		Message: "The task cannot be deleted while it has comments or attachments.",
	}
	ErrSharedProfile = &Error{
		Status:  409,
		Code:    "shared_account_profile",
		Message: "This account is shared with another organization and its global profile cannot be changed here.",
	}
	ErrTenantContext = &Error{
		Status:  409,
		Code:    "organization_context_required",
		Message: "This account has multiple organizations; organization selection is not available yet.",
	}
	ErrInternal = &Error{Status: 500, Code: "internal_error", Message: "An unexpected error occurred."}
)

func Internal(cause error) error {
	return &Error{
		Status:  ErrInternal.Status,
		Code:    ErrInternal.Code,
		Message: ErrInternal.Message,
		Cause:   cause,
	}
}
