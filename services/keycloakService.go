package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"templates/models"

	"github.com/coreos/go-oidc"
	"github.com/dgrijalva/jwt-go"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

type KeycloakServiceInterface interface {
	InitOAuth() error
	GetAuthURL(state string) (string, error)
	GetLogoutURL(idToken string) (string, error)
	ExchangeCodeForToken(code string) (*TokenData, error)
	VerifyAndParseToken(rawIDToken string) (jwt.MapClaims, error)
	CreateUser(input models.CreateUserInput) error
	GetAdminToken() (string, error)
	GetOAuthConfig() *oauth2.Config
	GetVerifier() *oidc.IDTokenVerifier
}

type KeycloakService struct {
	provider    *oidc.Provider
	verifier    *oidc.IDTokenVerifier
	oauthConfig *oauth2.Config
}

type TokenData struct {
	AccessToken string
	IDToken     string
}

var globalKeycloakService *KeycloakService

func NewKeycloakService() *KeycloakService {
	return &KeycloakService{}
}

func GetKeycloakService() *KeycloakService {
	if globalKeycloakService == nil {
		globalKeycloakService = NewKeycloakService()
		err := globalKeycloakService.InitOAuth()
		if err != nil {
			log.Printf("Warning: Failed to initialize Keycloak service: %v", err)
		}
	}
	return globalKeycloakService
}

func (ks *KeycloakService) InitOAuth() error {
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = ""
	}
	var err error
	err = godotenv.Load("./" + env + ".env")
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	keycloakURL := os.Getenv("KEYCLOAK_URL")
	realm := os.Getenv("KEYCLOAK_REALM")
	clientID := os.Getenv("KEYCLOAK_CLIENT_ID")

	if keycloakURL == "" || realm == "" || clientID == "" {
		return fmt.Errorf("faltan variables KEYCLOAK_URL, KEYCLOAK_REALM o KEYCLOAK_CLIENT_ID")
	}

	ctx := context.Background()
	discoveryURL := fmt.Sprintf("%srealms/%s", keycloakURL, realm)

	ks.provider, err = oidc.NewProvider(ctx, discoveryURL)
	if err != nil {
		return fmt.Errorf("failed to create provider: %v", err)
	}

	ks.verifier = ks.provider.Verifier(&oidc.Config{ClientID: clientID})

	ks.oauthConfig = &oauth2.Config{
		ClientID:     os.Getenv("KEYCLOAK_CLIENT_ID"),
		ClientSecret: os.Getenv("KEYCLOAK_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("URL_HOST_BACKEND"),
		Endpoint:     ks.provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}

	log.Println("Keycloak service initialized successfully")
	return nil
}

func (ks *KeycloakService) GetOAuthConfig() *oauth2.Config {
	return ks.oauthConfig
}

func (ks *KeycloakService) GetVerifier() *oidc.IDTokenVerifier {
	return ks.verifier
}

func (ks *KeycloakService) GetAuthURL(state string) (string, error) {
	if ks.oauthConfig == nil {
		return "", fmt.Errorf("oauth config not initialized")
	}

	authURL := ks.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	return authURL, nil
}

func (ks *KeycloakService) GetLogoutURL(idToken string) (string, error) {
	keycloakURL := os.Getenv("KEYCLOAK_URL")
	realm := os.Getenv("KEYCLOAK_REALM")
	hostBack := os.Getenv("HOST_BACKEND")

	if keycloakURL == "" || realm == "" {
		return "", fmt.Errorf("faltan variables de entorno para logout")
	}

	postLogoutRedirectURI := hostBack + ""

	logoutURL := fmt.Sprintf(
		"%srealms/%s/protocol/openid-connect/logout?id_token_hint=%s&post_logout_redirect_uri=%s",
		keycloakURL,
		realm,
		idToken,
		url.QueryEscape(postLogoutRedirectURI),
	)

	return logoutURL, nil
}

func (ks *KeycloakService) ExchangeCodeForToken(code string) (*TokenData, error) {
	if ks.oauthConfig == nil {
		return nil, fmt.Errorf("oauth config not initialized")
	}

	ctx := context.Background()
	token, err := ks.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange token: %v", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("no id_token field in token")
	}

	return &TokenData{
		AccessToken: token.AccessToken,
		IDToken:     rawIDToken,
	}, nil
}

func (ks *KeycloakService) VerifyAndParseToken(rawIDToken string) (jwt.MapClaims, error) {
	if ks.verifier == nil {
		return nil, fmt.Errorf("verifier not initialized")
	}

	ctx := context.Background()
	_, err := ks.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify ID Token: %v", err)
	}

	parsedToken, _, err := new(jwt.Parser).ParseUnverified(rawIDToken, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse JWT: %v", err)
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid JWT claims")
	}

	return claims, nil
}

func (ks *KeycloakService) CreateUser(input models.CreateUserInput) error {
	token, err := ks.GetAdminToken()
	if err != nil {
		return fmt.Errorf("failed to get admin token: %v", err)
	}

	return ks.createUserInKeycloak(token, input)
}

func (ks *KeycloakService) GetAdminToken() (string, error) {
	keycloakURL := os.Getenv("KEYCLOAK_URL")
	realm := os.Getenv("KEYCLOAK_REALM")
	clientID := os.Getenv("KEYCLOAK_CLIENT_ID")
	clientSecret := os.Getenv("KEYCLOAK_CLIENT_SECRET")

	if keycloakURL == "" || realm == "" || clientID == "" || clientSecret == "" {
		return "", fmt.Errorf("faltan variables de entorno para admin token")
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)

	tokenURL := keycloakURL + "realms/" + realm + "/protocol/openid-connect/token"
	req, err := http.NewRequest("POST", tokenURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("non-200 response from Keycloak: %s", body)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("error parsing token response: %w", err)
	}

	token, ok := result["access_token"].(string)
	if !ok {
		return "", fmt.Errorf("access_token not found in response")
	}

	return token, nil
}

func (ks *KeycloakService) createUserInKeycloak(token string, input models.CreateUserInput) error {
	keycloakURL := os.Getenv("KEYCLOAK_URL")
	realm := os.Getenv("KEYCLOAK_REALM")

	if keycloakURL == "" || realm == "" {
		return fmt.Errorf("faltan variables de entorno para crear usuario")
	}

	userData := map[string]interface{}{
		"username":  input.Username,
		"email":     input.Email,
		"firstName": input.FirstName,
		"lastName":  input.LastName,
		"enabled":   true,
		"credentials": []map[string]interface{}{
			{
				"type":      "password",
				"value":     input.Password,
				"temporary": true,
			},
		},
	}

	payload, err := json.Marshal(userData)
	if err != nil {
		return fmt.Errorf("error marshaling user data: %v", err)
	}

	createUserURL := fmt.Sprintf("%sadmin/realms/%s/users", keycloakURL, realm)
	req, err := http.NewRequest("POST", createUserURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Add("Authorization", "Bearer "+token)
	req.Header.Add("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error al crear usuario en Keycloak (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
