# APIUserNotification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**UserId** | Pointer to **NullableString** |  | [optional] 
**AnonUserId** | Pointer to **NullableString** |  | [optional] 
**UrlId** | Pointer to **NullableString** |  | [optional] 
**Url** | Pointer to **NullableString** |  | [optional] 
**PageTitle** | Pointer to **NullableString** |  | [optional] 
**RelatedObjectType** | [**NotificationObjectType**](NotificationObjectType.md) |  | 
**RelatedObjectId** | **string** |  | 
**Viewed** | **bool** |  | 
**CreatedAt** | **time.Time** |  | 
**Type** | [**NotificationType**](NotificationType.md) |  | 
**FromCommentId** | Pointer to **NullableString** |  | [optional] 
**FromVoteId** | Pointer to **NullableString** |  | [optional] 
**FromUserName** | Pointer to **NullableString** |  | [optional] 
**FromUserId** | Pointer to **NullableString** |  | [optional] 
**FromUserAvatarSrc** | Pointer to **NullableString** |  | [optional] 
**OptedOut** | Pointer to **NullableBool** |  | [optional] 

## Methods

### NewAPIUserNotification

`func NewAPIUserNotification(id string, tenantId string, relatedObjectType NotificationObjectType, relatedObjectId string, viewed bool, createdAt time.Time, type_ NotificationType, ) *APIUserNotification`

NewAPIUserNotification instantiates a new APIUserNotification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIUserNotificationWithDefaults

`func NewAPIUserNotificationWithDefaults() *APIUserNotification`

NewAPIUserNotificationWithDefaults instantiates a new APIUserNotification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIUserNotification) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIUserNotification) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIUserNotification) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIUserNotification) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIUserNotification) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIUserNotification) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetUserId

`func (o *APIUserNotification) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIUserNotification) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIUserNotification) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *APIUserNotification) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *APIUserNotification) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *APIUserNotification) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetAnonUserId

`func (o *APIUserNotification) GetAnonUserId() string`

GetAnonUserId returns the AnonUserId field if non-nil, zero value otherwise.

### GetAnonUserIdOk

`func (o *APIUserNotification) GetAnonUserIdOk() (*string, bool)`

GetAnonUserIdOk returns a tuple with the AnonUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonUserId

`func (o *APIUserNotification) SetAnonUserId(v string)`

SetAnonUserId sets AnonUserId field to given value.

### HasAnonUserId

`func (o *APIUserNotification) HasAnonUserId() bool`

HasAnonUserId returns a boolean if a field has been set.

### SetAnonUserIdNil

`func (o *APIUserNotification) SetAnonUserIdNil(b bool)`

 SetAnonUserIdNil sets the value for AnonUserId to be an explicit nil

### UnsetAnonUserId
`func (o *APIUserNotification) UnsetAnonUserId()`

UnsetAnonUserId ensures that no value is present for AnonUserId, not even an explicit nil
### GetUrlId

`func (o *APIUserNotification) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *APIUserNotification) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *APIUserNotification) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *APIUserNotification) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### SetUrlIdNil

`func (o *APIUserNotification) SetUrlIdNil(b bool)`

 SetUrlIdNil sets the value for UrlId to be an explicit nil

### UnsetUrlId
`func (o *APIUserNotification) UnsetUrlId()`

UnsetUrlId ensures that no value is present for UrlId, not even an explicit nil
### GetUrl

