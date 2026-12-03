package tests

import (
	"encoding/json"
	"testing"

	"github.com/fastcomments/fastcomments-go/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUnknownResponseFieldsAreIgnored tests that a field added to the API later does not break decoding
func TestUnknownResponseFieldsAreIgnored(t *testing.T) {
	var apiError client.APIError
	err := json.Unmarshal([]byte(`{"status":"failed","reason":"r","code":"c","addedLater":true}`), &apiError)
	require.NoError(t, err)
	assert.Equal(t, "c", apiError.GetCode())

	var config client.CustomConfigParameters
	err = json.Unmarshal([]byte(`{"noNewRootComments":true,"addedLater":{"nested":1}}`), &config)
	require.NoError(t, err)
	assert.True(t, config.GetNoNewRootComments())
}
