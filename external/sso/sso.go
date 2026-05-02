// external/sso/sso.go
package sso

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Client is an OIDC/OAuth2 client for WSO2 (PKCE, public client — no client secret required).
// Mirrors the Node.js sso-config.js implementation exactly:
//   - PKCE (S256) — proof of identity, no client secret
//   - State stored externally (in Redis by the auth controller)
//   - UserInfo fetched via access token
//   - No auto-creation of users — they must already exist in the DB
type Client struct {
	config     *Config
	logger     *zap.Logger
	httpClient *http.Client
}

type Config struct {
	IssuerURL    string
	AuthURL      string
	TokenURL     string
	UserInfoURL  string
	LogoutURL    string
	ClientID     string
	ClientSecret string // optional — leave empty for public client
	CallbackURL  string
	Scopes       []string
}

// TokenResponse is the WSO2 token endpoint response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	IDToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// UserInfo is the WSO2 userinfo endpoint response.
// Field names cover the common WSO2 claim variations.
type UserInfo struct {
	Sub               string   `json:"sub"`
	Email             string   `json:"email"`
	Name              string   `json:"name"`
	GivenName         string   `json:"given_name"`
	FamilyName        string   `json:"family_name"`
	PreferredUsername string   `json:"preferred_username"`
	Roles             []string `json:"roles"`
	Groups            []string `json:"groups"`
	EmployeeID        string   `json:"EmployeeID"`         // WSO2 claim
	EmployeeIDLower   string   `json:"employeeID"`         // alternative casing
	EmployeeNumber    string   `json:"http://wso2.org/claims/employeenumber"`
}

// PKCEPair holds the verifier and challenge for a single auth flow.
type PKCEPair struct {
	CodeVerifier  string
	CodeChallenge string
}

func NewClient(cfg *Config, logger *zap.Logger) (*Client, error) {
	return &Client{
		config:     cfg,
		logger:     logger,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// GeneratePKCE generates a code_verifier and its S256 code_challenge.
func (c *Client) GeneratePKCE() (*PKCEPair, error) {
	b := make([]byte, 64)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("pkce rand: %w", err)
	}
	verifier := base64.RawURLEncoding.EncodeToString(b)[:64]
	h := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(h[:])
	return &PKCEPair{CodeVerifier: verifier, CodeChallenge: challenge}, nil
}

// GenerateState produces a random, URL-safe state string.
func (c *Client) GenerateState() string {
	b := make([]byte, 32)
	rand.Read(b) //nolint:errcheck
	return base64.RawURLEncoding.EncodeToString(b)[:32]
}

// BuildAuthURL constructs the WSO2 authorisation URL with PKCE parameters.
func (c *Client) BuildAuthURL(state, codeChallenge string) string {
	p := url.Values{}
	p.Set("response_type", "code")
	p.Set("client_id", c.config.ClientID)
	p.Set("redirect_uri", c.config.CallbackURL)
	p.Set("scope", strings.Join(c.config.Scopes, " "))
	p.Set("state", state)
	p.Set("code_challenge", codeChallenge)
	p.Set("code_challenge_method", "S256")
	return c.config.AuthURL + "?" + p.Encode()
}

// ExchangeCode exchanges an auth code for WSO2 tokens.
func (c *Client) ExchangeCode(ctx context.Context, code, verifier string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", c.config.CallbackURL)
	data.Set("client_id", c.config.ClientID)
	data.Set("code_verifier", verifier)
	if c.config.ClientSecret != "" {
		data.Set("client_secret", c.config.ClientSecret)
	}
	return c.postToken(ctx, data)
}

// GetUserInfo calls the WSO2 userinfo endpoint and normalises the response.
func (c *Client) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.config.UserInfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo %d: %s", resp.StatusCode, body)
	}
	var info UserInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, err
	}
	// Normalise EmployeeID across claim variations
	if info.EmployeeID == "" && info.EmployeeIDLower != "" {
		info.EmployeeID = info.EmployeeIDLower
	}
	if info.EmployeeID == "" && info.EmployeeNumber != "" {
		info.EmployeeID = info.EmployeeNumber
	}
	c.logger.Debug("userinfo fetched",
		zap.String("email", info.Email),
		zap.String("name", info.Name),
		zap.String("employee_id", info.EmployeeID),
	)
	return &info, nil
}

// BuildLogoutURL constructs the WSO2 logout URL with an optional id_token_hint.
func (c *Client) BuildLogoutURL(idToken, postLogoutRedirect string) string {
	if c.config.LogoutURL == "" {
		return postLogoutRedirect
	}
	p := url.Values{}
	if idToken != "" {
		p.Set("id_token_hint", idToken)
	}
	if postLogoutRedirect != "" {
		p.Set("post_logout_redirect_uri", postLogoutRedirect)
	}
	if len(p) > 0 {
		return c.config.LogoutURL + "?" + p.Encode()
	}
	return c.config.LogoutURL
}

// postToken is the shared helper for token endpoint calls.
func (c *Client) postToken(ctx context.Context, data url.Values) (*TokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint %d: %s", resp.StatusCode, body)
	}
	var tr TokenResponse
	return &tr, json.Unmarshal(body, &tr)
}
