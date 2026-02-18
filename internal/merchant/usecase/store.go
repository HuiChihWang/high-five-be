package usecase

import (
	"context"
	"errors"
	google2 "high-five-be/foundation/google"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/repository"
)

const maxStoresPerMerchant = 10

type StoreUseCase struct {
	storeRepo      repository.StoreRepository
	googleConnRepo repository.GoogleConnectionRepository
	oauthClient    *google2.OAuthClient
	placesClient   *google2.PlacesClient
}

func NewStoreUseCase(
	storeRepo repository.StoreRepository,
	googleConnRepo repository.GoogleConnectionRepository,
	oauthClient *google2.OAuthClient,
	placesClient *google2.PlacesClient,
) *StoreUseCase {
	return &StoreUseCase{
		storeRepo:      storeRepo,
		googleConnRepo: googleConnRepo,
		oauthClient:    oauthClient,
		placesClient:   placesClient,
	}
}

func (u *StoreUseCase) ListStores(merchantID uint) ([]*entity.Store, error) {
	return u.storeRepo.FindByMerchantID(merchantID)
}

type AddStoreParams struct {
	GoogleConnectionID uint
	GooglePlaceID      string
	StoreName          string
	Address            string
}

func (u *StoreUseCase) AddStore(merchantID uint, params AddStoreParams) (*entity.Store, error) {
	count, err := u.storeRepo.CountByMerchantID(merchantID)
	if err != nil {
		return nil, err
	}
	if count >= maxStoresPerMerchant {
		return nil, errors.New("store limit reached: maximum 10 stores per merchant")
	}

	conn, err := u.googleConnRepo.FindByID(params.GoogleConnectionID)
	if err != nil {
		return nil, err
	}
	if conn == nil || conn.MerchantID != merchantID {
		return nil, errors.New("invalid google connection")
	}

	store := &entity.Store{
		MerchantID:         merchantID,
		GoogleConnectionID: params.GoogleConnectionID,
		GooglePlaceID:      params.GooglePlaceID,
		StoreName:          params.StoreName,
		Address:            params.Address,
	}

	if err := u.storeRepo.Create(store); err != nil {
		return nil, err
	}

	return store, nil
}

func (u *StoreUseCase) DeleteStore(merchantID, storeID uint) error {
	store, err := u.storeRepo.FindByID(storeID)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("store not found")
	}
	if store.MerchantID != merchantID {
		return errors.New("unauthorized")
	}
	return u.storeRepo.Delete(storeID)
}

type DiscoveredStore struct {
	PlaceID string
	Name    string
	Address string
}

func (u *StoreUseCase) DiscoverStores(ctx context.Context, merchantID, googleConnectionID uint) ([]DiscoveredStore, error) {
	conn, err := u.googleConnRepo.FindByID(googleConnectionID)
	if err != nil {
		return nil, err
	}
	if conn == nil || conn.MerchantID != merchantID {
		return nil, errors.New("invalid google connection")
	}

	tokenSource := u.oauthClient.TokenSource(ctx, conn.RefreshToken)
	places, err := u.placesClient.ListAccounts(ctx, tokenSource)
	if err != nil {
		return nil, err
	}

	result := make([]DiscoveredStore, 0, len(places))
	for _, p := range places {
		result = append(result, DiscoveredStore{
			PlaceID: p.PlaceID,
			Name:    p.Name,
			Address: p.Address,
		})
	}
	return result, nil
}
