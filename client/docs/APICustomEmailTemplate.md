# APICustomEmailTemplate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**EmailTemplateId** | **string** |  | 
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**UpdatedAt** | Pointer to **NullableTime** |  | [optional] 
**UpdatedByUserId** | Pointer to **NullableString** |  | [optional] 
**Domain** | Pointer to **NullableString** |  | [optional] 
**Ejs** | Pointer to **NullableString** |  | [optional] 
**TranslationOverridesByLocale** | Pointer to **map[string]map[string]string** | Construct a type with a set of properties K of type T | [optional] 
**TestData** | Pointer to **interface{}** |  | [optional] 
**VerifiedRedirectUrl** | Pointer to **NullableString** | commenter-verify-post only: where the verify link sends the commenter instead of our success page. | [optional] 

## Methods

### NewAPICustomEmailTemplate

`func NewAPICustomEmailTemplate(id string, tenantId string, emailTemplateId string, ) *APICustomEmailTemplate`

NewAPICustomEmailTemplate instantiates a new APICustomEmailTemplate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPICustomEmailTemplateWithDefaults

`func NewAPICustomEmailTemplateWithDefaults() *APICustomEmailTemplate`

NewAPICustomEmailTemplateWithDefaults instantiates a new APICustomEmailTemplate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APICustomEmailTemplate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APICustomEmailTemplate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APICustomEmailTemplate) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APICustomEmailTemplate) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APICustomEmailTemplate) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APICustomEmailTemplate) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetEmailTemplateId

`func (o *APICustomEmailTemplate) GetEmailTemplateId() string`

GetEmailTemplateId returns the EmailTemplateId field if non-nil, zero value otherwise.

### GetEmailTemplateIdOk

`func (o *APICustomEmailTemplate) GetEmailTemplateIdOk() (*string, bool)`

GetEmailTemplateIdOk returns a tuple with the EmailTemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailTemplateId

`func (o *APICustomEmailTemplate) SetEmailTemplateId(v string)`

SetEmailTemplateId sets EmailTemplateId field to given value.


### GetDisplayName

`func (o *APICustomEmailTemplate) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *APICustomEmailTemplate) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *APICustomEmailTemplate) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *APICustomEmailTemplate) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *APICustomEmailTemplate) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *APICustomEmailTemplate) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetCreatedAt

`func (o *APICustomEmailTemplate) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APICustomEmailTemplate) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APICustomEmailTemplate) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APICustomEmailTemplate) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APICustomEmailTemplate) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APICustomEmailTemplate) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetUpdatedAt

`func (o *APICustomEmailTemplate) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *APICustomEmailTemplate) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *APICustomEmailTemplate) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *APICustomEmailTemplate) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### SetUpdatedAtNil

`func (o *APICustomEmailTemplate) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *APICustomEmailTemplate) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil
### GetUpdatedByUserId

`func (o *APICustomEmailTemplate) GetUpdatedByUserId() string`

GetUpdatedByUserId returns the UpdatedByUserId field if non-nil, zero value otherwise.

### GetUpdatedByUserIdOk

`func (o *APICustomEmailTemplate) GetUpdatedByUserIdOk() (*string, bool)`

GetUpdatedByUserIdOk returns a tuple with the UpdatedByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByUserId

`func (o *APICustomEmailTemplate) SetUpdatedByUserId(v string)`

SetUpdatedByUserId sets UpdatedByUserId field to given value.

### HasUpdatedByUserId

`func (o *APICustomEmailTemplate) HasUpdatedByUserId() bool`

HasUpdatedByUserId returns a boolean if a field has been set.

### SetUpdatedByUserIdNil

`func (o *APICustomEmailTemplate) SetUpdatedByUserIdNil(b bool)`

 SetUpdatedByUserIdNil sets the value for UpdatedByUserId to be an explicit nil

### UnsetUpdatedByUserId
`func (o *APICustomEmailTemplate) UnsetUpdatedByUserId()`

UnsetUpdatedByUserId ensures that no value is present for UpdatedByUserId, not even an explicit nil
### GetDomain

