# APIUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | Pointer to **NullableString** |  | [optional] 
**Username** | **string** |  | 
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**WebsiteUrl** | Pointer to **NullableString** |  | [optional] 
**Email** | Pointer to **NullableString** |  | [optional] 
**SignUpDate** | Pointer to **NullableInt64** |  | [optional] 
**CreatedFromUrlId** | Pointer to **NullableString** |  | [optional] 
**CreatedFromTenantId** | Pointer to **NullableString** |  | [optional] 
**AvatarSrc** | Pointer to **NullableString** |  | [optional] 
**Locale** | Pointer to **NullableString** |  | [optional] 
**DisplayLabel** | Pointer to **NullableString** |  | [optional] 
**Karma** | Pointer to **NullableFloat64** |  | [optional] 
**HasBlockedUsers** | Pointer to **NullableBool** |  | [optional] 

## Methods

### NewAPIUser

`func NewAPIUser(id string, username string, ) *APIUser`

NewAPIUser instantiates a new APIUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIUserWithDefaults

`func NewAPIUserWithDefaults() *APIUser`

NewAPIUserWithDefaults instantiates a new APIUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIUser) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIUser) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIUser) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIUser) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *APIUser) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.

### SetTenantIdNil

`func (o *APIUser) SetTenantIdNil(b bool)`

 SetTenantIdNil sets the value for TenantId to be an explicit nil

### UnsetTenantId
`func (o *APIUser) UnsetTenantId()`

UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil
### GetUsername

`func (o *APIUser) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *APIUser) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *APIUser) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetDisplayName

`func (o *APIUser) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *APIUser) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *APIUser) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *APIUser) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *APIUser) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *APIUser) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetWebsiteUrl

`func (o *APIUser) GetWebsiteUrl() string`

GetWebsiteUrl returns the WebsiteUrl field if non-nil, zero value otherwise.

### GetWebsiteUrlOk

`func (o *APIUser) GetWebsiteUrlOk() (*string, bool)`

GetWebsiteUrlOk returns a tuple with the WebsiteUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsiteUrl

`func (o *APIUser) SetWebsiteUrl(v string)`

SetWebsiteUrl sets WebsiteUrl field to given value.

### HasWebsiteUrl

`func (o *APIUser) HasWebsiteUrl() bool`

HasWebsiteUrl returns a boolean if a field has been set.

### SetWebsiteUrlNil

`func (o *APIUser) SetWebsiteUrlNil(b bool)`

 SetWebsiteUrlNil sets the value for WebsiteUrl to be an explicit nil

### UnsetWebsiteUrl
`func (o *APIUser) UnsetWebsiteUrl()`

UnsetWebsiteUrl ensures that no value is present for WebsiteUrl, not even an explicit nil
### GetEmail

`func (o *APIUser) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *APIUser) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *APIUser) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *APIUser) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### SetEmailNil

`func (o *APIUser) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *APIUser) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetSignUpDate

`func (o *APIUser) GetSignUpDate() int64`

GetSignUpDate returns the SignUpDate field if non-nil, zero value otherwise.

### GetSignUpDateOk

`func (o *APIUser) GetSignUpDateOk() (*int64, bool)`

GetSignUpDateOk returns a tuple with the SignUpDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignUpDate

`func (o *APIUser) SetSignUpDate(v int64)`

SetSignUpDate sets SignUpDate field to given value.

### HasSignUpDate

`func (o *APIUser) HasSignUpDate() bool`

HasSignUpDate returns a boolean if a field has been set.

### SetSignUpDateNil

`func (o *APIUser) SetSignUpDateNil(b bool)`

 SetSignUpDateNil sets the value for SignUpDate to be an explicit nil

### UnsetSignUpDate
`func (o *APIUser) UnsetSignUpDate()`

UnsetSignUpDate ensures that no value is present for SignUpDate, not even an explicit nil
### GetCreatedFromUrlId

`func (o *APIUser) GetCreatedFromUrlId() string`

GetCreatedFromUrlId returns the CreatedFromUrlId field if non-nil, zero value otherwise.

### GetCreatedFromUrlIdOk

`func (o *APIUser) GetCreatedFromUrlIdOk() (*string, bool)`

GetCreatedFromUrlIdOk returns a tuple with the CreatedFromUrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFromUrlId

`func (o *APIUser) SetCreatedFromUrlId(v string)`

SetCreatedFromUrlId sets CreatedFromUrlId field to given value.

### HasCreatedFromUrlId

`func (o *APIUser) HasCreatedFromUrlId() bool`

HasCreatedFromUrlId returns a boolean if a field has been set.

### SetCreatedFromUrlIdNil

`func (o *APIUser) SetCreatedFromUrlIdNil(b bool)`

 SetCreatedFromUrlIdNil sets the value for CreatedFromUrlId to be an explicit nil

### UnsetCreatedFromUrlId
`func (o *APIUser) UnsetCreatedFromUrlId()`

UnsetCreatedFromUrlId ensures that no value is present for CreatedFromUrlId, not even an explicit nil
### GetCreatedFromTenantId

`func (o *APIUser) GetCreatedFromTenantId() string`

