# APISSOUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Username** | **string** |  | 
**WebsiteUrl** | Pointer to **NullableString** |  | [optional] 
**Email** | Pointer to **NullableString** |  | [optional] 
**SignUpDate** | Pointer to **int64** |  | [optional] 
**CreatedFromUrlId** | Pointer to **NullableString** |  | [optional] 
**LoginCount** | Pointer to **int32** |  | [optional] 
**AvatarSrc** | Pointer to **NullableString** |  | [optional] 
**OptedInNotifications** | Pointer to **NullableBool** |  | [optional] 
**OptedInSubscriptionNotifications** | Pointer to **NullableBool** |  | [optional] 
**DisplayLabel** | Pointer to **NullableString** |  | [optional] 
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**IsAccountOwner** | Pointer to **NullableBool** |  | [optional] 
**IsAdminAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsCommentModeratorAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsProfileActivityPrivate** | Pointer to **NullableBool** |  | [optional] 
**IsProfileCommentsPrivate** | Pointer to **NullableBool** |  | [optional] 
**IsProfileDMDisabled** | Pointer to **NullableBool** |  | [optional] 
**HasBlockedUsers** | Pointer to **NullableBool** |  | [optional] 
**GroupIds** | Pointer to **[]string** |  | [optional] 

## Methods

### NewAPISSOUser

`func NewAPISSOUser(id string, username string, ) *APISSOUser`

NewAPISSOUser instantiates a new APISSOUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPISSOUserWithDefaults

`func NewAPISSOUserWithDefaults() *APISSOUser`

NewAPISSOUserWithDefaults instantiates a new APISSOUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APISSOUser) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APISSOUser) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APISSOUser) SetId(v string)`

SetId sets Id field to given value.


### GetUsername

`func (o *APISSOUser) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *APISSOUser) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *APISSOUser) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetWebsiteUrl

`func (o *APISSOUser) GetWebsiteUrl() string`

GetWebsiteUrl returns the WebsiteUrl field if non-nil, zero value otherwise.

### GetWebsiteUrlOk

`func (o *APISSOUser) GetWebsiteUrlOk() (*string, bool)`

GetWebsiteUrlOk returns a tuple with the WebsiteUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebsiteUrl

`func (o *APISSOUser) SetWebsiteUrl(v string)`

SetWebsiteUrl sets WebsiteUrl field to given value.

### HasWebsiteUrl

`func (o *APISSOUser) HasWebsiteUrl() bool`

HasWebsiteUrl returns a boolean if a field has been set.

### SetWebsiteUrlNil

`func (o *APISSOUser) SetWebsiteUrlNil(b bool)`

 SetWebsiteUrlNil sets the value for WebsiteUrl to be an explicit nil

### UnsetWebsiteUrl
`func (o *APISSOUser) UnsetWebsiteUrl()`

UnsetWebsiteUrl ensures that no value is present for WebsiteUrl, not even an explicit nil
### GetEmail

`func (o *APISSOUser) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *APISSOUser) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *APISSOUser) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *APISSOUser) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### SetEmailNil

`func (o *APISSOUser) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *APISSOUser) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetSignUpDate

`func (o *APISSOUser) GetSignUpDate() int64`

GetSignUpDate returns the SignUpDate field if non-nil, zero value otherwise.

### GetSignUpDateOk

`func (o *APISSOUser) GetSignUpDateOk() (*int64, bool)`

GetSignUpDateOk returns a tuple with the SignUpDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignUpDate

`func (o *APISSOUser) SetSignUpDate(v int64)`

SetSignUpDate sets SignUpDate field to given value.

### HasSignUpDate

`func (o *APISSOUser) HasSignUpDate() bool`

HasSignUpDate returns a boolean if a field has been set.

### GetCreatedFromUrlId

`func (o *APISSOUser) GetCreatedFromUrlId() string`

GetCreatedFromUrlId returns the CreatedFromUrlId field if non-nil, zero value otherwise.

