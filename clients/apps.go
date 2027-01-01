package clients

import (
	"github.com/FlashpointProject/flashpoint-submission-system/constants"
	"github.com/FlashpointProject/flashpoint-submission-system/types"
)

var BotUserMinID = int64(1000)

// Find returns the client application with the given ID, or nil
func Find(clientID string) *types.ClientApplication {
	for i := range ClientApps {
		if ClientApps[i].ClientId == clientID {
			return &ClientApps[i]
		}
	}
	return nil
}

var ClientApps = []types.ClientApplication{
	{
		UserID:    BotUserMinID + 2,
		UserRoles: []string{},
		ClientId:  "flashpoint-launcher",
		Name:      "Flashpoint Launcher",
		Scopes:    []string{types.AuthScopeIdentity, types.AuthScopeGameRead, types.AuthScopeGameEdit, types.AuthScopeSubmissionReadFiles, types.AuthScopeSubmissionRead, types.AuthScopeIndexRead},
		OwnerUID:  int64(689080719460663414), // Colin
	},
	{
		UserID:            BotUserMinID + 3,
		UserRoles:         []string{"Curator"},
		ClientId:          "flashpoint-community",
		Name:              "Flashpoint Community",
		Scopes:            []string{types.AuthScopeIdentity},
		RedirectURIs:      []string{"https://fpcomm-dev.colintest.site/auth/callback", "https://community.flashpointarchive.org/auth/callback", "https://community-test.flashpointarchive.org/auth/callback"},
		ClientCredsScopes: []string{types.AuthScopeIdentity, types.AuthScopeGameRead},
		OwnerUID:          int64(689080719460663414), // Colin
	},
	{
		UserID:       BotUserMinID + 4,
		UserRoles:    []string{},
		ClientId:     "planka",
		Name:         "Flashpoint Planka",
		Scopes:       []string{types.AuthScopeIdentity},
		RedirectURIs: []string{"https://roadmap.flashpointarchive.org/oidc-callback"},
		OwnerUID:     int64(689080719460663414), // Colin
	},
	{
		UserID:       BotUserMinID + 5,
		UserRoles:    []string{},
		ClientId:     "directus",
		Name:         "Flashpoint Directus",
		Scopes:       []string{types.AuthScopeIdentity},
		RedirectURIs: []string{"https://directus.flashpointarchive.org/auth/login/fpfss/callback"},
		OwnerUID:     int64(221956378627932160), // Dri0m
		Confidential: true,
		AllowedRoles: []string{constants.RoleModerator, constants.RoleAdministrator},
	},
}
