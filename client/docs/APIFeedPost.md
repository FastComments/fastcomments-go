# APIFeedPost

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**Title** | Pointer to **NullableString** |  | [optional] 
**FromUserId** | Pointer to **NullableString** |  | [optional] 
**FromUserDisplayName** | Pointer to **NullableString** |  | [optional] 
**FromUserAvatar** | Pointer to **NullableString** |  | [optional] 
**FromIpHash** | Pointer to **NullableString** |  | [optional] 
**Tags** | Pointer to **[]string** |  | [optional] 
**Weight** | Pointer to **NullableFloat64** |  | [optional] 
**Meta** | Pointer to **map[string]string** | Construct a type with a set of properties K of type T | [optional] 
**ContentHTML** | Pointer to **NullableString** |  | [optional] 
**Media** | Pointer to [**[]FeedPostMediaItem**](FeedPostMediaItem.md) |  | [optional] 
**Links** | Pointer to [**[]FeedPostLink**](FeedPostLink.md) |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**Reacts** | Pointer to **map[string]int32** |  | [optional] 
**CommentCount** | Pointer to **NullableInt32** |  | [optional] 

## Methods

### NewAPIFeedPost

`func NewAPIFeedPost(id string, tenantId string, ) *APIFeedPost`

NewAPIFeedPost instantiates a new APIFeedPost object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIFeedPostWithDefaults

`func NewAPIFeedPostWithDefaults() *APIFeedPost`

NewAPIFeedPostWithDefaults instantiates a new APIFeedPost object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIFeedPost) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIFeedPost) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIFeedPost) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIFeedPost) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIFeedPost) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIFeedPost) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetTitle

