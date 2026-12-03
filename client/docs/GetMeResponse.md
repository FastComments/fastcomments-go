# GetMeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**TenantId** | **string** |  | 
**TenantName** | **string** |  | 
**AuthType** | [**MeAuthType**](MeAuthType.md) |  | 
**Scopes** | [**[]OAuthScope**](OAuthScope.md) |  | 
**UserId** | Pointer to **string** | Only present for OAuth tokens: the user who authorized the application. | [optional] 
**Username** | Pointer to **string** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 

## Methods

### NewGetMeResponse

`func NewGetMeResponse(status APIStatus, tenantId string, tenantName string, authType MeAuthType, scopes []OAuthScope, ) *GetMeResponse`

NewGetMeResponse instantiates a new GetMeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMeResponseWithDefaults

`func NewGetMeResponseWithDefaults() *GetMeResponse`

NewGetMeResponseWithDefaults instantiates a new GetMeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetMeResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetMeResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetMeResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetTenantId

`func (o *GetMeResponse) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *GetMeResponse) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *GetMeResponse) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetTenantName

`func (o *GetMeResponse) GetTenantName() string`

GetTenantName returns the TenantName field if non-nil, zero value otherwise.

### GetTenantNameOk

`func (o *GetMeResponse) GetTenantNameOk() (*string, bool)`

GetTenantNameOk returns a tuple with the TenantName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantName

`func (o *GetMeResponse) SetTenantName(v string)`

SetTenantName sets TenantName field to given value.


### GetAuthType

`func (o *GetMeResponse) GetAuthType() MeAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *GetMeResponse) GetAuthTypeOk() (*MeAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *GetMeResponse) SetAuthType(v MeAuthType)`

SetAuthType sets AuthType field to given value.


### GetScopes

`func (o *GetMeResponse) GetScopes() []OAuthScope`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *GetMeResponse) GetScopesOk() (*[]OAuthScope, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *GetMeResponse) SetScopes(v []OAuthScope)`

SetScopes sets Scopes field to given value.


### GetUserId

`func (o *GetMeResponse) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *GetMeResponse) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *GetMeResponse) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *GetMeResponse) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetUsername

`func (o *GetMeResponse) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *GetMeResponse) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *GetMeResponse) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *GetMeResponse) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetEmail

`func (o *GetMeResponse) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *GetMeResponse) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *GetMeResponse) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *GetMeResponse) HasEmail() bool`

HasEmail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


