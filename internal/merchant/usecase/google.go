package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	infraGoogle "high-five-be/foundation/google"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/repository"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

type GoogleUseCase struct {
	googleConnRepo repository.GoogleConnectionRepository
	oauthClient    *infraGoogle.OAuthClient
}

func NewGoogleUseCase(
	googleConnRepo repository.GoogleConnectionRepository,
	oauthClient *infraGoogle.OAuthClient,
) *GoogleUseCase {
	return &GoogleUseCase{
		googleConnRepo: googleConnRepo,
		oauthClient:    oauthClient,
	}
}

func (u *GoogleUseCase) GetAuthURL(merchantID uint) (string, error) {
	return u.oauthClient.GetAuthURL(merchantID)
}

func (u *GoogleUseCase) HandleCallback(ctx context.Context, state, code string) error {
	merchantID, err := u.oauthClient.ValidateState(state)
	if err != nil {
		return fmt.Errorf("invalid state: %w", err)
	}

	token, err := u.oauthClient.ExchangeCode(ctx, code)
	if err != nil {
		return fmt.Errorf("failed to exchange code: %w", err)
	}

	userInfo, err := u.fetchGoogleUserInfo(ctx, token)
	if err != nil {
		return fmt.Errorf("failed to fetch user info: %w", err)
	}

	conn := &entity.GoogleConnection{
		MerchantID:      merchantID,
		GoogleEmail:     userInfo.Email,
		GoogleAccountID: userInfo.ID,
		RefreshToken:    token.RefreshToken,
		ConnectedAt:     time.Now(),
	}

	return u.googleConnRepo.Create(conn)
}

func (u *GoogleUseCase) ListAccounts(merchantID uint) ([]*entity.GoogleConnection, error) {
	return u.googleConnRepo.FindByMerchantID(merchantID)
}

func (u *GoogleUseCase) DeleteAccount(merchantID, connectionID uint) error {
	conn, err := u.googleConnRepo.FindByID(connectionID)
	if err != nil {
		return err
	}
	if conn == nil {
		return errors.New("google connection not found")
	}
	if conn.MerchantID != merchantID {
		return errors.New("unauthorized")
	}
	return u.googleConnRepo.Delete(connectionID)
}

type googleUserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func (u *GoogleUseCase) fetchGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*googleUserInfo, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google userinfo error (status %d): %s", resp.StatusCode, string(body))
	}

	var info googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}