GetCreatedFromTenantId returns the CreatedFromTenantId field if non-nil, zero value otherwise.

### GetCreatedFromTenantIdOk

`func (o *APIUser) GetCreatedFromTenantIdOk() (*string, bool)`

GetCreatedFromTenantIdOk returns a tuple with the CreatedFromTenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFromTenantId

`func (o *APIUser) SetCreatedFromTenantId(v string)`

SetCreatedFromTenantId sets CreatedFromTenantId field to given value.

### HasCreatedFromTenantId

`func (o *APIUser) HasCreatedFromTenantId() bool`

HasCreatedFromTenantId returns a boolean if a field has been set.

### SetCreatedFromTenantIdNil

`func (o *APIUser) SetCreatedFromTenantIdNil(b bool)`

 SetCreatedFromTenantIdNil sets the value for CreatedFromTenantId to be an explicit nil

### UnsetCreatedFromTenantId
`func (o *APIUser) UnsetCreatedFromTenantId()`

UnsetCreatedFromTenantId ensures that no value is present for CreatedFromTenantId, not even an explicit nil
### GetAvatarSrc

`func (o *APIUser) GetAvatarSrc() string`

GetAvatarSrc returns the AvatarSrc field if non-nil, zero value otherwise.

### GetAvatarSrcOk

`func (o *APIUser) GetAvatarSrcOk() (*string, bool)`

GetAvatarSrcOk returns a tuple with the AvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarSrc

`func (o *APIUser) SetAvatarSrc(v string)`

SetAvatarSrc sets AvatarSrc field to given value.

### HasAvatarSrc

`func (o *APIUser) HasAvatarSrc() bool`

HasAvatarSrc returns a boolean if a field has been set.

### SetAvatarSrcNil

`func (o *APIUser) SetAvatarSrcNil(b bool)`

 SetAvatarSrcNil sets the value for AvatarSrc to be an explicit nil

### UnsetAvatarSrc
`func (o *APIUser) UnsetAvatarSrc()`

UnsetAvatarSrc ensures that no value is present for AvatarSrc, not even an explicit nil
### GetLocale

`func (o *APIUser) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *APIUser) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *APIUser) SetLocale(v string)`

SetLocale sets Locale field to given value.

### HasLocale

`func (o *APIUser) HasLocale() bool`

HasLocale returns a boolean if a field has been set.

### SetLocaleNil

`func (o *APIUser) SetLocaleNil(b bool)`

 SetLocaleNil sets the value for Locale to be an explicit nil

### UnsetLocale
`func (o *APIUser) UnsetLocale()`

UnsetLocale ensures that no value is present for Locale, not even an explicit nil
### GetDisplayLabel

`func (o *APIUser) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *APIUser) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *APIUser) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.

### HasDisplayLabel

`func (o *APIUser) HasDisplayLabel() bool`

HasDisplayLabel returns a boolean if a field has been set.

### SetDisplayLabelNil

`func (o *APIUser) SetDisplayLabelNil(b bool)`

 SetDisplayLabelNil sets the value for DisplayLabel to be an explicit nil

### UnsetDisplayLabel
`func (o *APIUser) UnsetDisplayLabel()`

UnsetDisplayLabel ensures that no value is present for DisplayLabel, not even an explicit nil
### GetKarma

`func (o *APIUser) GetKarma() float64`

GetKarma returns the Karma field if non-nil, zero value otherwise.

### GetKarmaOk

`func (o *APIUser) GetKarmaOk() (*float64, bool)`

GetKarmaOk returns a tuple with the Karma field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKarma

`func (o *APIUser) SetKarma(v float64)`

SetKarma sets Karma field to given value.

### HasKarma

`func (o *APIUser) HasKarma() bool`

HasKarma returns a boolean if a field has been set.

### SetKarmaNil

`func (o *APIUser) SetKarmaNil(b bool)`

 SetKarmaNil sets the value for Karma to be an explicit nil

### UnsetKarma
`func (o *APIUser) UnsetKarma()`

UnsetKarma ensures that no value is present for Karma, not even an explicit nil
### GetHasBlockedUsers

`func (o *APIUser) GetHasBlockedUsers() bool`

GetHasBlockedUsers returns the HasBlockedUsers field if non-nil, zero value otherwise.

### GetHasBlockedUsersOk

`func (o *APIUser) GetHasBlockedUsersOk() (*bool, bool)`

GetHasBlockedUsersOk returns a tuple with the HasBlockedUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasBlockedUsers

`func (o *APIUser) SetHasBlockedUsers(v bool)`

SetHasBlockedUsers sets HasBlockedUsers field to given value.

### HasHasBlockedUsers

`func (o *APIUser) HasHasBlockedUsers() bool`

HasHasBlockedUsers returns a boolean if a field has been set.

### SetHasBlockedUsersNil

`func (o *APIUser) SetHasBlockedUsersNil(b bool)`

 SetHasBlockedUsersNil sets the value for HasBlockedUsers to be an explicit nil

### UnsetHasBlockedUsers
`func (o *APIUser) UnsetHasBlockedUsers()`

UnsetHasBlockedUsers ensures that no value is present for HasBlockedUsers, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


