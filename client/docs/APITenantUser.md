# APITenantUser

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
**Verified** | Pointer to **NullableBool** |  | [optional] 
**LoginCount** | Pointer to **NullableInt32** |  | [optional] 
**OptedInNotifications** | Pointer to **NullableBool** |  | [optional] 
**OptedInTenantNotifications** | Pointer to **NullableBool** |  | [optional] 
**HideAccountCode** | Pointer to **NullableBool** |  | [optional] 
**IsHelpRequestAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsAccountOwner** | Pointer to **NullableBool** |  | [optional] 
**IsAdminAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsBillingAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsAnalyticsAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsCustomizationAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsManageDataAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsCommentModeratorAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsAPIAdmin** | Pointer to **NullableBool** |  | [optional] 
**ModeratorIds** | Pointer to **[]string** |  | [optional] 
**DigestEmailFrequency** | Pointer to [**NullableDigestEmailFrequency**](DigestEmailFrequency.md) |  | [optional] 
**LastLoginDate** | Pointer to **NullableTime** |  | [optional] 

## Methods

### NewAPITenantUser

`func NewAPITenantUser(id string, username string, ) *APITenantUser`

NewAPITenantUser instantiates a new APITenantUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPITenantUserWithDefaults

`func NewAPITenantUserWithDefaults() *APITenantUser`

NewAPITenantUserWithDefaults instantiates a new APITenantUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APITenantUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APITenantUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APITenantUser) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APITenantUser) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APITenantUser) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APITenantUser) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *APITenantUser) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.

### SetTenantIdNil

`func (o *APITenantUser) SetTenantIdNil(b bool)`

 SetTenantIdNil sets the value for TenantId to be an explicit nil

### UnsetTenantId
`func (o *APITenantUser) UnsetTenantId()`

UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil
### GetUsername

`func (o *APITenantUser) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *APITenantUser) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *APITenantUser) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetDisplayName

`func (o *APITenantUser) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *APITenantUser) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *APITenantUser) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *APITenantUser) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *APITenantUser) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *APITenantUser) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetWebsiteUrl

`func (o *APITenantUser) GetWebsiteUrl() string`

GetWebsiteUrl returns the WebsiteUrl field if non-nil, zero value otherwise.

### GetWebsiteUrlOk

`func (o *APITenantUser) GetWebsiteUrlOk() (*string, bool)`

GetWebsiteUrlOk returns a tuple with the WebsiteUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsiteUrl

`func (o *APITenantUser) SetWebsiteUrl(v string)`

SetWebsiteUrl sets WebsiteUrl field to given value.

### HasWebsiteUrl

`func (o *APITenantUser) HasWebsiteUrl() bool`

HasWebsiteUrl returns a boolean if a field has been set.

### SetWebsiteUrlNil

`func (o *APITenantUser) SetWebsiteUrlNil(b bool)`

 SetWebsiteUrlNil sets the value for WebsiteUrl to be an explicit nil

### UnsetWebsiteUrl
`func (o *APITenantUser) UnsetWebsiteUrl()`

UnsetWebsiteUrl ensures that no value is present for WebsiteUrl, not even an explicit nil
### GetEmail

`func (o *APITenantUser) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *APITenantUser) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *APITenantUser) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *APITenantUser) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### SetEmailNil

`func (o *APITenantUser) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *APITenantUser) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetSignUpDate

`func (o *APITenantUser) GetSignUpDate() int64`

GetSignUpDate returns the SignUpDate field if non-nil, zero value otherwise.

### GetSignUpDateOk

`func (o *APITenantUser) GetSignUpDateOk() (*int64, bool)`

GetSignUpDateOk returns a tuple with the SignUpDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignUpDate

`func (o *APITenantUser) SetSignUpDate(v int64)`

SetSignUpDate sets SignUpDate field to given value.

### HasSignUpDate

`func (o *APITenantUser) HasSignUpDate() bool`

HasSignUpDate returns a boolean if a field has been set.

### SetSignUpDateNil

`func (o *APITenantUser) SetSignUpDateNil(b bool)`

 SetSignUpDateNil sets the value for SignUpDate to be an explicit nil

### UnsetSignUpDate
`func (o *APITenantUser) UnsetSignUpDate()`

