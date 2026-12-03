package tests

import (
	"context"
	"testing"

	"github.com/fastcomments/fastcomments-go/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListResponsesParse checks that real records, which often lack optional fields, parse.
func TestListResponsesParse(t *testing.T) {
	tenantID := getTenantID()
	api := client.NewAPIClient(client.NewConfiguration()).DefaultAPI
	auth := context.WithValue(context.Background(), client.ContextAPIKeys, map[string]client.APIKey{
		"api_key": {Key: getAPIKey()},
	})

	ssoUsers, _, err := api.GetSSOUsers(auth).TenantId(tenantID).Execute()
	require.NoError(t, err)
	require.NotEmpty(t, ssoUsers.GetUsers())
	assert.NotEmpty(t, ssoUsers.GetUsers()[0].GetId())

	progress, _, err := api.GetUserBadgeProgressList(auth).TenantId(tenantID).Execute()
	require.NoError(t, err)
	require.NotEmpty(t, progress.GetUserBadgeProgresses())
	assert.NotEmpty(t, progress.GetUserBadgeProgresses()[0].GetId())

	tenantUsers, _, err := api.GetTenantUsers(auth).TenantId(tenantID).Execute()
	require.NoError(t, err)
	for _, user := range tenantUsers.GetTenantUsers() {
		assert.NotEmpty(t, user.GetId())
	}

	packages, _, err := api.GetTenantPackages(auth).TenantId(tenantID).Execute()
	require.NoError(t, err)
	for _, tenantPackage := range packages.GetTenantPackages() {
		assert.NotEmpty(t, tenantPackage.GetId())
	}

	notifications, _, err := api.GetNotifications(auth).TenantId(tenantID).Execute()
	require.NoError(t, err)
	for _, notification := range notifications.GetNotifications() {
		assert.NotEmpty(t, notification.GetId())
	}
}
