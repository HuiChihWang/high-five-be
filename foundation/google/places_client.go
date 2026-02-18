package google

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
)

type PlacesClient struct{}

type PlaceInfo struct {
	PlaceID string `json:"place_id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

func NewPlacesClient() *PlacesClient {
	return &PlacesClient{}
}

func (c *PlacesClient) ListAccounts(ctx context.Context, tokenSource oauth2.TokenSource) ([]PlaceInfo, error) {
	client := oauth2.NewClient(ctx, tokenSource)

	resp, err := client.Get("https://mybusinessbusinessinformation.googleapis.com/v1/accounts")
	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google API error (status %d): %s", resp.StatusCode, string(body))
	}

	var accountsResp struct {
		Accounts []struct {
			Name string `json:"name"`
		} `json:"accounts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&accountsResp); err != nil {
		return nil, fmt.Errorf("failed to decode accounts: %w", err)
	}

	var places []PlaceInfo
	for _, account := range accountsResp.Accounts {
		locations, err := c.listLocations(ctx, client, account.Name)
		if err != nil {
			continue
		}
		places = append(places, locations...)
	}

	return places, nil
}

func (c *PlacesClient) listLocations(ctx context.Context, client *http.Client, accountName string) ([]PlaceInfo, error) {
	url := fmt.Sprintf("https://mybusinessbusinessinformation.googleapis.com/v1/%s/locations?readMask=name,title,storefrontAddress", accountName)

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to list locations: status %d", resp.StatusCode)
	}

	var locationsResp struct {
		Locations []struct {
			Name    string `json:"name"`
			Title   string `json:"title"`
			Address struct {
				Lines    []string `json:"addressLines"`
				Locality string   `json:"locality"`
				Region   string   `json:"administrativeArea"`
			} `json:"storefrontAddress"`
		} `json:"locations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&locationsResp); err != nil {
		return nil, err
	}

	places := make([]PlaceInfo, 0, len(locationsResp.Locations))
	for _, loc := range locationsResp.Locations {
		address := ""
		if len(loc.Address.Lines) > 0 {
			address = loc.Address.Lines[0]
		}
		if loc.Address.Locality != "" {
			address += ", " + loc.Address.Locality
		}
		if loc.Address.Region != "" {
			address += ", " + loc.Address.Region
		}

		places = append(places, PlaceInfo{
			PlaceID: loc.Name,
			Name:    loc.Title,
			Address: address,
		})
	}

	return places, nil
}
