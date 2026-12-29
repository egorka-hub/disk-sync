package ydisk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/oauth2"
)

const diskInfoURL = "https://cloud-api.yandex.net/v1/disk/"

type Client struct {
	httpClient *http.Client
}

func New(ctx context.Context, clientID, clientSecret, tokenPath string) (*Client, error) {
	yandexEndpoint := oauth2.Endpoint{
		AuthURL:  "https://oauth.yandex.ru/authorize",
		TokenURL: "https://oauth.yandex.ru/token",
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     yandexEndpoint,
		RedirectURL:  "https://oauth.yandex.ru/verification_code",
	}

	token, err := loadToken(tokenPath)
	if errors.Is(err, os.ErrNotExist) {
		token, err = requestToken(ctx, config)
		if err != nil {
			return nil, fmt.Errorf("request token: %w", err)
		}

		err = saveToken(tokenPath, token)
		if err != nil {
			return nil, fmt.Errorf("save token: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("load token: %w", err)
	}

	client := &Client{httpClient: config.Client(ctx, token)}

	err = client.checkAuth(ctx)
	if err != nil {
		return nil, fmt.Errorf("check token: %w", err)
	}

	return client, nil
}

func (c *Client) checkAuth(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, diskInfoURL, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return errors.New("token is invalid or revoked, delete the token file and authorize again")
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected response status: %s", resp.Status)
	}

	return nil
}

func loadToken(tokenPath string) (*oauth2.Token, error) {
	data, err := os.ReadFile(tokenPath)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token

	err = json.Unmarshal(data, &token)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", tokenPath, err)
	}

	return &token, nil
}

func requestToken(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	authURL := config.AuthCodeURL("state", oauth2.SetAuthURLParam("force_confirm", "yes"))

	fmt.Println("Go to the following link in your browser then type the authorization code:")
	fmt.Println(authURL)
	fmt.Print(" Authorization code: ")

	var code string

	_, err := fmt.Scan(&code)
	if err != nil {
		return nil, err
	}

	token, err := config.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func saveToken(tokenPath string, token *oauth2.Token) error {
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	err = os.WriteFile(tokenPath, data, 0600)
	if err != nil {
		return err
	}

	return nil
}