### GetCreatedFromUrlIdOk

`func (o *APISSOUser) GetCreatedFromUrlIdOk() (*string, bool)`

GetCreatedFromUrlIdOk returns a tuple with the CreatedFromUrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFromUrlId

`func (o *APISSOUser) SetCreatedFromUrlId(v string)`

SetCreatedFromUrlId sets CreatedFromUrlId field to given value.

### HasCreatedFromUrlId

`func (o *APISSOUser) HasCreatedFromUrlId() bool`

HasCreatedFromUrlId returns a boolean if a field has been set.

### SetCreatedFromUrlIdNil

`func (o *APISSOUser) SetCreatedFromUrlIdNil(b bool)`

 SetCreatedFromUrlIdNil sets the value for CreatedFromUrlId to be an explicit nil

### UnsetCreatedFromUrlId
`func (o *APISSOUser) UnsetCreatedFromUrlId()`

UnsetCreatedFromUrlId ensures that no value is present for CreatedFromUrlId, not even an explicit nil
### GetLoginCount

`func (o *APISSOUser) GetLoginCount() int32`

GetLoginCount returns the LoginCount field if non-nil, zero value otherwise.

### GetLoginCountOk

`func (o *APISSOUser) GetLoginCountOk() (*int32, bool)`

GetLoginCountOk returns a tuple with the LoginCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoginCount

`func (o *APISSOUser) SetLoginCount(v int32)`

SetLoginCount sets LoginCount field to given value.

### HasLoginCount

`func (o *APISSOUser) HasLoginCount() bool`

HasLoginCount returns a boolean if a field has been set.

### GetAvatarSrc

`func (o *APISSOUser) GetAvatarSrc() string`

GetAvatarSrc returns the AvatarSrc field if non-nil, zero value otherwise.

### GetAvatarSrcOk

`func (o *APISSOUser) GetAvatarSrcOk() (*string, bool)`

GetAvatarSrcOk returns a tuple with the AvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarSrc

`func (o *APISSOUser) SetAvatarSrc(v string)`

SetAvatarSrc sets AvatarSrc field to given value.

### HasAvatarSrc

`func (o *APISSOUser) HasAvatarSrc() bool`

HasAvatarSrc returns a boolean if a field has been set.

### SetAvatarSrcNil

`func (o *APISSOUser) SetAvatarSrcNil(b bool)`

 SetAvatarSrcNil sets the value for AvatarSrc to be an explicit nil

### UnsetAvatarSrc
`func (o *APISSOUser) UnsetAvatarSrc()`

UnsetAvatarSrc ensures that no value is present for AvatarSrc, not even an explicit nil
### GetOptedInNotifications

`func (o *APISSOUser) GetOptedInNotifications() bool`

GetOptedInNotifications returns the OptedInNotifications field if non-nil, zero value otherwise.

### GetOptedInNotificationsOk

`func (o *APISSOUser) GetOptedInNotificationsOk() (*bool, bool)`

GetOptedInNotificationsOk returns a tuple with the OptedInNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptedInNotifications

`func (o *APISSOUser) SetOptedInNotifications(v bool)`

SetOptedInNotifications sets OptedInNotifications field to given value.

### HasOptedInNotifications

`func (o *APISSOUser) HasOptedInNotifications() bool`

HasOptedInNotifications returns a boolean if a field has been set.

### SetOptedInNotificationsNil

`func (o *APISSOUser) SetOptedInNotificationsNil(b bool)`

 SetOptedInNotificationsNil sets the value for OptedInNotifications to be an explicit nil

### UnsetOptedInNotifications
`func (o *APISSOUser) UnsetOptedInNotifications()`

UnsetOptedInNotifications ensures that no value is present for OptedInNotifications, not even an explicit nil
### GetOptedInSubscriptionNotifications

`func (o *APISSOUser) GetOptedInSubscriptionNotifications() bool`

GetOptedInSubscriptionNotifications returns the OptedInSubscriptionNotifications field if non-nil, zero value otherwise.

