package http

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	httpErrors "github.com/yourorg/coin-service/internal/infrastructure/http/errors"
)

type Handler struct {
	svc CoinService
}

func New(svc CoinService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateCoin(c echo.Context) error {
	var req CreateCoinRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{"error": "invalid_json"})
	}

	coin, err := h.svc.CreateCoin(c.Request().Context(), req.Symbol, req.Name)
	if err != nil {
		return httpErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusCreated, coin)
}

func (h *Handler) ListCoins(c echo.Context) error {
	coins, err := h.svc.ListCoins(c.Request().Context())
	if err != nil {
		return httpErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, coins)
}

func (h *Handler) GetCoin(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, map[string]string{"error": "invalid_id"})
	}

	coin, err := h.svc.GetCoin(c.Request().Context(), id)
	if err != nil {
		return httpErrors.ToHTTPError(err)
	}
	return c.JSON(http.StatusOK, coin)
}

func parseInt(v string, def int) int {
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
