package google

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"golang.org/x/oauth2"
	googleOAuth "golang.org/x/oauth2/google"
)

type OAuthClient struct {
	config   *oauth2.Config
	stateKey string
}

type StatePayload struct {
	MerchantID uint `json:"merchant_id"`
}

func NewOAuthClient(clientID, clientSecret, redirectURL, stateKey string) *OAuthClient {
	return &OAuthClient{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes: []string{
				"https://www.googleapis.com/auth/business.manage",
				"https://www.googleapis.com/auth/userinfo.email",
			},
			Endpoint: googleOAuth.Endpoint,
		},
		stateKey: stateKey,
	}
}

func (c *OAuthClient) GetAuthURL(merchantID uint) (string, error) {
	state, err := c.signState(merchantID)
	if err != nil {
		return "", err
	}
	return c.config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce), nil
}

func (c *OAuthClient) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	return c.config.Exchange(ctx, code)
}

func (c *OAuthClient) ValidateState(state string) (uint, error) {
	return c.verifyState(state)
}

func (c *OAuthClient) TokenSource(ctx context.Context, refreshToken string) oauth2.TokenSource {
	token := &oauth2.Token{RefreshToken: refreshToken}
	return c.config.TokenSource(ctx, token)
}

func (c *OAuthClient) signState(merchantID uint) (string, error) {
	payload := StatePayload{MerchantID: merchantID}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	mac := hmac.New(sha256.New, []byte(c.stateKey))
	mac.Write(data)
	sig := mac.Sum(nil)

	combined := append(data, sig...)
	return base64.URLEncoding.EncodeToString(combined), nil
}

func (c *OAuthClient) verifyState(state string) (uint, error) {
	combined, err := base64.URLEncoding.DecodeString(state)
	if err != nil {
		return 0, fmt.Errorf("invalid state encoding: %w", err)
	}

	if len(combined) < sha256.Size {
		return 0, fmt.Errorf("invalid state: too short")
	}

	data := combined[:len(combined)-sha256.Size]
	sig := combined[len(combined)-sha256.Size:]

	mac := hmac.New(sha256.New, []byte(c.stateKey))
	mac.Write(data)
	expectedSig := mac.Sum(nil)

	if !hmac.Equal(sig, expectedSig) {
		return 0, fmt.Errorf("invalid state signature")
	}

	var payload StatePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return 0, fmt.Errorf("invalid state payload: %w", err)
	}

	return payload.MerchantID, nil
}
