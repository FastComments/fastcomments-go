# CreateAgentTenantBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Display name for the account. Defaults to the first domain. | [optional] 
**Domains** | Pointer to **[]string** | Domains the comment widget will be embedded on, e.g. [\&quot;example.com\&quot;]. At most 5. | [optional] 
**Agent** | Pointer to **string** | Free-form identifier of the agent making the request, e.g. \&quot;claude-code\&quot;. | [optional] 

## Methods

### NewCreateAgentTenantBody

`func NewCreateAgentTenantBody() *CreateAgentTenantBody`

NewCreateAgentTenantBody instantiates a new CreateAgentTenantBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAgentTenantBodyWithDefaults

`func NewCreateAgentTenantBodyWithDefaults() *CreateAgentTenantBody`

NewCreateAgentTenantBodyWithDefaults instantiates a new CreateAgentTenantBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CreateAgentTenantBody) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateAgentTenantBody) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateAgentTenantBody) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CreateAgentTenantBody) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDomains

`func (o *CreateAgentTenantBody) GetDomains() []string`

GetDomains returns the Domains field if non-nil, zero value otherwise.

### GetDomainsOk

`func (o *CreateAgentTenantBody) GetDomainsOk() (*[]string, bool)`

GetDomainsOk returns a tuple with the Domains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomains

`func (o *CreateAgentTenantBody) SetDomains(v []string)`

SetDomains sets Domains field to given value.

### HasDomains

`func (o *CreateAgentTenantBody) HasDomains() bool`

HasDomains returns a boolean if a field has been set.

### GetAgent

`func (o *CreateAgentTenantBody) GetAgent() string`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *CreateAgentTenantBody) GetAgentOk() (*string, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *CreateAgentTenantBody) SetAgent(v string)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *CreateAgentTenantBody) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