`func (o *APIFeedPost) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *APIFeedPost) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *APIFeedPost) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *APIFeedPost) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### SetTitleNil

`func (o *APIFeedPost) SetTitleNil(b bool)`

 SetTitleNil sets the value for Title to be an explicit nil

### UnsetTitle
`func (o *APIFeedPost) UnsetTitle()`

UnsetTitle ensures that no value is present for Title, not even an explicit nil
### GetFromUserId

`func (o *APIFeedPost) GetFromUserId() string`

GetFromUserId returns the FromUserId field if non-nil, zero value otherwise.

### GetFromUserIdOk

`func (o *APIFeedPost) GetFromUserIdOk() (*string, bool)`

GetFromUserIdOk returns a tuple with the FromUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUserId

`func (o *APIFeedPost) SetFromUserId(v string)`

SetFromUserId sets FromUserId field to given value.

### HasFromUserId

`func (o *APIFeedPost) HasFromUserId() bool`

HasFromUserId returns a boolean if a field has been set.

### SetFromUserIdNil

`func (o *APIFeedPost) SetFromUserIdNil(b bool)`

 SetFromUserIdNil sets the value for FromUserId to be an explicit nil

### UnsetFromUserId
`func (o *APIFeedPost) UnsetFromUserId()`

UnsetFromUserId ensures that no value is present for FromUserId, not even an explicit nil
### GetFromUserDisplayName

`func (o *APIFeedPost) GetFromUserDisplayName() string`

GetFromUserDisplayName returns the FromUserDisplayName field if non-nil, zero value otherwise.

### GetFromUserDisplayNameOk

`func (o *APIFeedPost) GetFromUserDisplayNameOk() (*string, bool)`

GetFromUserDisplayNameOk returns a tuple with the FromUserDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUserDisplayName

`func (o *APIFeedPost) SetFromUserDisplayName(v string)`

SetFromUserDisplayName sets FromUserDisplayName field to given value.

### HasFromUserDisplayName

`func (o *APIFeedPost) HasFromUserDisplayName() bool`

HasFromUserDisplayName returns a boolean if a field has been set.

### SetFromUserDisplayNameNil

`func (o *APIFeedPost) SetFromUserDisplayNameNil(b bool)`

 SetFromUserDisplayNameNil sets the value for FromUserDisplayName to be an explicit nil

### UnsetFromUserDisplayName
`func (o *APIFeedPost) UnsetFromUserDisplayName()`

UnsetFromUserDisplayName ensures that no value is present for FromUserDisplayName, not even an explicit nil
### GetFromUserAvatar

`func (o *APIFeedPost) GetFromUserAvatar() string`

GetFromUserAvatar returns the FromUserAvatar field if non-nil, zero value otherwise.

### GetFromUserAvatarOk

`func (o *APIFeedPost) GetFromUserAvatarOk() (*string, bool)`

GetFromUserAvatarOk returns a tuple with the FromUserAvatar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUserAvatar

`func (o *APIFeedPost) SetFromUserAvatar(v string)`

SetFromUserAvatar sets FromUserAvatar field to given value.

### HasFromUserAvatar

`func (o *APIFeedPost) HasFromUserAvatar() bool`

HasFromUserAvatar returns a boolean if a field has been set.

### SetFromUserAvatarNil

`func (o *APIFeedPost) SetFromUserAvatarNil(b bool)`

 SetFromUserAvatarNil sets the value for FromUserAvatar to be an explicit nil

### UnsetFromUserAvatar
`func (o *APIFeedPost) UnsetFromUserAvatar()`

UnsetFromUserAvatar ensures that no value is present for FromUserAvatar, not even an explicit nil
### GetFromIpHash

`func (o *APIFeedPost) GetFromIpHash() string`

GetFromIpHash returns the FromIpHash field if non-nil, zero value otherwise.

### GetFromIpHashOk

`func (o *APIFeedPost) GetFromIpHashOk() (*string, bool)`

GetFromIpHashOk returns a tuple with the FromIpHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromIpHash

`func (o *APIFeedPost) SetFromIpHash(v string)`

SetFromIpHash sets FromIpHash field to given value.

### HasFromIpHash

`func (o *APIFeedPost) HasFromIpHash() bool`

HasFromIpHash returns a boolean if a field has been set.

### SetFromIpHashNil

`func (o *APIFeedPost) SetFromIpHashNil(b bool)`

 SetFromIpHashNil sets the value for FromIpHash to be an explicit nil

### UnsetFromIpHash
`func (o *APIFeedPost) UnsetFromIpHash()`

UnsetFromIpHash ensures that no value is present for FromIpHash, not even an explicit nil
### GetTags

`func (o *APIFeedPost) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *APIFeedPost) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *APIFeedPost) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *APIFeedPost) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *APIFeedPost) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *APIFeedPost) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetWeight

`func (o *APIFeedPost) GetWeight() float64`

GetWeight returns the Weight field if non-nil, zero value otherwise.

### GetWeightOk

`func (o *APIFeedPost) GetWeightOk() (*float64, bool)`

GetWeightOk returns a tuple with the Weight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeight

`func (o *APIFeedPost) SetWeight(v float64)`

SetWeight sets Weight field to given value.

### HasWeight

`func (o *APIFeedPost) HasWeight() bool`

HasWeight returns a boolean if a field has been set.

### SetWeightNil

`func (o *APIFeedPost) SetWeightNil(b bool)`

 SetWeightNil sets the value for Weight to be an explicit nil

### UnsetWeight
`func (o *APIFeedPost) UnsetWeight()`

UnsetWeight ensures that no value is present for Weight, not even an explicit nil
### GetMeta

`func (o *APIFeedPost) GetMeta() map[string]string`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *APIFeedPost) GetMetaOk() (*map[string]string, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *APIFeedPost) SetMeta(v map[string]string)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *APIFeedPost) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### SetMetaNil

