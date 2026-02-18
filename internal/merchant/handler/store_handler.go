package handler

import (
	http2 "high-five-be/foundation/http"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/usecase"

	"strconv"

	"github.com/gin-gonic/gin"
)

type StoreHandler struct {
	storeUseCase *usecase.StoreUseCase
}

func NewStoreHandler(storeUseCase *usecase.StoreUseCase) *StoreHandler {
	return &StoreHandler{storeUseCase: storeUseCase}
}

// ListStores godoc

func (h *StoreHandler) ListStores(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	stores, err := h.storeUseCase.ListStores(userID)
	if err != nil {
		http2.InternalError(c, err.Error())
		return
	}

	result := make([]StoreResponse, 0, len(stores))
	for _, store := range stores {
		result = append(result, toStoreResponse(store))
	}

	http2.OK(c, result)
}

// AddStore godoc

func (h *StoreHandler) AddStore(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	var req AddStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		http2.BadRequest(c, err.Error())
		return
	}

	store, err := h.storeUseCase.AddStore(userID, usecase.AddStoreParams{
		GoogleConnectionID: req.GoogleConnectionID,
		GooglePlaceID:      req.GooglePlaceID,
		StoreName:          req.StoreName,
		Address:            req.Address,
	})
	if err != nil {
		if err.Error() == "store limit reached: maximum 10 stores per merchant" {
			http2.Forbidden(c, err.Error())
			return
		}
		http2.BadRequest(c, err.Error())
		return
	}

	http2.Created(c, toStoreResponse(store))
}

// DeleteStore godoc

func (h *StoreHandler) DeleteStore(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		http2.BadRequest(c, "invalid store id")
		return
	}

	if err := h.storeUseCase.DeleteStore(userID, uint(id)); err != nil {
		http2.BadRequest(c, err.Error())
		return
	}

	http2.OK(c, gin.H{"message": "store deleted"})
}

// DiscoverStores godoc

func (h *StoreHandler) DiscoverStores(c *gin.Context) {
	userID := c.GetUint(http2.UserIDKey)

	var req DiscoverStoresRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		http2.BadRequest(c, err.Error())
		return
	}

	stores, err := h.storeUseCase.DiscoverStores(c.Request.Context(), userID, req.GoogleConnectionID)
	if err != nil {
		http2.InternalError(c, err.Error())
		return
	}

	result := make([]DiscoveredStore, 0, len(stores))
	for _, s := range stores {
		result = append(result, DiscoveredStore{
			PlaceID: s.PlaceID,
			Name:    s.Name,
			Address: s.Address,
		})
	}

	http2.OK(c, result)
}

func toStoreResponse(s *entity.Store) StoreResponse {
	return StoreResponse{
		ID:                 s.ID,
		GoogleConnectionID: s.GoogleConnectionID,
		GooglePlaceID:      s.GooglePlaceID,
		StoreName:          s.StoreName,
		Address:            s.Address,
	}
}