UnsetSignUpDate ensures that no value is present for SignUpDate, not even an explicit nil
### GetCreatedFromUrlId

`func (o *APITenantUser) GetCreatedFromUrlId() string`

GetCreatedFromUrlId returns the CreatedFromUrlId field if non-nil, zero value otherwise.

### GetCreatedFromUrlIdOk

`func (o *APITenantUser) GetCreatedFromUrlIdOk() (*string, bool)`

GetCreatedFromUrlIdOk returns a tuple with the CreatedFromUrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFromUrlId

`func (o *APITenantUser) SetCreatedFromUrlId(v string)`

SetCreatedFromUrlId sets CreatedFromUrlId field to given value.

### HasCreatedFromUrlId

`func (o *APITenantUser) HasCreatedFromUrlId() bool`

HasCreatedFromUrlId returns a boolean if a field has been set.

### SetCreatedFromUrlIdNil

`func (o *APITenantUser) SetCreatedFromUrlIdNil(b bool)`

 SetCreatedFromUrlIdNil sets the value for CreatedFromUrlId to be an explicit nil

### UnsetCreatedFromUrlId
`func (o *APITenantUser) UnsetCreatedFromUrlId()`

UnsetCreatedFromUrlId ensures that no value is present for CreatedFromUrlId, not even an explicit nil
### GetCreatedFromTenantId

`func (o *APITenantUser) GetCreatedFromTenantId() string`

GetCreatedFromTenantId returns the CreatedFromTenantId field if non-nil, zero value otherwise.

### GetCreatedFromTenantIdOk

`func (o *APITenantUser) GetCreatedFromTenantIdOk() (*string, bool)`

GetCreatedFromTenantIdOk returns a tuple with the CreatedFromTenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFromTenantId

`func (o *APITenantUser) SetCreatedFromTenantId(v string)`

SetCreatedFromTenantId sets CreatedFromTenantId field to given value.

### HasCreatedFromTenantId

`func (o *APITenantUser) HasCreatedFromTenantId() bool`

HasCreatedFromTenantId returns a boolean if a field has been set.

### SetCreatedFromTenantIdNil

`func (o *APITenantUser) SetCreatedFromTenantIdNil(b bool)`

 SetCreatedFromTenantIdNil sets the value for CreatedFromTenantId to be an explicit nil

### UnsetCreatedFromTenantId
`func (o *APITenantUser) UnsetCreatedFromTenantId()`

UnsetCreatedFromTenantId ensures that no value is present for CreatedFromTenantId, not even an explicit nil
### GetAvatarSrc

`func (o *APITenantUser) GetAvatarSrc() string`

GetAvatarSrc returns the AvatarSrc field if non-nil, zero value otherwise.

### GetAvatarSrcOk

`func (o *APITenantUser) GetAvatarSrcOk() (*string, bool)`

GetAvatarSrcOk returns a tuple with the AvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarSrc

`func (o *APITenantUser) SetAvatarSrc(v string)`

SetAvatarSrc sets AvatarSrc field to given value.

### HasAvatarSrc

`func (o *APITenantUser) HasAvatarSrc() bool`

HasAvatarSrc returns a boolean if a field has been set.

### SetAvatarSrcNil

`func (o *APITenantUser) SetAvatarSrcNil(b bool)`

 SetAvatarSrcNil sets the value for AvatarSrc to be an explicit nil

### UnsetAvatarSrc
`func (o *APITenantUser) UnsetAvatarSrc()`

UnsetAvatarSrc ensures that no value is present for AvatarSrc, not even an explicit nil
### GetLocale

`func (o *APITenantUser) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *APITenantUser) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *APITenantUser) SetLocale(v string)`

SetLocale sets Locale field to given value.

### HasLocale

`func (o *APITenantUser) HasLocale() bool`

HasLocale returns a boolean if a field has been set.

### SetLocaleNil

`func (o *APITenantUser) SetLocaleNil(b bool)`

 SetLocaleNil sets the value for Locale to be an explicit nil

### UnsetLocale
`func (o *APITenantUser) UnsetLocale()`

UnsetLocale ensures that no value is present for Locale, not even an explicit nil
### GetDisplayLabel