`func (o *APICustomEmailTemplate) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *APICustomEmailTemplate) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *APICustomEmailTemplate) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *APICustomEmailTemplate) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### SetDomainNil

`func (o *APICustomEmailTemplate) SetDomainNil(b bool)`

 SetDomainNil sets the value for Domain to be an explicit nil

### UnsetDomain
`func (o *APICustomEmailTemplate) UnsetDomain()`

UnsetDomain ensures that no value is present for Domain, not even an explicit nil
### GetEjs

`func (o *APICustomEmailTemplate) GetEjs() string`

GetEjs returns the Ejs field if non-nil, zero value otherwise.

### GetEjsOk

`func (o *APICustomEmailTemplate) GetEjsOk() (*string, bool)`

GetEjsOk returns a tuple with the Ejs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEjs

`func (o *APICustomEmailTemplate) SetEjs(v string)`

SetEjs sets Ejs field to given value.

### HasEjs

`func (o *APICustomEmailTemplate) HasEjs() bool`

HasEjs returns a boolean if a field has been set.

### SetEjsNil

`func (o *APICustomEmailTemplate) SetEjsNil(b bool)`

 SetEjsNil sets the value for Ejs to be an explicit nil

### UnsetEjs
`func (o *APICustomEmailTemplate) UnsetEjs()`

UnsetEjs ensures that no value is present for Ejs, not even an explicit nil
### GetTranslationOverridesByLocale

`func (o *APICustomEmailTemplate) GetTranslationOverridesByLocale() map[string]map[string]string`

GetTranslationOverridesByLocale returns the TranslationOverridesByLocale field if non-nil, zero value otherwise.

### GetTranslationOverridesByLocaleOk

`func (o *APICustomEmailTemplate) GetTranslationOverridesByLocaleOk() (*map[string]map[string]string, bool)`

GetTranslationOverridesByLocaleOk returns a tuple with the TranslationOverridesByLocale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslationOverridesByLocale

`func (o *APICustomEmailTemplate) SetTranslationOverridesByLocale(v map[string]map[string]string)`

SetTranslationOverridesByLocale sets TranslationOverridesByLocale field to given value.

### HasTranslationOverridesByLocale

`func (o *APICustomEmailTemplate) HasTranslationOverridesByLocale() bool`

HasTranslationOverridesByLocale returns a boolean if a field has been set.

### SetTranslationOverridesByLocaleNil

`func (o *APICustomEmailTemplate) SetTranslationOverridesByLocaleNil(b bool)`

 SetTranslationOverridesByLocaleNil sets the value for TranslationOverridesByLocale to be an explicit nil

### UnsetTranslationOverridesByLocale
`func (o *APICustomEmailTemplate) UnsetTranslationOverridesByLocale()`

UnsetTranslationOverridesByLocale ensures that no value is present for TranslationOverridesByLocale, not even an explicit nil
### GetTestData

`func (o *APICustomEmailTemplate) GetTestData() interface{}`

GetTestData returns the TestData field if non-nil, zero value otherwise.

### GetTestDataOk

`func (o *APICustomEmailTemplate) GetTestDataOk() (*interface{}, bool)`

GetTestDataOk returns a tuple with the TestData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestData

`func (o *APICustomEmailTemplate) SetTestData(v interface{})`

SetTestData sets TestData field to given value.

### HasTestData

`func (o *APICustomEmailTemplate) HasTestData() bool`

HasTestData returns a boolean if a field has been set.

### SetTestDataNil

`func (o *APICustomEmailTemplate) SetTestDataNil(b bool)`

 SetTestDataNil sets the value for TestData to be an explicit nil

### UnsetTestData
`func (o *APICustomEmailTemplate) UnsetTestData()`

UnsetTestData ensures that no value is present for TestData, not even an explicit nil
### GetVerifiedRedirectUrl

`func (o *APICustomEmailTemplate) GetVerifiedRedirectUrl() string`

GetVerifiedRedirectUrl returns the VerifiedRedirectUrl field if non-nil, zero value otherwise.

### GetVerifiedRedirectUrlOk

`func (o *APICustomEmailTemplate) GetVerifiedRedirectUrlOk() (*string, bool)`

GetVerifiedRedirectUrlOk returns a tuple with the VerifiedRedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedRedirectUrl

`func (o *APICustomEmailTemplate) SetVerifiedRedirectUrl(v string)`

SetVerifiedRedirectUrl sets VerifiedRedirectUrl field to given value.

### HasVerifiedRedirectUrl

`func (o *APICustomEmailTemplate) HasVerifiedRedirectUrl() bool`

HasVerifiedRedirectUrl returns a boolean if a field has been set.

### SetVerifiedRedirectUrlNil

`func (o *APICustomEmailTemplate) SetVerifiedRedirectUrlNil(b bool)`

 SetVerifiedRedirectUrlNil sets the value for VerifiedRedirectUrl to be an explicit nil

### UnsetVerifiedRedirectUrl
`func (o *APICustomEmailTemplate) UnsetVerifiedRedirectUrl()`

UnsetVerifiedRedirectUrl ensures that no value is present for VerifiedRedirectUrl, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