`func (o *APIUserNotification) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *APIUserNotification) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *APIUserNotification) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *APIUserNotification) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *APIUserNotification) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *APIUserNotification) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetPageTitle

`func (o *APIUserNotification) GetPageTitle() string`

GetPageTitle returns the PageTitle field if non-nil, zero value otherwise.

### GetPageTitleOk

`func (o *APIUserNotification) GetPageTitleOk() (*string, bool)`

GetPageTitleOk returns a tuple with the PageTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTitle

`func (o *APIUserNotification) SetPageTitle(v string)`

SetPageTitle sets PageTitle field to given value.

### HasPageTitle

`func (o *APIUserNotification) HasPageTitle() bool`

HasPageTitle returns a boolean if a field has been set.

### SetPageTitleNil

`func (o *APIUserNotification) SetPageTitleNil(b bool)`

 SetPageTitleNil sets the value for PageTitle to be an explicit nil

### UnsetPageTitle
`func (o *APIUserNotification) UnsetPageTitle()`

UnsetPageTitle ensures that no value is present for PageTitle, not even an explicit nil
### GetRelatedObjectType

`func (o *APIUserNotification) GetRelatedObjectType() NotificationObjectType`

GetRelatedObjectType returns the RelatedObjectType field if non-nil, zero value otherwise.

### GetRelatedObjectTypeOk

`func (o *APIUserNotification) GetRelatedObjectTypeOk() (*NotificationObjectType, bool)`

GetRelatedObjectTypeOk returns a tuple with the RelatedObjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelatedObjectType

`func (o *APIUserNotification) SetRelatedObjectType(v NotificationObjectType)`

SetRelatedObjectType sets RelatedObjectType field to given value.


### GetRelatedObjectId

`func (o *APIUserNotification) GetRelatedObjectId() string`

GetRelatedObjectId returns the RelatedObjectId field if non-nil, zero value otherwise.

### GetRelatedObjectIdOk

`func (o *APIUserNotification) GetRelatedObjectIdOk() (*string, bool)`

GetRelatedObjectIdOk returns a tuple with the RelatedObjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelatedObjectId

`func (o *APIUserNotification) SetRelatedObjectId(v string)`

SetRelatedObjectId sets RelatedObjectId field to given value.


### GetViewed

`func (o *APIUserNotification) GetViewed() bool`

GetViewed returns the Viewed field if non-nil, zero value otherwise.

### GetViewedOk

`func (o *APIUserNotification) GetViewedOk() (*bool, bool)`

GetViewedOk returns a tuple with the Viewed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewed

`func (o *APIUserNotification) SetViewed(v bool)`

SetViewed sets Viewed field to given value.


### GetCreatedAt

`func (o *APIUserNotification) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIUserNotification) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIUserNotification) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetType

`func (o *APIUserNotification) GetType() NotificationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIUserNotification) GetTypeOk() (*NotificationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIUserNotification) SetType(v NotificationType)`

SetType sets Type field to given value.


### GetFromCommentId

`func (o *APIUserNotification) GetFromCommentId() string`

GetFromCommentId returns the FromCommentId field if non-nil, zero value otherwise.

### GetFromCommentIdOk

`func (o *APIUserNotification) GetFromCommentIdOk() (*string, bool)`

GetFromCommentIdOk returns a tuple with the FromCommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromCommentId

`func (o *APIUserNotification) SetFromCommentId(v string)`

SetFromCommentId sets FromCommentId field to given value.

### HasFromCommentId

`func (o *APIUserNotification) HasFromCommentId() bool`

HasFromCommentId returns a boolean if a field has been set.

### SetFromCommentIdNil

`func (o *APIUserNotification) SetFromCommentIdNil(b bool)`

 SetFromCommentIdNil sets the value for FromCommentId to be an explicit nil

### UnsetFromCommentId
`func (o *APIUserNotification) UnsetFromCommentId()`

UnsetFromCommentId ensures that no value is present for FromCommentId, not even an explicit nil
### GetFromVoteId

`func (o *APIUserNotification) GetFromVoteId() string`

GetFromVoteId returns the FromVoteId field if non-nil, zero value otherwise.

### GetFromVoteIdOk

`func (o *APIUserNotification) GetFromVoteIdOk() (*string, bool)`

GetFromVoteIdOk returns a tuple with the FromVoteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromVoteId

`func (o *APIUserNotification) SetFromVoteId(v string)`

SetFromVoteId sets FromVoteId field to given value.

### HasFromVoteId

`func (o *APIUserNotification) HasFromVoteId() bool`

HasFromVoteId returns a boolean if a field has been set.

### SetFromVoteIdNil

`func (o *APIUserNotification) SetFromVoteIdNil(b bool)`

 SetFromVoteIdNil sets the value for FromVoteId to be an explicit nil

### UnsetFromVoteId
`func (o *APIUserNotification) UnsetFromVoteId()`

