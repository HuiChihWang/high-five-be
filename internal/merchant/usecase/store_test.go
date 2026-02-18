package usecase

import (
	"fmt"
	"high-five-be/internal/merchant/domain/entity"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockStoreRepo struct {
	stores map[uint]*entity.Store
	nextID uint
}

func newMockStoreRepo() *mockStoreRepo {
	return &mockStoreRepo{
		stores: make(map[uint]*entity.Store),
		nextID: 1,
	}
}

func (r *mockStoreRepo) Create(store *entity.Store) error {
	store.ID = r.nextID
	r.nextID++
	r.stores[store.ID] = store
	return nil
}

func (r *mockStoreRepo) FindByID(id uint) (*entity.Store, error) {
	if s, ok := r.stores[id]; ok {
		return s, nil
	}
	return nil, nil
}

func (r *mockStoreRepo) FindByMerchantID(merchantID uint) ([]*entity.Store, error) {
	var result []*entity.Store
	for _, s := range r.stores {
		if s.MerchantID == merchantID {
			result = append(result, s)
		}
	}
	return result, nil
}

func (r *mockStoreRepo) CountByMerchantID(merchantID uint) (int64, error) {
	var count int64
	for _, s := range r.stores {
		if s.MerchantID == merchantID {
			count++
		}
	}
	return count, nil
}

func (r *mockStoreRepo) Delete(id uint) error {
	delete(r.stores, id)
	return nil
}

type mockGoogleConnRepo struct {
	conns  map[uint]*entity.GoogleConnection
	nextID uint
}

func newMockGoogleConnRepo() *mockGoogleConnRepo {
	return &mockGoogleConnRepo{
		conns:  make(map[uint]*entity.GoogleConnection),
		nextID: 1,
	}
}

func (r *mockGoogleConnRepo) Create(conn *entity.GoogleConnection) error {
	conn.ID = r.nextID
	r.nextID++
	r.conns[conn.ID] = conn
	return nil
}

func (r *mockGoogleConnRepo) FindByID(id uint) (*entity.GoogleConnection, error) {
	if c, ok := r.conns[id]; ok {
		return c, nil
	}
	return nil, nil
}

func (r *mockGoogleConnRepo) FindByMerchantID(merchantID uint) ([]*entity.GoogleConnection, error) {
	var result []*entity.GoogleConnection
	for _, c := range r.conns {
		if c.MerchantID == merchantID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (r *mockGoogleConnRepo) Delete(id uint) error {
	delete(r.conns, id)
	return nil
}

func TestStoreUseCase_AddStore_Success(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()

	_ = googleConnRepo.Create(&entity.GoogleConnection{MerchantID: 1})

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	store, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-123",
		StoreName:          "My Store",
		Address:            "123 Main St",
	})
	require.NoError(t, err)
	assert.Equal(t, "My Store", store.StoreName)
	assert.Equal(t, uint(1), store.ID)
}

func TestStoreUseCase_AddStore_LimitReached(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()

	_ = googleConnRepo.Create(&entity.GoogleConnection{MerchantID: 1})

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	for i := 0; i < 10; i++ {
		_, err := uc.AddStore(1, AddStoreParams{
			GoogleConnectionID: 1,
			GooglePlaceID:      fmt.Sprintf("place-%d", i),
			StoreName:          fmt.Sprintf("Store %d", i),
		})
		require.NoError(t, err)
	}

	_, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-10",
		StoreName:          "Store 10",
	})
	assert.Error(t, err)
	assert.Equal(t, "store limit reached: maximum 10 stores per merchant", err.Error())
}

func TestStoreUseCase_AddStore_InvalidConnection(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	_, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 999,
		GooglePlaceID:      "place-123",
		StoreName:          "My Store",
	})
	assert.Error(t, err)
	assert.Equal(t, "invalid google connection", err.Error())
}

func TestStoreUseCase_AddStore_WrongMerchant(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()

	_ = googleConnRepo.Create(&entity.GoogleConnection{MerchantID: 2})

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	_, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-123",
		StoreName:          "My Store",
	})
	assert.Error(t, err)
	assert.Equal(t, "invalid google connection", err.Error())
}

func TestStoreUseCase_DeleteStore_Success(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()
	_ = googleConnRepo.Create(&entity.GoogleConnection{MerchantID: 1})

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	store, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-123",
		StoreName:          "My Store",
	})
	require.NoError(t, err)

	err = uc.DeleteStore(1, store.ID)
	assert.NoError(t, err)
}

func TestStoreUseCase_DeleteStore_WrongMerchant(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()
	_ = googleConnRepo.Create(&entity.GoogleConnection{MerchantID: 1})

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	store, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-123",
		StoreName:          "My Store",
	})
	require.NoError(t, err)

	err = uc.DeleteStore(2, store.ID)
	assert.Error(t, err)
	assert.Equal(t, "unauthorized", err.Error())
}

func TestStoreUseCase_ListStores(t *testing.T) {
	storeRepo := newMockStoreRepo()
	googleConnRepo := newMockGoogleConnRepo()
	_ = googleConnRepo.Create(&entity.GoogleConnection{MerchantID: 1})

	uc := NewStoreUseCase(storeRepo, googleConnRepo, nil, nil)

	_, err := uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-1",
		StoreName:          "Store 1",
	})
	require.NoError(t, err)

	_, err = uc.AddStore(1, AddStoreParams{
		GoogleConnectionID: 1,
		GooglePlaceID:      "place-2",
		StoreName:          "Store 2",
	})
	require.NoError(t, err)

	stores, err := uc.ListStores(1)
	require.NoError(t, err)
	assert.Len(t, stores, 2)
}
