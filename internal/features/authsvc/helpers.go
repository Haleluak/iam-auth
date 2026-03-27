package authsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"iam-auth/internal/core/authflow"
	"iam-auth/internal/errors"
)

// callTokenEndpoint POSTs form params to a Keycloak OIDC token endpoint.
// Shared by all token-based strategies (password, oauth).
func callTokenEndpoint(ctx context.Context, client *http.Client, tokenURL string, params url.Values) (*authflow.AuthToken, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, errors.NewInternal("failed to build token request", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.NewUpstreamFailure("KEYCLOAK", "token endpoint unreachable", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		var kcErr struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &kcErr)
		msg := kcErr.Description
		if msg == "" {
			msg = kcErr.Error
		}
		if msg == "" {
			msg = fmt.Sprintf("token endpoint returned HTTP %d", resp.StatusCode)
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusBadRequest {
			return nil, errors.NewBadRequest(msg)
		}
		return nil, errors.NewUpstreamFailure("KEYCLOAK", msg, nil)
	}

	var token authflow.AuthToken
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, errors.NewInternal("failed to parse Keycloak token response", err)
	}
	return &token, nil
}

// buildTokenURL constructs the Keycloak OIDC token endpoint URL.
func buildTokenURL(baseURL, realm string) string {
	return fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", strings.TrimRight(baseURL, "/"), realm)
}