`func (o *APIFeedPost) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *APIFeedPost) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil
### GetContentHTML

`func (o *APIFeedPost) GetContentHTML() string`

GetContentHTML returns the ContentHTML field if non-nil, zero value otherwise.

### GetContentHTMLOk

`func (o *APIFeedPost) GetContentHTMLOk() (*string, bool)`

GetContentHTMLOk returns a tuple with the ContentHTML field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentHTML

`func (o *APIFeedPost) SetContentHTML(v string)`

SetContentHTML sets ContentHTML field to given value.

### HasContentHTML

`func (o *APIFeedPost) HasContentHTML() bool`

HasContentHTML returns a boolean if a field has been set.

### SetContentHTMLNil

`func (o *APIFeedPost) SetContentHTMLNil(b bool)`

 SetContentHTMLNil sets the value for ContentHTML to be an explicit nil

### UnsetContentHTML
`func (o *APIFeedPost) UnsetContentHTML()`

UnsetContentHTML ensures that no value is present for ContentHTML, not even an explicit nil
### GetMedia

`func (o *APIFeedPost) GetMedia() []FeedPostMediaItem`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *APIFeedPost) GetMediaOk() (*[]FeedPostMediaItem, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *APIFeedPost) SetMedia(v []FeedPostMediaItem)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *APIFeedPost) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### SetMediaNil

`func (o *APIFeedPost) SetMediaNil(b bool)`

 SetMediaNil sets the value for Media to be an explicit nil

### UnsetMedia
`func (o *APIFeedPost) UnsetMedia()`

UnsetMedia ensures that no value is present for Media, not even an explicit nil
### GetLinks

`func (o *APIFeedPost) GetLinks() []FeedPostLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *APIFeedPost) GetLinksOk() (*[]FeedPostLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *APIFeedPost) SetLinks(v []FeedPostLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *APIFeedPost) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *APIFeedPost) SetLinksNil(b bool)`

 SetLinksNil sets the value for Links to be an explicit nil

### UnsetLinks
`func (o *APIFeedPost) UnsetLinks()`

UnsetLinks ensures that no value is present for Links, not even an explicit nil
### GetCreatedAt

`func (o *APIFeedPost) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIFeedPost) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIFeedPost) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APIFeedPost) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APIFeedPost) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APIFeedPost) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetReacts

`func (o *APIFeedPost) GetReacts() map[string]int32`

GetReacts returns the Reacts field if non-nil, zero value otherwise.

### GetReactsOk

`func (o *APIFeedPost) GetReactsOk() (*map[string]int32, bool)`

GetReactsOk returns a tuple with the Reacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReacts

`func (o *APIFeedPost) SetReacts(v map[string]int32)`

SetReacts sets Reacts field to given value.

### HasReacts

`func (o *APIFeedPost) HasReacts() bool`

HasReacts returns a boolean if a field has been set.

### SetReactsNil

`func (o *APIFeedPost) SetReactsNil(b bool)`

 SetReactsNil sets the value for Reacts to be an explicit nil

### UnsetReacts
`func (o *APIFeedPost) UnsetReacts()`

UnsetReacts ensures that no value is present for Reacts, not even an explicit nil
### GetCommentCount

`func (o *APIFeedPost) GetCommentCount() int32`

GetCommentCount returns the CommentCount field if non-nil, zero value otherwise.

### GetCommentCountOk

`func (o *APIFeedPost) GetCommentCountOk() (*int32, bool)`

GetCommentCountOk returns a tuple with the CommentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentCount

`func (o *APIFeedPost) SetCommentCount(v int32)`

SetCommentCount sets CommentCount field to given value.

### HasCommentCount

`func (o *APIFeedPost) HasCommentCount() bool`

HasCommentCount returns a boolean if a field has been set.

### SetCommentCountNil

`func (o *APIFeedPost) SetCommentCountNil(b bool)`

 SetCommentCountNil sets the value for CommentCount to be an explicit nil

### UnsetCommentCount
`func (o *APIFeedPost) UnsetCommentCount()`

UnsetCommentCount ensures that no value is present for CommentCount, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


