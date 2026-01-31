package errors

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yourorg/coin-service/internal/apperr"
)

func ToHTTPError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, apperr.ErrInvalidInput):
		return echo.NewHTTPError(http.StatusBadRequest, ErrorResponse{Error: "invalid_input"})
	case errors.Is(err, apperr.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, ErrorResponse{Error: "not_found"})
	}

	return echo.NewHTTPError(http.StatusInternalServerError, ErrorResponse{Error: "internal_error"})
}