UnsetFromVoteId ensures that no value is present for FromVoteId, not even an explicit nil
### GetFromUserName

`func (o *APIUserNotification) GetFromUserName() string`

GetFromUserName returns the FromUserName field if non-nil, zero value otherwise.

### GetFromUserNameOk

`func (o *APIUserNotification) GetFromUserNameOk() (*string, bool)`

GetFromUserNameOk returns a tuple with the FromUserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUserName

`func (o *APIUserNotification) SetFromUserName(v string)`

SetFromUserName sets FromUserName field to given value.

### HasFromUserName

`func (o *APIUserNotification) HasFromUserName() bool`

HasFromUserName returns a boolean if a field has been set.

### SetFromUserNameNil

`func (o *APIUserNotification) SetFromUserNameNil(b bool)`

 SetFromUserNameNil sets the value for FromUserName to be an explicit nil

### UnsetFromUserName
`func (o *APIUserNotification) UnsetFromUserName()`

UnsetFromUserName ensures that no value is present for FromUserName, not even an explicit nil
### GetFromUserId

`func (o *APIUserNotification) GetFromUserId() string`

GetFromUserId returns the FromUserId field if non-nil, zero value otherwise.

### GetFromUserIdOk

`func (o *APIUserNotification) GetFromUserIdOk() (*string, bool)`

GetFromUserIdOk returns a tuple with the FromUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUserId

`func (o *APIUserNotification) SetFromUserId(v string)`

SetFromUserId sets FromUserId field to given value.

### HasFromUserId

`func (o *APIUserNotification) HasFromUserId() bool`

HasFromUserId returns a boolean if a field has been set.

### SetFromUserIdNil

`func (o *APIUserNotification) SetFromUserIdNil(b bool)`

 SetFromUserIdNil sets the value for FromUserId to be an explicit nil

### UnsetFromUserId
`func (o *APIUserNotification) UnsetFromUserId()`

UnsetFromUserId ensures that no value is present for FromUserId, not even an explicit nil
### GetFromUserAvatarSrc

`func (o *APIUserNotification) GetFromUserAvatarSrc() string`

GetFromUserAvatarSrc returns the FromUserAvatarSrc field if non-nil, zero value otherwise.

### GetFromUserAvatarSrcOk

`func (o *APIUserNotification) GetFromUserAvatarSrcOk() (*string, bool)`

GetFromUserAvatarSrcOk returns a tuple with the FromUserAvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUserAvatarSrc

`func (o *APIUserNotification) SetFromUserAvatarSrc(v string)`

SetFromUserAvatarSrc sets FromUserAvatarSrc field to given value.

### HasFromUserAvatarSrc

`func (o *APIUserNotification) HasFromUserAvatarSrc() bool`

HasFromUserAvatarSrc returns a boolean if a field has been set.

### SetFromUserAvatarSrcNil

`func (o *APIUserNotification) SetFromUserAvatarSrcNil(b bool)`

 SetFromUserAvatarSrcNil sets the value for FromUserAvatarSrc to be an explicit nil

### UnsetFromUserAvatarSrc
`func (o *APIUserNotification) UnsetFromUserAvatarSrc()`

UnsetFromUserAvatarSrc ensures that no value is present for FromUserAvatarSrc, not even an explicit nil
### GetOptedOut

`func (o *APIUserNotification) GetOptedOut() bool`

GetOptedOut returns the OptedOut field if non-nil, zero value otherwise.

### GetOptedOutOk

`func (o *APIUserNotification) GetOptedOutOk() (*bool, bool)`

GetOptedOutOk returns a tuple with the OptedOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptedOut

`func (o *APIUserNotification) SetOptedOut(v bool)`

SetOptedOut sets OptedOut field to given value.

### HasOptedOut

`func (o *APIUserNotification) HasOptedOut() bool`

HasOptedOut returns a boolean if a field has been set.

### SetOptedOutNil

`func (o *APIUserNotification) SetOptedOutNil(b bool)`

 SetOptedOutNil sets the value for OptedOut to be an explicit nil

### UnsetOptedOut
`func (o *APIUserNotification) UnsetOptedOut()`

UnsetOptedOut ensures that no value is present for OptedOut, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


