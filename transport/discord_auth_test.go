package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/FlashpointProject/flashpoint-submission-system/config"
	"github.com/FlashpointProject/flashpoint-submission-system/constants"
	"github.com/FlashpointProject/flashpoint-submission-system/utils"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

// The redirect_uri has to follow the visited domain, and has to be the same when authorizing and when exchanging the code.
func TestDiscordAuth_RedirectURIFollowsDomain(t *testing.T) {
	const first = "https://old.example/auth/callback"
	const second = "https://new.example/auth/callback"

	var exchanged string
	discord := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		exchanged = r.FormValue("redirect_uri")
		// Stop the login here, the rest needs the real Discord.
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer discord.Close()

	app := &App{Conf: &config.Config{
		OauthConf: &oauth2.Config{
			RedirectURL: first,
			Endpoint: oauth2.Endpoint{
				AuthURL:   "https://discord.example/authorize",
				TokenURL:  discord.URL,
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
		OauthRedirectURLs: []string{first, second},
	}}

	for host, expected := range map[string]string{
		"old.example":      first,
		"new.example":      second,
		"NEW.example":      second,
		"attacker.example": first,
	} {
		t.Run(host, func(t *testing.T) {
			rr := httptest.NewRecorder()
			app.HandleDiscordAuth(rr, httptest.NewRequest(http.MethodGet, "https://"+host+"/auth", nil))
			require.Equal(t, http.StatusTemporaryRedirect, rr.Code)
			location, err := url.Parse(rr.Header().Get("Location"))
			require.NoError(t, err)
			require.Equal(t, []string{expected}, location.Query()["redirect_uri"])

			// Discord sends the user back to the redirect_uri
			callback, err := url.Parse(expected)
			require.NoError(t, err)
			callback.RawQuery = url.Values{"code": {"code"}, "state": {location.Query().Get("state")}}.Encode()
			exchanged = ""
			req := httptest.NewRequest(http.MethodGet, callback.String(), nil)
			req = req.WithContext(context.WithValue(req.Context(), utils.CtxKeys.Log, logrus.NewEntry(logrus.New())))
			req = req.WithContext(context.WithValue(req.Context(), utils.CtxKeys.RequestType, constants.RequestWeb))
			app.HandleDiscordCallback(httptest.NewRecorder(), req)
			require.Equal(t, expected, exchanged)
		})
	}
}