### GetOptedInSubscriptionNotificationsOk

`func (o *APISSOUser) GetOptedInSubscriptionNotificationsOk() (*bool, bool)`

GetOptedInSubscriptionNotificationsOk returns a tuple with the OptedInSubscriptionNotifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptedInSubscriptionNotifications

`func (o *APISSOUser) SetOptedInSubscriptionNotifications(v bool)`

SetOptedInSubscriptionNotifications sets OptedInSubscriptionNotifications field to given value.

### HasOptedInSubscriptionNotifications

`func (o *APISSOUser) HasOptedInSubscriptionNotifications() bool`

HasOptedInSubscriptionNotifications returns a boolean if a field has been set.

### SetOptedInSubscriptionNotificationsNil

`func (o *APISSOUser) SetOptedInSubscriptionNotificationsNil(b bool)`

 SetOptedInSubscriptionNotificationsNil sets the value for OptedInSubscriptionNotifications to be an explicit nil

### UnsetOptedInSubscriptionNotifications
`func (o *APISSOUser) UnsetOptedInSubscriptionNotifications()`

UnsetOptedInSubscriptionNotifications ensures that no value is present for OptedInSubscriptionNotifications, not even an explicit nil
### GetDisplayLabel

`func (o *APISSOUser) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *APISSOUser) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *APISSOUser) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.

### HasDisplayLabel

`func (o *APISSOUser) HasDisplayLabel() bool`

HasDisplayLabel returns a boolean if a field has been set.

### SetDisplayLabelNil

`func (o *APISSOUser) SetDisplayLabelNil(b bool)`

 SetDisplayLabelNil sets the value for DisplayLabel to be an explicit nil

### UnsetDisplayLabel
`func (o *APISSOUser) UnsetDisplayLabel()`

UnsetDisplayLabel ensures that no value is present for DisplayLabel, not even an explicit nil
### GetDisplayName

`func (o *APISSOUser) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *APISSOUser) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *APISSOUser) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *APISSOUser) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *APISSOUser) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *APISSOUser) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetIsAccountOwner

`func (o *APISSOUser) GetIsAccountOwner() bool`

GetIsAccountOwner returns the IsAccountOwner field if non-nil, zero value otherwise.

### GetIsAccountOwnerOk

`func (o *APISSOUser) GetIsAccountOwnerOk() (*bool, bool)`

GetIsAccountOwnerOk returns a tuple with the IsAccountOwner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAccountOwner

`func (o *APISSOUser) SetIsAccountOwner(v bool)`

SetIsAccountOwner sets IsAccountOwner field to given value.

### HasIsAccountOwner

`func (o *APISSOUser) HasIsAccountOwner() bool`

HasIsAccountOwner returns a boolean if a field has been set.

### SetIsAccountOwnerNil

`func (o *APISSOUser) SetIsAccountOwnerNil(b bool)`

 SetIsAccountOwnerNil sets the value for IsAccountOwner to be an explicit nil

### UnsetIsAccountOwner
`func (o *APISSOUser) UnsetIsAccountOwner()`

UnsetIsAccountOwner ensures that no value is present for IsAccountOwner, not even an explicit nil
### GetIsAdminAdmin

`func (o *APISSOUser) GetIsAdminAdmin() bool`

GetIsAdminAdmin returns the IsAdminAdmin field if non-nil, zero value otherwise.

### GetIsAdminAdminOk

`func (o *APISSOUser) GetIsAdminAdminOk() (*bool, bool)`

GetIsAdminAdminOk returns a tuple with the IsAdminAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAdminAdmin

`func (o *APISSOUser) SetIsAdminAdmin(v bool)`

SetIsAdminAdmin sets IsAdminAdmin field to given value.

### HasIsAdminAdmin

`func (o *APISSOUser) HasIsAdminAdmin() bool`

HasIsAdminAdmin returns a boolean if a field has been set.

