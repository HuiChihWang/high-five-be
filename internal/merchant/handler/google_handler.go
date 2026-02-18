package handler

import (
	"fmt"
	http2 "high-five-be/foundation/http"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/usecase"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type GoogleHandler struct {
	googleUseCase *usecase.GoogleUseCase
	frontendURL   string
}

func NewGoogleHandler(googleUseCase *usecase.GoogleUseCase, frontendURL string) *GoogleHandler {
	return &GoogleHandler{googleUseCase: googleUseCase, frontendURL: frontendURL}
}

func (h *GoogleHandler) Connect(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	authURL, err := h.googleUseCase.GetAuthURL(userID)
	if err != nil {
		http2.InternalError(c, err.Error())
		return
	}

	http2.OK(c, ConnectResponse{AuthURL: authURL})
}

// Callback godoc

func (h *GoogleHandler) Callback(c *gin.Context) {
	state := c.Query("state")
	code := c.Query("code")

	if state == "" || code == "" {
		h.redirectToFrontend(c, "", "missing state or code parameter")
		return
	}

	if err := h.googleUseCase.HandleCallback(c.Request.Context(), state, code); err != nil {
		h.redirectToFrontend(c, "", err.Error())
		return
	}

	h.redirectToFrontend(c, "success", "")
}

func (h *GoogleHandler) redirectToFrontend(c *gin.Context, status string, errMsg string) {
	redirectURL := fmt.Sprintf("%s/google/callback", h.frontendURL)
	if status != "" {
		redirectURL += "?status=" + url.QueryEscape(status)
	} else if errMsg != "" {
		redirectURL += "?error=" + url.QueryEscape(errMsg)
	}
	c.Redirect(http.StatusTemporaryRedirect, redirectURL)
}

// ListAccounts godoc

func (h *GoogleHandler) ListAccounts(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	connections, err := h.googleUseCase.ListAccounts(userID)
	if err != nil {
		http2.InternalError(c, err.Error())
		return
	}

	accounts := make([]GoogleAccountResponse, 0, len(connections))
	for _, conn := range connections {
		accounts = append(accounts, toGoogleAccountResponse(conn))
	}

	http2.OK(c, accounts)
}

// DeleteAccount godoc

func (h *GoogleHandler) DeleteAccount(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		http2.BadRequest(c, "invalid connection id")
		return
	}

	if err := h.googleUseCase.DeleteAccount(userID, uint(id)); err != nil {
		http2.BadRequest(c, err.Error())
		return
	}

	http2.OK(c, gin.H{"message": "Google account disconnected"})
}

func toGoogleAccountResponse(conn *entity.GoogleConnection) GoogleAccountResponse {
	return GoogleAccountResponse{
		ID:              conn.ID,
		GoogleEmail:     conn.GoogleEmail,
		GoogleAccountID: conn.GoogleAccountID,
		ConnectedAt:     conn.ConnectedAt.Format(time.RFC3339),
	}
}