`func (o *APITenantUser) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *APITenantUser) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *APITenantUser) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.

### HasDisplayLabel

`func (o *APITenantUser) HasDisplayLabel() bool`

HasDisplayLabel returns a boolean if a field has been set.

### SetDisplayLabelNil

`func (o *APITenantUser) SetDisplayLabelNil(b bool)`

 SetDisplayLabelNil sets the value for DisplayLabel to be an explicit nil

### UnsetDisplayLabel
`func (o *APITenantUser) UnsetDisplayLabel()`

UnsetDisplayLabel ensures that no value is present for DisplayLabel, not even an explicit nil
### GetKarma

`func (o *APITenantUser) GetKarma() float64`

GetKarma returns the Karma field if non-nil, zero value otherwise.

### GetKarmaOk

`func (o *APITenantUser) GetKarmaOk() (*float64, bool)`

GetKarmaOk returns a tuple with the Karma field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKarma

`func (o *APITenantUser) SetKarma(v float64)`

SetKarma sets Karma field to given value.

### HasKarma

`func (o *APITenantUser) HasKarma() bool`

HasKarma returns a boolean if a field has been set.

### SetKarmaNil

`func (o *APITenantUser) SetKarmaNil(b bool)`

 SetKarmaNil sets the value for Karma to be an explicit nil

### UnsetKarma
`func (o *APITenantUser) UnsetKarma()`

UnsetKarma ensures that no value is present for Karma, not even an explicit nil
### GetVerified

`func (o *APITenantUser) GetVerified() bool`

GetVerified returns the Verified field if non-nil, zero value otherwise.

### GetVerifiedOk

`func (o *APITenantUser) GetVerifiedOk() (*bool, bool)`

GetVerifiedOk returns a tuple with the Verified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerified

`func (o *APITenantUser) SetVerified(v bool)`

SetVerified sets Verified field to given value.

### HasVerified

`func (o *APITenantUser) HasVerified() bool`

HasVerified returns a boolean if a field has been set.

### SetVerifiedNil

`func (o *APITenantUser) SetVerifiedNil(b bool)`

 SetVerifiedNil sets the value for Verified to be an explicit nil

### UnsetVerified
`func (o *APITenantUser) UnsetVerified()`

UnsetVerified ensures that no value is present for Verified, not even an explicit nil
### GetLoginCount

`func (o *APITenantUser) GetLoginCount() int32`

GetLoginCount returns the LoginCount field if non-nil, zero value otherwise.

### GetLoginCountOk

`func (o *APITenantUser) GetLoginCountOk() (*int32, bool)`

GetLoginCountOk returns a tuple with the LoginCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoginCount

`func (o *APITenantUser) SetLoginCount(v int32)`

SetLoginCount sets LoginCount field to given value.

### HasLoginCount

`func (o *APITenantUser) HasLoginCount() bool`

HasLoginCount returns a boolean if a field has been set.

### SetLoginCountNil

`func (o *APITenantUser) SetLoginCountNil(b bool)`

 SetLoginCountNil sets the value for LoginCount to be an explicit nil

### UnsetLoginCount
`func (o *APITenantUser) UnsetLoginCount()`

UnsetLoginCount ensures that no value is present for LoginCount, not even an explicit nil
### GetOptedInNotifications

`func (o *APITenantUser) GetOptedInNotifications() bool`

GetOptedInNotifications returns the OptedInNotifications field if non-nil, zero value otherwise.

### GetOptedInNotificationsOk

`func (o *APITenantUser) GetOptedInNotificationsOk() (*bool, bool)`

GetOptedInNotificationsOk returns a tuple with the OptedInNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptedInNotifications

`func (o *APITenantUser) SetOptedInNotifications(v bool)`

SetOptedInNotifications sets OptedInNotifications field to given value.

### HasOptedInNotifications

`func (o *APITenantUser) HasOptedInNotifications() bool`

HasOptedInNotifications returns a boolean if a field has been set.

### SetOptedInNotificationsNil

`func (o *APITenantUser) SetOptedInNotificationsNil(b bool)`

 SetOptedInNotificationsNil sets the value for OptedInNotifications to be an explicit nil

### UnsetOptedInNotifications
`func (o *APITenantUser) UnsetOptedInNotifications()`

UnsetOptedInNotifications ensures that no value is present for OptedInNotifications, not even an explicit nil
### GetOptedInTenantNotifications

`func (o *APITenantUser) GetOptedInTenantNotifications() bool`

GetOptedInTenantNotifications returns the OptedInTenantNotifications field if non-nil, zero value otherwise.

### GetOptedInTenantNotificationsOk

`func (o *APITenantUser) GetOptedInTenantNotificationsOk() (*bool, bool)`

GetOptedInTenantNotificationsOk returns a tuple with the OptedInTenantNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptedInTenantNotifications

`func (o *APITenantUser) SetOptedInTenantNotifications(v bool)`

SetOptedInTenantNotifications sets OptedInTenantNotifications field to given value.

### HasOptedInTenantNotifications

`func (o *APITenantUser) HasOptedInTenantNotifications() bool`

HasOptedInTenantNotifications returns a boolean if a field has been set.

### SetOptedInTenantNotificationsNil

`func (o *APITenantUser) SetOptedInTenantNotificationsNil(b bool)`

 SetOptedInTenantNotificationsNil sets the value for OptedInTenantNotifications to be an explicit nil

### UnsetOptedInTenantNotifications
`func (o *APITenantUser) UnsetOptedInTenantNotifications()`

UnsetOptedInTenantNotifications ensures that no value is present for OptedInTenantNotifications, not even an explicit nil
### GetHideAccountCode

`func (o *APITenantUser) GetHideAccountCode() bool`

GetHideAccountCode returns the HideAccountCode field if non-nil, zero value otherwise.

### GetHideAccountCodeOk

`func (o *APITenantUser) GetHideAccountCodeOk() (*bool, bool)`

GetHideAccountCodeOk returns a tuple with the HideAccountCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHideAccountCode

`func (o *APITenantUser) SetHideAccountCode(v bool)`

SetHideAccountCode sets HideAccountCode field to given value.

### HasHideAccountCode

`func (o *APITenantUser) HasHideAccountCode() bool`

HasHideAccountCode returns a boolean if a field has been set.

### SetHideAccountCodeNil

`func (o *APITenantUser) SetHideAccountCodeNil(b bool)`

 SetHideAccountCodeNil sets the value for HideAccountCode to be an explicit nil

### UnsetHideAccountCode
`func (o *APITenantUser) UnsetHideAccountCode()`

UnsetHideAccountCode ensures that no value is present for HideAccountCode, not even an explicit nil
### GetIsHelpRequestAdmin

`func (o *APITenantUser) GetIsHelpRequestAdmin() bool`

GetIsHelpRequestAdmin returns the IsHelpRequestAdmin field if non-nil, zero value otherwise.

### GetIsHelpRequestAdminOk

`func (o *APITenantUser) GetIsHelpRequestAdminOk() (*bool, bool)`

GetIsHelpRequestAdminOk returns a tuple with the IsHelpRequestAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsHelpRequestAdmin

`func (o *APITenantUser) SetIsHelpRequestAdmin(v bool)`

SetIsHelpRequestAdmin sets IsHelpRequestAdmin field to given value.

### HasIsHelpRequestAdmin

`func (o *APITenantUser) HasIsHelpRequestAdmin() bool`

HasIsHelpRequestAdmin returns a boolean if a field has been set.

### SetIsHelpRequestAdminNil

`func (o *APITenantUser) SetIsHelpRequestAdminNil(b bool)`

 SetIsHelpRequestAdminNil sets the value for IsHelpRequestAdmin to be an explicit nil

### UnsetIsHelpRequestAdmin
`func (o *APITenantUser) UnsetIsHelpRequestAdmin()`

UnsetIsHelpRequestAdmin ensures that no value is present for IsHelpRequestAdmin, not even an explicit nil
### GetIsAccountOwner

`func (o *APITenantUser) GetIsAccountOwner() bool`

GetIsAccountOwner returns the IsAccountOwner field if non-nil, zero value otherwise.

### GetIsAccountOwnerOk

`func (o *APITenantUser) GetIsAccountOwnerOk() (*bool, bool)`

GetIsAccountOwnerOk returns a tuple with the IsAccountOwner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAccountOwner

`func (o *APITenantUser) SetIsAccountOwner(v bool)`

SetIsAccountOwner sets IsAccountOwner field to given value.

### HasIsAccountOwner

`func (o *APITenantUser) HasIsAccountOwner() bool`

HasIsAccountOwner returns a boolean if a field has been set.

### SetIsAccountOwnerNil

`func (o *APITenantUser) SetIsAccountOwnerNil(b bool)`

 SetIsAccountOwnerNil sets the value for IsAccountOwner to be an explicit nil

### UnsetIsAccountOwner
`func (o *APITenantUser) UnsetIsAccountOwner()`

UnsetIsAccountOwner ensures that no value is present for IsAccountOwner, not even an explicit nil
### GetIsAdminAdmin

`func (o *APITenantUser) GetIsAdminAdmin() bool`

GetIsAdminAdmin returns the IsAdminAdmin field if non-nil, zero value otherwise.

### GetIsAdminAdminOk

`func (o *APITenantUser) GetIsAdminAdminOk() (*bool, bool)`

GetIsAdminAdminOk returns a tuple with the IsAdminAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAdminAdmin

`func (o *APITenantUser) SetIsAdminAdmin(v bool)`

SetIsAdminAdmin sets IsAdminAdmin field to given value.

### HasIsAdminAdmin

`func (o *APITenantUser) HasIsAdminAdmin() bool`

HasIsAdminAdmin returns a boolean if a field has been set.

### SetIsAdminAdminNil

`func (o *APITenantUser) SetIsAdminAdminNil(b bool)`

 SetIsAdminAdminNil sets the value for IsAdminAdmin to be an explicit nil

### UnsetIsAdminAdmin
`func (o *APITenantUser) UnsetIsAdminAdmin()`

UnsetIsAdminAdmin ensures that no value is present for IsAdminAdmin, not even an explicit nil
### GetIsBillingAdmin

`func (o *APITenantUser) GetIsBillingAdmin() bool`

GetIsBillingAdmin returns the IsBillingAdmin field if non-nil, zero value otherwise.

### GetIsBillingAdminOk

`func (o *APITenantUser) GetIsBillingAdminOk() (*bool, bool)`

GetIsBillingAdminOk returns a tuple with the IsBillingAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBillingAdmin

`func (o *APITenantUser) SetIsBillingAdmin(v bool)`

SetIsBillingAdmin sets IsBillingAdmin field to given value.

### HasIsBillingAdmin

`func (o *APITenantUser) HasIsBillingAdmin() bool`

HasIsBillingAdmin returns a boolean if a field has been set.

### SetIsBillingAdminNil

`func (o *APITenantUser) SetIsBillingAdminNil(b bool)`

 SetIsBillingAdminNil sets the value for IsBillingAdmin to be an explicit nil

### UnsetIsBillingAdmin
`func (o *APITenantUser) UnsetIsBillingAdmin()`

UnsetIsBillingAdmin ensures that no value is present for IsBillingAdmin, not even an explicit nil
### GetIsAnalyticsAdmin

`func (o *APITenantUser) GetIsAnalyticsAdmin() bool`

GetIsAnalyticsAdmin returns the IsAnalyticsAdmin field if non-nil, zero value otherwise.

### GetIsAnalyticsAdminOk

`func (o *APITenantUser) GetIsAnalyticsAdminOk() (*bool, bool)`

GetIsAnalyticsAdminOk returns a tuple with the IsAnalyticsAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAnalyticsAdmin

`func (o *APITenantUser) SetIsAnalyticsAdmin(v bool)`

SetIsAnalyticsAdmin sets IsAnalyticsAdmin field to given value.

### HasIsAnalyticsAdmin

`func (o *APITenantUser) HasIsAnalyticsAdmin() bool`

HasIsAnalyticsAdmin returns a boolean if a field has been set.

### SetIsAnalyticsAdminNil

`func (o *APITenantUser) SetIsAnalyticsAdminNil(b bool)`

 SetIsAnalyticsAdminNil sets the value for IsAnalyticsAdmin to be an explicit nil

### UnsetIsAnalyticsAdmin
`func (o *APITenantUser) UnsetIsAnalyticsAdmin()`

UnsetIsAnalyticsAdmin ensures that no value is present for IsAnalyticsAdmin, not even an explicit nil
### GetIsCustomizationAdmin

`func (o *APITenantUser) GetIsCustomizationAdmin() bool`

GetIsCustomizationAdmin returns the IsCustomizationAdmin field if non-nil, zero value otherwise.

### GetIsCustomizationAdminOk

`func (o *APITenantUser) GetIsCustomizationAdminOk() (*bool, bool)`

GetIsCustomizationAdminOk returns a tuple with the IsCustomizationAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCustomizationAdmin

`func (o *APITenantUser) SetIsCustomizationAdmin(v bool)`

SetIsCustomizationAdmin sets IsCustomizationAdmin field to given value.

### HasIsCustomizationAdmin

`func (o *APITenantUser) HasIsCustomizationAdmin() bool`

HasIsCustomizationAdmin returns a boolean if a field has been set.

### SetIsCustomizationAdminNil

`func (o *APITenantUser) SetIsCustomizationAdminNil(b bool)`

 SetIsCustomizationAdminNil sets the value for IsCustomizationAdmin to be an explicit nil

### UnsetIsCustomizationAdmin
`func (o *APITenantUser) UnsetIsCustomizationAdmin()`

UnsetIsCustomizationAdmin ensures that no value is present for IsCustomizationAdmin, not even an explicit nil
### GetIsManageDataAdmin

`func (o *APITenantUser) GetIsManageDataAdmin() bool`

GetIsManageDataAdmin returns the IsManageDataAdmin field if non-nil, zero value otherwise.

### GetIsManageDataAdminOk

`func (o *APITenantUser) GetIsManageDataAdminOk() (*bool, bool)`

GetIsManageDataAdminOk returns a tuple with the IsManageDataAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsManageDataAdmin

`func (o *APITenantUser) SetIsManageDataAdmin(v bool)`

SetIsManageDataAdmin sets IsManageDataAdmin field to given value.

### HasIsManageDataAdmin

`func (o *APITenantUser) HasIsManageDataAdmin() bool`

HasIsManageDataAdmin returns a boolean if a field has been set.

### SetIsManageDataAdminNil

`func (o *APITenantUser) SetIsManageDataAdminNil(b bool)`

 SetIsManageDataAdminNil sets the value for IsManageDataAdmin to be an explicit nil

### UnsetIsManageDataAdmin
`func (o *APITenantUser) UnsetIsManageDataAdmin()`

UnsetIsManageDataAdmin ensures that no value is present for IsManageDataAdmin, not even an explicit nil
### GetIsCommentModeratorAdmin

`func (o *APITenantUser) GetIsCommentModeratorAdmin() bool`

GetIsCommentModeratorAdmin returns the IsCommentModeratorAdmin field if non-nil, zero value otherwise.

### GetIsCommentModeratorAdminOk

`func (o *APITenantUser) GetIsCommentModeratorAdminOk() (*bool, bool)`

GetIsCommentModeratorAdminOk returns a tuple with the IsCommentModeratorAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCommentModeratorAdmin

`func (o *APITenantUser) SetIsCommentModeratorAdmin(v bool)`

SetIsCommentModeratorAdmin sets IsCommentModeratorAdmin field to given value.

### HasIsCommentModeratorAdmin

`func (o *APITenantUser) HasIsCommentModeratorAdmin() bool`

HasIsCommentModeratorAdmin returns a boolean if a field has been set.

### SetIsCommentModeratorAdminNil

`func (o *APITenantUser) SetIsCommentModeratorAdminNil(b bool)`

 SetIsCommentModeratorAdminNil sets the value for IsCommentModeratorAdmin to be an explicit nil

### UnsetIsCommentModeratorAdmin
`func (o *APITenantUser) UnsetIsCommentModeratorAdmin()`

UnsetIsCommentModeratorAdmin ensures that no value is present for IsCommentModeratorAdmin, not even an explicit nil
### GetIsAPIAdmin

`func (o *APITenantUser) GetIsAPIAdmin() bool`

GetIsAPIAdmin returns the IsAPIAdmin field if non-nil, zero value otherwise.

### GetIsAPIAdminOk

`func (o *APITenantUser) GetIsAPIAdminOk() (*bool, bool)`

GetIsAPIAdminOk returns a tuple with the IsAPIAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAPIAdmin

`func (o *APITenantUser) SetIsAPIAdmin(v bool)`

SetIsAPIAdmin sets IsAPIAdmin field to given value.

### HasIsAPIAdmin

`func (o *APITenantUser) HasIsAPIAdmin() bool`

HasIsAPIAdmin returns a boolean if a field has been set.

### SetIsAPIAdminNil

`func (o *APITenantUser) SetIsAPIAdminNil(b bool)`

 SetIsAPIAdminNil sets the value for IsAPIAdmin to be an explicit nil

### UnsetIsAPIAdmin
`func (o *APITenantUser) UnsetIsAPIAdmin()`

UnsetIsAPIAdmin ensures that no value is present for IsAPIAdmin, not even an explicit nil
### GetModeratorIds

`func (o *APITenantUser) GetModeratorIds() []string`

GetModeratorIds returns the ModeratorIds field if non-nil, zero value otherwise.

### GetModeratorIdsOk

`func (o *APITenantUser) GetModeratorIdsOk() (*[]string, bool)`

GetModeratorIdsOk returns a tuple with the ModeratorIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModeratorIds

`func (o *APITenantUser) SetModeratorIds(v []string)`

SetModeratorIds sets ModeratorIds field to given value.

### HasModeratorIds

`func (o *APITenantUser) HasModeratorIds() bool`

HasModeratorIds returns a boolean if a field has been set.

### SetModeratorIdsNil

`func (o *APITenantUser) SetModeratorIdsNil(b bool)`

 SetModeratorIdsNil sets the value for ModeratorIds to be an explicit nil

### UnsetModeratorIds
`func (o *APITenantUser) UnsetModeratorIds()`

UnsetModeratorIds ensures that no value is present for ModeratorIds, not even an explicit nil
### GetDigestEmailFrequency

`func (o *APITenantUser) GetDigestEmailFrequency() DigestEmailFrequency`

GetDigestEmailFrequency returns the DigestEmailFrequency field if non-nil, zero value otherwise.

### GetDigestEmailFrequencyOk

`func (o *APITenantUser) GetDigestEmailFrequencyOk() (*DigestEmailFrequency, bool)`

GetDigestEmailFrequencyOk returns a tuple with the DigestEmailFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigestEmailFrequency

`func (o *APITenantUser) SetDigestEmailFrequency(v DigestEmailFrequency)`

SetDigestEmailFrequency sets DigestEmailFrequency field to given value.

### HasDigestEmailFrequency

`func (o *APITenantUser) HasDigestEmailFrequency() bool`

HasDigestEmailFrequency returns a boolean if a field has been set.

### SetDigestEmailFrequencyNil

`func (o *APITenantUser) SetDigestEmailFrequencyNil(b bool)`

 SetDigestEmailFrequencyNil sets the value for DigestEmailFrequency to be an explicit nil

### UnsetDigestEmailFrequency
`func (o *APITenantUser) UnsetDigestEmailFrequency()`

UnsetDigestEmailFrequency ensures that no value is present for DigestEmailFrequency, not even an explicit nil
### GetLastLoginDate

`func (o *APITenantUser) GetLastLoginDate() time.Time`

GetLastLoginDate returns the LastLoginDate field if non-nil, zero value otherwise.

### GetLastLoginDateOk

`func (o *APITenantUser) GetLastLoginDateOk() (*time.Time, bool)`

GetLastLoginDateOk returns a tuple with the LastLoginDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastLoginDate

`func (o *APITenantUser) SetLastLoginDate(v time.Time)`

SetLastLoginDate sets LastLoginDate field to given value.

### HasLastLoginDate

`func (o *APITenantUser) HasLastLoginDate() bool`

HasLastLoginDate returns a boolean if a field has been set.

### SetLastLoginDateNil

`func (o *APITenantUser) SetLastLoginDateNil(b bool)`

 SetLastLoginDateNil sets the value for LastLoginDate to be an explicit nil

### UnsetLastLoginDate
`func (o *APITenantUser) UnsetLastLoginDate()`

UnsetLastLoginDate ensures that no value is present for LastLoginDate, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


