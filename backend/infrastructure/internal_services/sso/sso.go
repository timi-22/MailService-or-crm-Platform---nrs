// Package sso is the WSO2/OIDC adapter for the identity feature's SSO port
// (business/identity/_shared/contracts.SSO). It is an "internal service": it
// wraps the WSO2 authorize/token/userinfo HTTP calls and PKCE generation behind
// the domain port, returning normalised domain values so the SSO use-cases never
// touch HTTP, OAuth, or claim-variation details.
//
// Public client (PKCE S256, no client secret required), mirroring the original
// external/sso implementation and the Node.js sso-config.js: state is stored
// externally (in Redis, via the Sessions port), userinfo is fetched with the
// access token, and users are never auto-created — they must already exist.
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

	"email-service-app/business/identity/_shared/contracts"

	"go.uber.org/zap"
)

// Config carries the WSO2 endpoints and client identity. The composition root
// populates it from cfg.SSO so this adapter never reads the environment.
type Config struct {
	IssuerURL    string
	AuthURL      string
	TokenURL     string
	UserInfoURL  string
	LogoutURL    string
	ClientID     string
	ClientSecret string // optional — leave empty for a public client
	CallbackURL  string
	Scopes       []string
}

// Adapter satisfies contracts.SSO over the WSO2 HTTP endpoints.
type Adapter struct {
	cfg        Config
	logger     *zap.Logger
	httpClient *http.Client
}

// Compile-time proof the adapter satisfies the business-owned port.
var _ contracts.SSO = (*Adapter)(nil)

// New builds the adapter. A nil logger is tolerated (swapped for a no-op).
func New(cfg Config, logger *zap.Logger) *Adapter {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Adapter{
		cfg:        cfg,
		logger:     logger,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GeneratePKCE generates a code_verifier and its S256 code_challenge.
func (a *Adapter) GeneratePKCE() (verifier, challenge string, err error) {
	b := make([]byte, 64)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("pkce rand: %w", err)
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)[:64]
	h := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h[:])
	return verifier, challenge, nil
}

// GenerateState produces a random, URL-safe state string.
func (a *Adapter) GenerateState() string {
	b := make([]byte, 32)
	rand.Read(b) //nolint:errcheck
	return base64.RawURLEncoding.EncodeToString(b)[:32]
}

// BuildAuthURL constructs the WSO2 authorisation URL with PKCE parameters.
func (a *Adapter) BuildAuthURL(state, challenge string) string {
	p := url.Values{}
	p.Set("response_type", "code")
	p.Set("client_id", a.cfg.ClientID)
	p.Set("redirect_uri", a.cfg.CallbackURL)
	p.Set("scope", strings.Join(a.cfg.Scopes, " "))
	p.Set("state", state)
	p.Set("code_challenge", challenge)
	p.Set("code_challenge_method", "S256")
	return a.cfg.AuthURL + "?" + p.Encode()
}

// ExchangeCode exchanges an auth code (+ PKCE verifier) for the WSO2 access token.
func (a *Adapter) ExchangeCode(ctx context.Context, code, verifier string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", a.cfg.CallbackURL)
	data.Set("client_id", a.cfg.ClientID)
	data.Set("code_verifier", verifier)
	if a.cfg.ClientSecret != "" {
		data.Set("client_secret", a.cfg.ClientSecret)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", a.cfg.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token endpoint %d: %s", resp.StatusCode, body)
	}
	var tr struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", err
	}
	return tr.AccessToken, nil
}

// GetUserInfo calls the WSO2 userinfo endpoint and returns the normalised identity.
func (a *Adapter) GetUserInfo(ctx context.Context, accessToken string) (contracts.SSOIdentity, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", a.cfg.UserInfoURL, nil)
	if err != nil {
		return contracts.SSOIdentity{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return contracts.SSOIdentity{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return contracts.SSOIdentity{}, fmt.Errorf("userinfo %d: %s", resp.StatusCode, body)
	}

	// Field names cover the common WSO2 claim variations.
	var info struct {
		Email           string `json:"email"`
		Name            string `json:"name"`
		EmployeeID      string `json:"EmployeeID"`
		EmployeeIDLower string `json:"employeeID"`
		EmployeeNumber  string `json:"http://wso2.org/claims/employeenumber"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return contracts.SSOIdentity{}, err
	}

	// Normalise EmployeeID across claim variations.
	employeeID := info.EmployeeID
	if employeeID == "" {
		employeeID = info.EmployeeIDLower
	}
	if employeeID == "" {
		employeeID = info.EmployeeNumber
	}

	a.logger.Debug("userinfo fetched",
		zap.String("email", info.Email),
		zap.String("name", info.Name),
		zap.String("employee_id", employeeID),
	)
	return contracts.SSOIdentity{Email: info.Email, Name: info.Name, EmployeeID: employeeID}, nil
}