### SetIsAdminAdminNil

`func (o *APISSOUser) SetIsAdminAdminNil(b bool)`

 SetIsAdminAdminNil sets the value for IsAdminAdmin to be an explicit nil

### UnsetIsAdminAdmin
`func (o *APISSOUser) UnsetIsAdminAdmin()`

UnsetIsAdminAdmin ensures that no value is present for IsAdminAdmin, not even an explicit nil
### GetIsCommentModeratorAdmin

`func (o *APISSOUser) GetIsCommentModeratorAdmin() bool`

GetIsCommentModeratorAdmin returns the IsCommentModeratorAdmin field if non-nil, zero value otherwise.

### GetIsCommentModeratorAdminOk

`func (o *APISSOUser) GetIsCommentModeratorAdminOk() (*bool, bool)`

GetIsCommentModeratorAdminOk returns a tuple with the IsCommentModeratorAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCommentModeratorAdmin

`func (o *APISSOUser) SetIsCommentModeratorAdmin(v bool)`

SetIsCommentModeratorAdmin sets IsCommentModeratorAdmin field to given value.

### HasIsCommentModeratorAdmin

`func (o *APISSOUser) HasIsCommentModeratorAdmin() bool`

HasIsCommentModeratorAdmin returns a boolean if a field has been set.

### SetIsCommentModeratorAdminNil

`func (o *APISSOUser) SetIsCommentModeratorAdminNil(b bool)`

 SetIsCommentModeratorAdminNil sets the value for IsCommentModeratorAdmin to be an explicit nil

### UnsetIsCommentModeratorAdmin
`func (o *APISSOUser) UnsetIsCommentModeratorAdmin()`

UnsetIsCommentModeratorAdmin ensures that no value is present for IsCommentModeratorAdmin, not even an explicit nil
### GetIsProfileActivityPrivate

`func (o *APISSOUser) GetIsProfileActivityPrivate() bool`

GetIsProfileActivityPrivate returns the IsProfileActivityPrivate field if non-nil, zero value otherwise.

### GetIsProfileActivityPrivateOk

`func (o *APISSOUser) GetIsProfileActivityPrivateOk() (*bool, bool)`

GetIsProfileActivityPrivateOk returns a tuple with the IsProfileActivityPrivate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsProfileActivityPrivate

`func (o *APISSOUser) SetIsProfileActivityPrivate(v bool)`

SetIsProfileActivityPrivate sets IsProfileActivityPrivate field to given value.

### HasIsProfileActivityPrivate

`func (o *APISSOUser) HasIsProfileActivityPrivate() bool`

HasIsProfileActivityPrivate returns a boolean if a field has been set.

### SetIsProfileActivityPrivateNil

`func (o *APISSOUser) SetIsProfileActivityPrivateNil(b bool)`

 SetIsProfileActivityPrivateNil sets the value for IsProfileActivityPrivate to be an explicit nil

### UnsetIsProfileActivityPrivate
`func (o *APISSOUser) UnsetIsProfileActivityPrivate()`

UnsetIsProfileActivityPrivate ensures that no value is present for IsProfileActivityPrivate, not even an explicit nil
### GetIsProfileCommentsPrivate

`func (o *APISSOUser) GetIsProfileCommentsPrivate() bool`

GetIsProfileCommentsPrivate returns the IsProfileCommentsPrivate field if non-nil, zero value otherwise.

### GetIsProfileCommentsPrivateOk

`func (o *APISSOUser) GetIsProfileCommentsPrivateOk() (*bool, bool)`

GetIsProfileCommentsPrivateOk returns a tuple with the IsProfileCommentsPrivate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsProfileCommentsPrivate

`func (o *APISSOUser) SetIsProfileCommentsPrivate(v bool)`

SetIsProfileCommentsPrivate sets IsProfileCommentsPrivate field to given value.

### HasIsProfileCommentsPrivate

`func (o *APISSOUser) HasIsProfileCommentsPrivate() bool`

