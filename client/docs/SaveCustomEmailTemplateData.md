# SaveCustomEmailTemplateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | \&quot;new\&quot; to create. | 
**EmailTemplateId** | **string** |  | 
**DisplayName** | **string** |  | 
**Domain** | Pointer to **NullableString** |  | [optional] 
**Ejs** | **string** |  | 
**TranslationOverridesByLocale** | Pointer to **map[string]map[string]string** | Construct a type with a set of properties K of type T | [optional] 
**TestData** | Pointer to **interface{}** |  | [optional] 
**VerifiedRedirectUrl** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewSaveCustomEmailTemplateData

`func NewSaveCustomEmailTemplateData(id string, emailTemplateId string, displayName string, ejs string, ) *SaveCustomEmailTemplateData`

NewSaveCustomEmailTemplateData instantiates a new SaveCustomEmailTemplateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSaveCustomEmailTemplateDataWithDefaults

`func NewSaveCustomEmailTemplateDataWithDefaults() *SaveCustomEmailTemplateData`

NewSaveCustomEmailTemplateDataWithDefaults instantiates a new SaveCustomEmailTemplateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SaveCustomEmailTemplateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SaveCustomEmailTemplateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SaveCustomEmailTemplateData) SetId(v string)`

SetId sets Id field to given value.


### GetEmailTemplateId

`func (o *SaveCustomEmailTemplateData) GetEmailTemplateId() string`

GetEmailTemplateId returns the EmailTemplateId field if non-nil, zero value otherwise.

### GetEmailTemplateIdOk

`func (o *SaveCustomEmailTemplateData) GetEmailTemplateIdOk() (*string, bool)`

GetEmailTemplateIdOk returns a tuple with the EmailTemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailTemplateId

`func (o *SaveCustomEmailTemplateData) SetEmailTemplateId(v string)`

SetEmailTemplateId sets EmailTemplateId field to given value.


### GetDisplayName

`func (o *SaveCustomEmailTemplateData) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SaveCustomEmailTemplateData) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SaveCustomEmailTemplateData) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetDomain

`func (o *SaveCustomEmailTemplateData) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *SaveCustomEmailTemplateData) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *SaveCustomEmailTemplateData) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *SaveCustomEmailTemplateData) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### SetDomainNil

`func (o *SaveCustomEmailTemplateData) SetDomainNil(b bool)`

 SetDomainNil sets the value for Domain to be an explicit nil

### UnsetDomain
`func (o *SaveCustomEmailTemplateData) UnsetDomain()`

UnsetDomain ensures that no value is present for Domain, not even an explicit nil
### GetEjs

`func (o *SaveCustomEmailTemplateData) GetEjs() string`

GetEjs returns the Ejs field if non-nil, zero value otherwise.

### GetEjsOk

`func (o *SaveCustomEmailTemplateData) GetEjsOk() (*string, bool)`

GetEjsOk returns a tuple with the Ejs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEjs

`func (o *SaveCustomEmailTemplateData) SetEjs(v string)`

SetEjs sets Ejs field to given value.


### GetTranslationOverridesByLocale

`func (o *SaveCustomEmailTemplateData) GetTranslationOverridesByLocale() map[string]map[string]string`

GetTranslationOverridesByLocale returns the TranslationOverridesByLocale field if non-nil, zero value otherwise.

### GetTranslationOverridesByLocaleOk

`func (o *SaveCustomEmailTemplateData) GetTranslationOverridesByLocaleOk() (*map[string]map[string]string, bool)`

GetTranslationOverridesByLocaleOk returns a tuple with the TranslationOverridesByLocale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslationOverridesByLocale

`func (o *SaveCustomEmailTemplateData) SetTranslationOverridesByLocale(v map[string]map[string]string)`

SetTranslationOverridesByLocale sets TranslationOverridesByLocale field to given value.

### HasTranslationOverridesByLocale

`func (o *SaveCustomEmailTemplateData) HasTranslationOverridesByLocale() bool`

HasTranslationOverridesByLocale returns a boolean if a field has been set.

### GetTestData

`func (o *SaveCustomEmailTemplateData) GetTestData() interface{}`

GetTestData returns the TestData field if non-nil, zero value otherwise.

### GetTestDataOk

`func (o *SaveCustomEmailTemplateData) GetTestDataOk() (*interface{}, bool)`

GetTestDataOk returns a tuple with the TestData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestData

`func (o *SaveCustomEmailTemplateData) SetTestData(v interface{})`

SetTestData sets TestData field to given value.

### HasTestData

`func (o *SaveCustomEmailTemplateData) HasTestData() bool`

HasTestData returns a boolean if a field has been set.

### SetTestDataNil

`func (o *SaveCustomEmailTemplateData) SetTestDataNil(b bool)`

 SetTestDataNil sets the value for TestData to be an explicit nil

### UnsetTestData
`func (o *SaveCustomEmailTemplateData) UnsetTestData()`

UnsetTestData ensures that no value is present for TestData, not even an explicit nil
### GetVerifiedRedirectUrl

`func (o *SaveCustomEmailTemplateData) GetVerifiedRedirectUrl() string`

GetVerifiedRedirectUrl returns the VerifiedRedirectUrl field if non-nil, zero value otherwise.

### GetVerifiedRedirectUrlOk

`func (o *SaveCustomEmailTemplateData) GetVerifiedRedirectUrlOk() (*string, bool)`

GetVerifiedRedirectUrlOk returns a tuple with the VerifiedRedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedRedirectUrl

`func (o *SaveCustomEmailTemplateData) SetVerifiedRedirectUrl(v string)`

SetVerifiedRedirectUrl sets VerifiedRedirectUrl field to given value.

### HasVerifiedRedirectUrl

`func (o *SaveCustomEmailTemplateData) HasVerifiedRedirectUrl() bool`

HasVerifiedRedirectUrl returns a boolean if a field has been set.

### SetVerifiedRedirectUrlNil

`func (o *SaveCustomEmailTemplateData) SetVerifiedRedirectUrlNil(b bool)`

 SetVerifiedRedirectUrlNil sets the value for VerifiedRedirectUrl to be an explicit nil

### UnsetVerifiedRedirectUrl
`func (o *SaveCustomEmailTemplateData) UnsetVerifiedRedirectUrl()`

UnsetVerifiedRedirectUrl ensures that no value is present for VerifiedRedirectUrl, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


