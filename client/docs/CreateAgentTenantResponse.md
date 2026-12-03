# CreateAgentTenantResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**TenantId** | **string** | Pass as tenantId on every API and MCP call. | 
**ApiKey** | **string** | Full-access key for this tenant. Works immediately. Keep it secret. | 
**ClaimUrl** | **string** | Give this to the human. Opening it while logged in attaches the tenant to their account. | 
**ExpiresAt** | **string** | ISO date. The tenant and its key are deleted at this time unless claimed. | 
**ApiBaseUrl** | **string** |  | 
**McpUrl** | **string** |  | 

## Methods

### NewCreateAgentTenantResponse

`func NewCreateAgentTenantResponse(status APIStatus, tenantId string, apiKey string, claimUrl string, expiresAt string, apiBaseUrl string, mcpUrl string, ) *CreateAgentTenantResponse`

NewCreateAgentTenantResponse instantiates a new CreateAgentTenantResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAgentTenantResponseWithDefaults

`func NewCreateAgentTenantResponseWithDefaults() *CreateAgentTenantResponse`

NewCreateAgentTenantResponseWithDefaults instantiates a new CreateAgentTenantResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *CreateAgentTenantResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreateAgentTenantResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreateAgentTenantResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetTenantId

`func (o *CreateAgentTenantResponse) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *CreateAgentTenantResponse) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *CreateAgentTenantResponse) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetApiKey

`func (o *CreateAgentTenantResponse) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *CreateAgentTenantResponse) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *CreateAgentTenantResponse) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetClaimUrl

`func (o *CreateAgentTenantResponse) GetClaimUrl() string`

GetClaimUrl returns the ClaimUrl field if non-nil, zero value otherwise.

### GetClaimUrlOk

`func (o *CreateAgentTenantResponse) GetClaimUrlOk() (*string, bool)`

GetClaimUrlOk returns a tuple with the ClaimUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimUrl

`func (o *CreateAgentTenantResponse) SetClaimUrl(v string)`

SetClaimUrl sets ClaimUrl field to given value.


### GetExpiresAt

`func (o *CreateAgentTenantResponse) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *CreateAgentTenantResponse) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *CreateAgentTenantResponse) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.


### GetApiBaseUrl

`func (o *CreateAgentTenantResponse) GetApiBaseUrl() string`

GetApiBaseUrl returns the ApiBaseUrl field if non-nil, zero value otherwise.

### GetApiBaseUrlOk

`func (o *CreateAgentTenantResponse) GetApiBaseUrlOk() (*string, bool)`

GetApiBaseUrlOk returns a tuple with the ApiBaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiBaseUrl

`func (o *CreateAgentTenantResponse) SetApiBaseUrl(v string)`

SetApiBaseUrl sets ApiBaseUrl field to given value.


### GetMcpUrl

`func (o *CreateAgentTenantResponse) GetMcpUrl() string`

GetMcpUrl returns the McpUrl field if non-nil, zero value otherwise.

### GetMcpUrlOk

`func (o *CreateAgentTenantResponse) GetMcpUrlOk() (*string, bool)`

GetMcpUrlOk returns a tuple with the McpUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpUrl

`func (o *CreateAgentTenantResponse) SetMcpUrl(v string)`

SetMcpUrl sets McpUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