HasIsProfileCommentsPrivate returns a boolean if a field has been set.

### SetIsProfileCommentsPrivateNil

`func (o *APISSOUser) SetIsProfileCommentsPrivateNil(b bool)`

 SetIsProfileCommentsPrivateNil sets the value for IsProfileCommentsPrivate to be an explicit nil

### UnsetIsProfileCommentsPrivate
`func (o *APISSOUser) UnsetIsProfileCommentsPrivate()`

UnsetIsProfileCommentsPrivate ensures that no value is present for IsProfileCommentsPrivate, not even an explicit nil
### GetIsProfileDMDisabled

`func (o *APISSOUser) GetIsProfileDMDisabled() bool`

GetIsProfileDMDisabled returns the IsProfileDMDisabled field if non-nil, zero value otherwise.

### GetIsProfileDMDisabledOk

`func (o *APISSOUser) GetIsProfileDMDisabledOk() (*bool, bool)`

GetIsProfileDMDisabledOk returns a tuple with the IsProfileDMDisabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsProfileDMDisabled

`func (o *APISSOUser) SetIsProfileDMDisabled(v bool)`

SetIsProfileDMDisabled sets IsProfileDMDisabled field to given value.

### HasIsProfileDMDisabled

`func (o *APISSOUser) HasIsProfileDMDisabled() bool`

HasIsProfileDMDisabled returns a boolean if a field has been set.

### SetIsProfileDMDisabledNil

`func (o *APISSOUser) SetIsProfileDMDisabledNil(b bool)`

 SetIsProfileDMDisabledNil sets the value for IsProfileDMDisabled to be an explicit nil

### UnsetIsProfileDMDisabled
`func (o *APISSOUser) UnsetIsProfileDMDisabled()`

UnsetIsProfileDMDisabled ensures that no value is present for IsProfileDMDisabled, not even an explicit nil
### GetHasBlockedUsers

`func (o *APISSOUser) GetHasBlockedUsers() bool`

GetHasBlockedUsers returns the HasBlockedUsers field if non-nil, zero value otherwise.

### GetHasBlockedUsersOk

`func (o *APISSOUser) GetHasBlockedUsersOk() (*bool, bool)`

GetHasBlockedUsersOk returns a tuple with the HasBlockedUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasBlockedUsers

`func (o *APISSOUser) SetHasBlockedUsers(v bool)`

SetHasBlockedUsers sets HasBlockedUsers field to given value.

### HasHasBlockedUsers

`func (o *APISSOUser) HasHasBlockedUsers() bool`

HasHasBlockedUsers returns a boolean if a field has been set.

### SetHasBlockedUsersNil

`func (o *APISSOUser) SetHasBlockedUsersNil(b bool)`

 SetHasBlockedUsersNil sets the value for HasBlockedUsers to be an explicit nil

### UnsetHasBlockedUsers
`func (o *APISSOUser) UnsetHasBlockedUsers()`

UnsetHasBlockedUsers ensures that no value is present for HasBlockedUsers, not even an explicit nil
### GetGroupIds

`func (o *APISSOUser) GetGroupIds() []string`

GetGroupIds returns the GroupIds field if non-nil, zero value otherwise.

### GetGroupIdsOk

`func (o *APISSOUser) GetGroupIdsOk() (*[]string, bool)`

GetGroupIdsOk returns a tuple with the GroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupIds

`func (o *APISSOUser) SetGroupIds(v []string)`

SetGroupIds sets GroupIds field to given value.

### HasGroupIds

`func (o *APISSOUser) HasGroupIds() bool`

HasGroupIds returns a boolean if a field has been set.

### SetGroupIdsNil

`func (o *APISSOUser) SetGroupIdsNil(b bool)`

 SetGroupIdsNil sets the value for GroupIds to be an explicit nil

### UnsetGroupIds
`func (o *APISSOUser) UnsetGroupIds()`

UnsetGroupIds ensures that no value is present for GroupIds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


