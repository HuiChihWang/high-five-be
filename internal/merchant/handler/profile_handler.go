package handler

import (
	http2 "high-five-be/foundation/http"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/usecase"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	profileUseCase *usecase.ProfileUseCase
}

func NewProfileHandler(profileUseCase *usecase.ProfileUseCase) *ProfileHandler {
	return &ProfileHandler{profileUseCase: profileUseCase}
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	merchant, err := h.profileUseCase.GetProfile(userID)
	if err != nil {
		http2.InternalError(c, err.Error())
		return
	}

	http2.OK(c, toProfileResponse(merchant))
}

func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		http2.BadRequest(c, err.Error())
		return
	}

	merchant, err := h.profileUseCase.UpdateProfile(userID, usecase.UpdateProfileParams{
		Name:            req.Name,
		ProfileImageURL: req.ProfileImageURL,
		ContactPhone:    req.ContactPhone,
	})
	if err != nil {
		http2.InternalError(c, err.Error())
		return
	}

	http2.OK(c, toProfileResponse(merchant))
}

func toProfileResponse(m *entity.Merchant) ProfileResponse {
	return ProfileResponse{
		ID:              m.ID,
		UserID:          m.ID,
		Name:            m.Name,
		ProfileImageURL: m.ProfileImageURL,
		ContactPhone:    m.ContactPhone,
		Email:           m.Email,
	}
}
