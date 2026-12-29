package gdrive

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type Client struct {
	service *drive.Service
}

func New(ctx context.Context, clientID, clientSecret, tokenPath string) (*Client, error) {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{drive.DriveReadonlyScope},
		RedirectURL:  "http://localhost",
	}

	token, err := loadToken(tokenPath)
	if err != nil {
		token, err = requestToken(ctx, config)
		if err != nil {
			return nil, err
		}

		err = saveToken(tokenPath, token)
		if err != nil {
			return nil, err
		}
	}

	httpClient := config.Client(ctx, token)

	service, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, err
	}

	return &Client{service: service}, nil
}

func (c *Client) ListFiles(ctx context.Context) ([]*drive.File, error) {
	result, err := c.service.Files.List().PageSize(100).Fields("files(id, name, mimeType)").Context(ctx).Do()
	if err != nil {
		return nil, err
	}

	return result.Files, nil
}

func loadToken(tokenPath string) (*oauth2.Token, error) {
	data, err := os.ReadFile(tokenPath)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token

	err = json.Unmarshal(data, &token)
	if err != nil {
		return nil, err
	}

	return &token, nil
}

func requestToken(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	authURL := config.AuthCodeURL("state", oauth2.AccessTypeOffline)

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
