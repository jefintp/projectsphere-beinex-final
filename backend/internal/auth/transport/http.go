package transport

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func BindJSON(c *gin.Context, destination any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return auth.ErrInvalidRequest
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return auth.ErrInvalidRequest
	}
	return nil
}

func WriteError(c *gin.Context, err error) {
	var authError *auth.Error
	if !errors.As(err, &authError) {
		authError = auth.ErrInternal
	}
	if authError.Status >= http.StatusInternalServerError {
		slog.Error("authentication request failed", "code", authError.Code)
	}
	c.AbortWithStatusJSON(authError.Status, ErrorResponse{
		Error: ErrorBody{Code: authError.Code, Message: authError.Message},
	})
}
