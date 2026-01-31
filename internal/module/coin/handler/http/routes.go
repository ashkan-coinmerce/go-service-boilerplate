package http

import "github.com/labstack/echo/v4"

func (h *Handler) RegisterRoutes(g *echo.Group) {
	g.POST("/coins", h.CreateCoin)
	g.GET("/coins", h.ListCoins)
	g.GET("/coins/:id", h.GetCoin)
}
