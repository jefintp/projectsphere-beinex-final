package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/transport"
	"projectsphere/backend/internal/comments/dto"
)

type CommentService interface {
	ListComments(context.Context, authdto.Principal, uuid.UUID) (dto.CommentListResponse, error)
	CreateComment(
		context.Context,
		authdto.Principal,
		uuid.UUID,
		dto.CreateCommentRequest,
	) (dto.CommentResponse, error)
}

type Handler struct {
	service CommentService
}

func New(service CommentService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListComments(c *gin.Context) {
	taskID, ok := requestedTaskID(c)
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	comments, err := h.service.ListComments(c.Request.Context(), principal, taskID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, comments)
}

func (h *Handler) CreateComment(c *gin.Context) {
	taskID, ok := requestedTaskID(c)
	if !ok {
		return
	}
	var request dto.CreateCommentRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	comment, err := h.service.CreateComment(c.Request.Context(), principal, taskID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"comment": comment})
}

func authenticatedPrincipal(c *gin.Context) (authdto.Principal, bool) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
	}
	return principal, ok
}

func requestedTaskID(c *gin.Context) (uuid.UUID, bool) {
	taskID, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return uuid.Nil, false
	}
	return taskID, true
}
