package transport

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/FlashpointProject/flashpoint-submission-system/clients"
	"github.com/FlashpointProject/flashpoint-submission-system/types"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestVerifyCodeExchange(t *testing.T) {
	const redirectURI = "https://directus.flashpointarchive.org/auth/login/fpfss/callback"
	const verifier = "test-verifier"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	hash, err := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	require.NoError(t, err)

	tests := []struct {
		name               string
		issuedTo           string
		authID, authSecret string
		redirectURI        string
		verifier           string
		noStoredSecret     bool
		wantErr            string
	}{
		{name: "valid", issuedTo: "directus", authID: "directus", authSecret: "right", redirectURI: redirectURI, verifier: verifier},
		{name: "no client authentication", issuedTo: "directus", redirectURI: redirectURI, verifier: verifier, wantErr: "not issued"},
		{name: "wrong secret", issuedTo: "directus", authID: "directus", authSecret: "wrong", redirectURI: redirectURI, verifier: verifier, wantErr: "secret"},
		{name: "no secret generated yet", issuedTo: "directus", authID: "directus", authSecret: "right", redirectURI: redirectURI, verifier: verifier, noStoredSecret: true, wantErr: "secret"},
		{name: "code of another app", issuedTo: "flashpoint-community", authID: "directus", authSecret: "right", redirectURI: redirectURI, verifier: verifier, wantErr: "not issued"},
		{name: "code redeemed by another app", issuedTo: "directus", authID: "flashpoint-community", authSecret: "right", redirectURI: redirectURI, verifier: verifier, wantErr: "not issued"},
		{name: "wrong redirect", issuedTo: "directus", authID: "directus", authSecret: "right", redirectURI: redirectURI + "x", verifier: verifier, wantErr: "redirect_uri"},
		{name: "wrong verifier", issuedTo: "directus", authID: "directus", authSecret: "right", redirectURI: redirectURI, verifier: "other", wantErr: "code_verifier"},
		{name: "missing verifier", issuedTo: "directus", authID: "directus", authSecret: "right", redirectURI: redirectURI, wantErr: "code_verifier"},
		{name: "existing apps unchanged", issuedTo: "flashpoint-community"},
		{name: "existing app with unchecked secret unchanged", issuedTo: "planka", authID: "planka", authSecret: "anything"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			form := url.Values{"redirect_uri": {tt.redirectURI}, "code_verifier": {tt.verifier}}
			r := httptest.NewRequest(http.MethodPost, "/auth/token", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tt.authID != "" {
				r.SetBasicAuth(tt.authID, tt.authSecret)
			}
			require.NoError(t, r.ParseForm())
			token := &types.AuthCodeToken{ClientID: tt.issuedTo, RedirectUri: redirectURI, CodeChallenge: challenge}

			err := verifyCodeExchange(r, token, func(string) (string, error) {
				if tt.noStoredSecret {
					return "", nil
				}
				return string(hash), nil
			})

			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

func TestUserInfoKeepsFullDiscordID(t *testing.T) {
	info := userInfoFromPageData(&types.BasePageData{UserID: 689080719460663414, Username: "name", UserRoles: []string{"Curator"}})
	body, err := json.Marshal(info)
	require.NoError(t, err)
	require.JSONEq(t, `{"sub":"689080719460663414","name":"name","picture":"","roles":["Curator"]}`, string(body))

	require.Nil(t, userInfoFromPageData(&types.BasePageData{}), "client applications have no user info")
}

func TestCheckClientAccess(t *testing.T) {
	tests := []struct {
		name     string
		client   string
		scope    string
		roles    []string
		rolesErr error
		wantErr  string
	}{
		{name: "moderator", client: "directus", scope: types.AuthScopeAll, roles: []string{"Curator", "Moderator"}},
		{name: "administrator", client: "directus", scope: types.AuthScopeAll, roles: []string{"Administrator"}},
		{name: "other staff", client: "directus", scope: types.AuthScopeAll, roles: []string{"Curator", "The D"}, wantErr: "roles do not give"},
		{name: "no roles", client: "directus", scope: types.AuthScopeAll, wantErr: "roles do not give"},
		{name: "limited token of a moderator", client: "directus", scope: types.AuthScopeIdentity, roles: []string{"Moderator"}, wantErr: "full FPFSS session"},
		{name: "roles unavailable", client: "directus", scope: types.AuthScopeAll, rolesErr: errors.New("discord down"), wantErr: "discord down"},
		{name: "existing apps unchanged", client: "flashpoint-community", scope: types.AuthScopeIdentity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkClientAccess(clients.Find(tt.client), tt.scope, func() ([]string, error) { return tt.roles, tt.rolesErr })
			if tt.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

func TestAuthCodeCanBeUsedOnce(t *testing.T) {
	storage := NewAuthCodeStorage()
	token, err := storage.NewToken(1, "directus", "", "", "", "")
	require.NoError(t, err)

	var used atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if storage.Use(token.Code) == nil {
				used.Add(1)
			}
		})
	}
	wg.Wait()
	require.EqualValues(t, 1, used.Load())

	_, err = storage.Get(token.Code)
	require.Error(t, err)
}
