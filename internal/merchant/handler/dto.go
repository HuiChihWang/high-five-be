package handler

type UpdateProfileRequest struct {
	Name            string `json:"name"`
	ProfileImageURL string `json:"profile_image_url"`
	ContactPhone    string `json:"contact_phone"`
}

type ProfileResponse struct {
	ID              uint   `json:"id"`
	UserID          uint   `json:"user_id"`
	Email           string `json:"email"`
	Name            string `json:"name"`
	ProfileImageURL string `json:"profile_image_url,omitempty"`
	ContactPhone    string `json:"contact_phone,omitempty"`
}

type ConnectResponse struct {
	AuthURL string `json:"auth_url"`
}

type GoogleAccountResponse struct {
	ID              uint   `json:"id"`
	GoogleEmail     string `json:"google_email"`
	GoogleAccountID string `json:"google_account_id"`
	ConnectedAt     string `json:"connected_at"`
}

type AddStoreRequest struct {
	GoogleConnectionID uint   `json:"google_connection_id" binding:"required"`
	GooglePlaceID      string `json:"google_place_id" binding:"required"`
	StoreName          string `json:"store_name" binding:"required"`
	Address            string `json:"address"`
}

type StoreResponse struct {
	ID                 uint   `json:"id"`
	GoogleConnectionID uint   `json:"google_connection_id"`
	GooglePlaceID      string `json:"google_place_id"`
	StoreName          string `json:"store_name"`
	Address            string `json:"address"`
}

type DiscoverStoresRequest struct {
	GoogleConnectionID uint `form:"google_connection_id" binding:"required"`
}

type DiscoveredStore struct {
	PlaceID string `json:"place_id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}
