# APIPendingWebhookEventComment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **NullableString** |  | [optional] 
**TenantId** | Pointer to **NullableString** |  | [optional] 
**UrlId** | Pointer to **NullableString** |  | [optional] 
**Url** | Pointer to **NullableString** |  | [optional] 
**PageTitle** | Pointer to **NullableString** |  | [optional] 
**UserId** | Pointer to **NullableString** |  | [optional] 
**AnonUserId** | Pointer to **NullableString** |  | [optional] 
**CommenterEmail** | Pointer to **NullableString** |  | [optional] 
**CommenterName** | Pointer to **NullableString** |  | [optional] 
**CommenterLink** | Pointer to **NullableString** |  | [optional] 
**Comment** | Pointer to **NullableString** |  | [optional] 
**CommentHTML** | Pointer to **NullableString** |  | [optional] 
**ParentId** | Pointer to **NullableString** |  | [optional] 
**Date** | Pointer to **NullableTime** |  | [optional] 
**ExpireAt** | Pointer to **NullableTime** |  | [optional] 
**Votes** | Pointer to **NullableInt32** |  | [optional] 
**VotesUp** | Pointer to **NullableInt32** |  | [optional] 
**VotesDown** | Pointer to **NullableInt32** |  | [optional] 
**FlagCount** | Pointer to **NullableInt32** |  | [optional] 
**Rating** | Pointer to **NullableFloat64** |  | [optional] 
**Verified** | Pointer to **NullableBool** |  | [optional] 
**Reviewed** | Pointer to **NullableBool** |  | [optional] 
**Approved** | Pointer to **NullableBool** |  | [optional] 
**Imported** | Pointer to **NullableBool** |  | [optional] 
**IsSpam** | Pointer to **NullableBool** |  | [optional] 
**IsDeleted** | Pointer to **NullableBool** |  | [optional] 
**IsDeletedUser** | Pointer to **NullableBool** |  | [optional] 
**IsByAdmin** | Pointer to **NullableBool** |  | [optional] 
**IsByModerator** | Pointer to **NullableBool** |  | [optional] 
**IsPinned** | Pointer to **NullableBool** |  | [optional] 
**IsLocked** | Pointer to **NullableBool** |  | [optional] 
**HasImages** | Pointer to **NullableBool** |  | [optional] 
**HasLinks** | Pointer to **NullableBool** |  | [optional] 
**HasCode** | Pointer to **NullableBool** |  | [optional] 
**Locale** | Pointer to **NullableString** |  | [optional] 
**ExternalId** | Pointer to **NullableString** |  | [optional] 
**ExternalParentId** | Pointer to **NullableString** |  | [optional] 
**AvatarSrc** | Pointer to **NullableString** |  | [optional] 
**DisplayLabel** | Pointer to **NullableString** |  | [optional] 
**Domain** | Pointer to **NullableString** |  | [optional] 
**Mentions** | Pointer to [**[]CommentUserMentionInfo**](CommentUserMentionInfo.md) |  | [optional] 
**HashTags** | Pointer to [**[]CommentUserHashTagInfo**](CommentUserHashTagInfo.md) |  | [optional] 
**Badges** | Pointer to [**[]CommentUserBadgeInfo**](CommentUserBadgeInfo.md) |  | [optional] 
**ModerationGroupIds** | Pointer to **[]string** |  | [optional] 
**FeedbackIds** | Pointer to **[]string** |  | [optional] 
**Poll** | Pointer to **map[string]interface{}** |  | [optional] 
**Meta** | Pointer to **map[string]interface{}** | Construct a type with a set of properties K of type T | [optional] 

## Methods

### NewAPIPendingWebhookEventComment

`func NewAPIPendingWebhookEventComment() *APIPendingWebhookEventComment`

NewAPIPendingWebhookEventComment instantiates a new APIPendingWebhookEventComment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIPendingWebhookEventCommentWithDefaults

`func NewAPIPendingWebhookEventCommentWithDefaults() *APIPendingWebhookEventComment`

NewAPIPendingWebhookEventCommentWithDefaults instantiates a new APIPendingWebhookEventComment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIPendingWebhookEventComment) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIPendingWebhookEventComment) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIPendingWebhookEventComment) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *APIPendingWebhookEventComment) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *APIPendingWebhookEventComment) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *APIPendingWebhookEventComment) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetTenantId

`func (o *APIPendingWebhookEventComment) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIPendingWebhookEventComment) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIPendingWebhookEventComment) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *APIPendingWebhookEventComment) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.

### SetTenantIdNil

`func (o *APIPendingWebhookEventComment) SetTenantIdNil(b bool)`

 SetTenantIdNil sets the value for TenantId to be an explicit nil

### UnsetTenantId
`func (o *APIPendingWebhookEventComment) UnsetTenantId()`

UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil
### GetUrlId

`func (o *APIPendingWebhookEventComment) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *APIPendingWebhookEventComment) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *APIPendingWebhookEventComment) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *APIPendingWebhookEventComment) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### SetUrlIdNil

`func (o *APIPendingWebhookEventComment) SetUrlIdNil(b bool)`

 SetUrlIdNil sets the value for UrlId to be an explicit nil

### UnsetUrlId
`func (o *APIPendingWebhookEventComment) UnsetUrlId()`

UnsetUrlId ensures that no value is present for UrlId, not even an explicit nil
### GetUrl

`func (o *APIPendingWebhookEventComment) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *APIPendingWebhookEventComment) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *APIPendingWebhookEventComment) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *APIPendingWebhookEventComment) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *APIPendingWebhookEventComment) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *APIPendingWebhookEventComment) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetPageTitle

`func (o *APIPendingWebhookEventComment) GetPageTitle() string`

GetPageTitle returns the PageTitle field if non-nil, zero value otherwise.

### GetPageTitleOk

`func (o *APIPendingWebhookEventComment) GetPageTitleOk() (*string, bool)`

GetPageTitleOk returns a tuple with the PageTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTitle

`func (o *APIPendingWebhookEventComment) SetPageTitle(v string)`

SetPageTitle sets PageTitle field to given value.

### HasPageTitle

`func (o *APIPendingWebhookEventComment) HasPageTitle() bool`

HasPageTitle returns a boolean if a field has been set.

### SetPageTitleNil

`func (o *APIPendingWebhookEventComment) SetPageTitleNil(b bool)`

 SetPageTitleNil sets the value for PageTitle to be an explicit nil

### UnsetPageTitle
`func (o *APIPendingWebhookEventComment) UnsetPageTitle()`

UnsetPageTitle ensures that no value is present for PageTitle, not even an explicit nil
### GetUserId

`func (o *APIPendingWebhookEventComment) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIPendingWebhookEventComment) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIPendingWebhookEventComment) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *APIPendingWebhookEventComment) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *APIPendingWebhookEventComment) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *APIPendingWebhookEventComment) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetAnonUserId

`func (o *APIPendingWebhookEventComment) GetAnonUserId() string`

GetAnonUserId returns the AnonUserId field if non-nil, zero value otherwise.

### GetAnonUserIdOk

`func (o *APIPendingWebhookEventComment) GetAnonUserIdOk() (*string, bool)`

GetAnonUserIdOk returns a tuple with the AnonUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonUserId

`func (o *APIPendingWebhookEventComment) SetAnonUserId(v string)`

SetAnonUserId sets AnonUserId field to given value.

### HasAnonUserId

`func (o *APIPendingWebhookEventComment) HasAnonUserId() bool`

HasAnonUserId returns a boolean if a field has been set.

### SetAnonUserIdNil

`func (o *APIPendingWebhookEventComment) SetAnonUserIdNil(b bool)`

 SetAnonUserIdNil sets the value for AnonUserId to be an explicit nil

### UnsetAnonUserId
`func (o *APIPendingWebhookEventComment) UnsetAnonUserId()`

UnsetAnonUserId ensures that no value is present for AnonUserId, not even an explicit nil
### GetCommenterEmail

`func (o *APIPendingWebhookEventComment) GetCommenterEmail() string`

GetCommenterEmail returns the CommenterEmail field if non-nil, zero value otherwise.

### GetCommenterEmailOk

`func (o *APIPendingWebhookEventComment) GetCommenterEmailOk() (*string, bool)`

GetCommenterEmailOk returns a tuple with the CommenterEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterEmail

`func (o *APIPendingWebhookEventComment) SetCommenterEmail(v string)`

SetCommenterEmail sets CommenterEmail field to given value.

### HasCommenterEmail

`func (o *APIPendingWebhookEventComment) HasCommenterEmail() bool`

HasCommenterEmail returns a boolean if a field has been set.

### SetCommenterEmailNil

`func (o *APIPendingWebhookEventComment) SetCommenterEmailNil(b bool)`

 SetCommenterEmailNil sets the value for CommenterEmail to be an explicit nil

### UnsetCommenterEmail
`func (o *APIPendingWebhookEventComment) UnsetCommenterEmail()`

UnsetCommenterEmail ensures that no value is present for CommenterEmail, not even an explicit nil
### GetCommenterName

`func (o *APIPendingWebhookEventComment) GetCommenterName() string`

GetCommenterName returns the CommenterName field if non-nil, zero value otherwise.

### GetCommenterNameOk

`func (o *APIPendingWebhookEventComment) GetCommenterNameOk() (*string, bool)`

GetCommenterNameOk returns a tuple with the CommenterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterName

`func (o *APIPendingWebhookEventComment) SetCommenterName(v string)`

SetCommenterName sets CommenterName field to given value.

### HasCommenterName

`func (o *APIPendingWebhookEventComment) HasCommenterName() bool`

HasCommenterName returns a boolean if a field has been set.

### SetCommenterNameNil

`func (o *APIPendingWebhookEventComment) SetCommenterNameNil(b bool)`

 SetCommenterNameNil sets the value for CommenterName to be an explicit nil

### UnsetCommenterName
`func (o *APIPendingWebhookEventComment) UnsetCommenterName()`

UnsetCommenterName ensures that no value is present for CommenterName, not even an explicit nil
### GetCommenterLink

`func (o *APIPendingWebhookEventComment) GetCommenterLink() string`

GetCommenterLink returns the CommenterLink field if non-nil, zero value otherwise.

### GetCommenterLinkOk

`func (o *APIPendingWebhookEventComment) GetCommenterLinkOk() (*string, bool)`

GetCommenterLinkOk returns a tuple with the CommenterLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterLink

`func (o *APIPendingWebhookEventComment) SetCommenterLink(v string)`

SetCommenterLink sets CommenterLink field to given value.

### HasCommenterLink

`func (o *APIPendingWebhookEventComment) HasCommenterLink() bool`

HasCommenterLink returns a boolean if a field has been set.

### SetCommenterLinkNil

`func (o *APIPendingWebhookEventComment) SetCommenterLinkNil(b bool)`

 SetCommenterLinkNil sets the value for CommenterLink to be an explicit nil

### UnsetCommenterLink
`func (o *APIPendingWebhookEventComment) UnsetCommenterLink()`

UnsetCommenterLink ensures that no value is present for CommenterLink, not even an explicit nil
### GetComment

`func (o *APIPendingWebhookEventComment) GetComment() string`

GetComment returns the Comment field if non-nil, zero value otherwise.

### GetCommentOk

`func (o *APIPendingWebhookEventComment) GetCommentOk() (*string, bool)`

GetCommentOk returns a tuple with the Comment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComment

`func (o *APIPendingWebhookEventComment) SetComment(v string)`

SetComment sets Comment field to given value.

### HasComment

`func (o *APIPendingWebhookEventComment) HasComment() bool`

HasComment returns a boolean if a field has been set.

### SetCommentNil

`func (o *APIPendingWebhookEventComment) SetCommentNil(b bool)`

 SetCommentNil sets the value for Comment to be an explicit nil

### UnsetComment
`func (o *APIPendingWebhookEventComment) UnsetComment()`

UnsetComment ensures that no value is present for Comment, not even an explicit nil
### GetCommentHTML

`func (o *APIPendingWebhookEventComment) GetCommentHTML() string`

GetCommentHTML returns the CommentHTML field if non-nil, zero value otherwise.

### GetCommentHTMLOk

`func (o *APIPendingWebhookEventComment) GetCommentHTMLOk() (*string, bool)`

GetCommentHTMLOk returns a tuple with the CommentHTML field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentHTML

`func (o *APIPendingWebhookEventComment) SetCommentHTML(v string)`

SetCommentHTML sets CommentHTML field to given value.

### HasCommentHTML

`func (o *APIPendingWebhookEventComment) HasCommentHTML() bool`

HasCommentHTML returns a boolean if a field has been set.

### SetCommentHTMLNil

`func (o *APIPendingWebhookEventComment) SetCommentHTMLNil(b bool)`

 SetCommentHTMLNil sets the value for CommentHTML to be an explicit nil

### UnsetCommentHTML
`func (o *APIPendingWebhookEventComment) UnsetCommentHTML()`

UnsetCommentHTML ensures that no value is present for CommentHTML, not even an explicit nil
### GetParentId

`func (o *APIPendingWebhookEventComment) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *APIPendingWebhookEventComment) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *APIPendingWebhookEventComment) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *APIPendingWebhookEventComment) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### SetParentIdNil

`func (o *APIPendingWebhookEventComment) SetParentIdNil(b bool)`

 SetParentIdNil sets the value for ParentId to be an explicit nil

### UnsetParentId
`func (o *APIPendingWebhookEventComment) UnsetParentId()`

UnsetParentId ensures that no value is present for ParentId, not even an explicit nil
### GetDate

`func (o *APIPendingWebhookEventComment) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *APIPendingWebhookEventComment) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *APIPendingWebhookEventComment) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *APIPendingWebhookEventComment) HasDate() bool`

HasDate returns a boolean if a field has been set.

### SetDateNil

`func (o *APIPendingWebhookEventComment) SetDateNil(b bool)`

 SetDateNil sets the value for Date to be an explicit nil

### UnsetDate
`func (o *APIPendingWebhookEventComment) UnsetDate()`

UnsetDate ensures that no value is present for Date, not even an explicit nil
### GetExpireAt

`func (o *APIPendingWebhookEventComment) GetExpireAt() time.Time`

GetExpireAt returns the ExpireAt field if non-nil, zero value otherwise.

### GetExpireAtOk

`func (o *APIPendingWebhookEventComment) GetExpireAtOk() (*time.Time, bool)`

GetExpireAtOk returns a tuple with the ExpireAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireAt

`func (o *APIPendingWebhookEventComment) SetExpireAt(v time.Time)`

SetExpireAt sets ExpireAt field to given value.

### HasExpireAt

`func (o *APIPendingWebhookEventComment) HasExpireAt() bool`

HasExpireAt returns a boolean if a field has been set.

### SetExpireAtNil

`func (o *APIPendingWebhookEventComment) SetExpireAtNil(b bool)`

 SetExpireAtNil sets the value for ExpireAt to be an explicit nil

### UnsetExpireAt
`func (o *APIPendingWebhookEventComment) UnsetExpireAt()`

UnsetExpireAt ensures that no value is present for ExpireAt, not even an explicit nil
### GetVotes

`func (o *APIPendingWebhookEventComment) GetVotes() int32`

GetVotes returns the Votes field if non-nil, zero value otherwise.

### GetVotesOk

`func (o *APIPendingWebhookEventComment) GetVotesOk() (*int32, bool)`

GetVotesOk returns a tuple with the Votes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotes

`func (o *APIPendingWebhookEventComment) SetVotes(v int32)`

SetVotes sets Votes field to given value.

### HasVotes

`func (o *APIPendingWebhookEventComment) HasVotes() bool`

HasVotes returns a boolean if a field has been set.

### SetVotesNil

`func (o *APIPendingWebhookEventComment) SetVotesNil(b bool)`

 SetVotesNil sets the value for Votes to be an explicit nil

### UnsetVotes
`func (o *APIPendingWebhookEventComment) UnsetVotes()`

UnsetVotes ensures that no value is present for Votes, not even an explicit nil
### GetVotesUp

`func (o *APIPendingWebhookEventComment) GetVotesUp() int32`

GetVotesUp returns the VotesUp field if non-nil, zero value otherwise.

### GetVotesUpOk

`func (o *APIPendingWebhookEventComment) GetVotesUpOk() (*int32, bool)`

GetVotesUpOk returns a tuple with the VotesUp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotesUp

`func (o *APIPendingWebhookEventComment) SetVotesUp(v int32)`

SetVotesUp sets VotesUp field to given value.

### HasVotesUp

`func (o *APIPendingWebhookEventComment) HasVotesUp() bool`

HasVotesUp returns a boolean if a field has been set.

### SetVotesUpNil

`func (o *APIPendingWebhookEventComment) SetVotesUpNil(b bool)`

 SetVotesUpNil sets the value for VotesUp to be an explicit nil

### UnsetVotesUp
`func (o *APIPendingWebhookEventComment) UnsetVotesUp()`

UnsetVotesUp ensures that no value is present for VotesUp, not even an explicit nil
### GetVotesDown

`func (o *APIPendingWebhookEventComment) GetVotesDown() int32`

GetVotesDown returns the VotesDown field if non-nil, zero value otherwise.

### GetVotesDownOk

`func (o *APIPendingWebhookEventComment) GetVotesDownOk() (*int32, bool)`

GetVotesDownOk returns a tuple with the VotesDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotesDown

`func (o *APIPendingWebhookEventComment) SetVotesDown(v int32)`

SetVotesDown sets VotesDown field to given value.

### HasVotesDown

`func (o *APIPendingWebhookEventComment) HasVotesDown() bool`

HasVotesDown returns a boolean if a field has been set.

### SetVotesDownNil

`func (o *APIPendingWebhookEventComment) SetVotesDownNil(b bool)`

 SetVotesDownNil sets the value for VotesDown to be an explicit nil

### UnsetVotesDown
`func (o *APIPendingWebhookEventComment) UnsetVotesDown()`

UnsetVotesDown ensures that no value is present for VotesDown, not even an explicit nil
### GetFlagCount

`func (o *APIPendingWebhookEventComment) GetFlagCount() int32`

GetFlagCount returns the FlagCount field if non-nil, zero value otherwise.

### GetFlagCountOk

`func (o *APIPendingWebhookEventComment) GetFlagCountOk() (*int32, bool)`

GetFlagCountOk returns a tuple with the FlagCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagCount

`func (o *APIPendingWebhookEventComment) SetFlagCount(v int32)`

SetFlagCount sets FlagCount field to given value.

### HasFlagCount

`func (o *APIPendingWebhookEventComment) HasFlagCount() bool`

HasFlagCount returns a boolean if a field has been set.

### SetFlagCountNil

`func (o *APIPendingWebhookEventComment) SetFlagCountNil(b bool)`

 SetFlagCountNil sets the value for FlagCount to be an explicit nil

### UnsetFlagCount
`func (o *APIPendingWebhookEventComment) UnsetFlagCount()`

UnsetFlagCount ensures that no value is present for FlagCount, not even an explicit nil
### GetRating

`func (o *APIPendingWebhookEventComment) GetRating() float64`

GetRating returns the Rating field if non-nil, zero value otherwise.

### GetRatingOk

`func (o *APIPendingWebhookEventComment) GetRatingOk() (*float64, bool)`

GetRatingOk returns a tuple with the Rating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRating

`func (o *APIPendingWebhookEventComment) SetRating(v float64)`

SetRating sets Rating field to given value.

### HasRating

`func (o *APIPendingWebhookEventComment) HasRating() bool`

HasRating returns a boolean if a field has been set.

### SetRatingNil

`func (o *APIPendingWebhookEventComment) SetRatingNil(b bool)`

 SetRatingNil sets the value for Rating to be an explicit nil

### UnsetRating
`func (o *APIPendingWebhookEventComment) UnsetRating()`

UnsetRating ensures that no value is present for Rating, not even an explicit nil
### GetVerified

`func (o *APIPendingWebhookEventComment) GetVerified() bool`

GetVerified returns the Verified field if non-nil, zero value otherwise.

### GetVerifiedOk

`func (o *APIPendingWebhookEventComment) GetVerifiedOk() (*bool, bool)`

GetVerifiedOk returns a tuple with the Verified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerified

`func (o *APIPendingWebhookEventComment) SetVerified(v bool)`

SetVerified sets Verified field to given value.

### HasVerified

`func (o *APIPendingWebhookEventComment) HasVerified() bool`

HasVerified returns a boolean if a field has been set.

### SetVerifiedNil

`func (o *APIPendingWebhookEventComment) SetVerifiedNil(b bool)`

 SetVerifiedNil sets the value for Verified to be an explicit nil

### UnsetVerified
`func (o *APIPendingWebhookEventComment) UnsetVerified()`

UnsetVerified ensures that no value is present for Verified, not even an explicit nil
### GetReviewed

`func (o *APIPendingWebhookEventComment) GetReviewed() bool`

GetReviewed returns the Reviewed field if non-nil, zero value otherwise.

### GetReviewedOk

`func (o *APIPendingWebhookEventComment) GetReviewedOk() (*bool, bool)`

GetReviewedOk returns a tuple with the Reviewed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReviewed

`func (o *APIPendingWebhookEventComment) SetReviewed(v bool)`

SetReviewed sets Reviewed field to given value.

### HasReviewed

`func (o *APIPendingWebhookEventComment) HasReviewed() bool`

HasReviewed returns a boolean if a field has been set.

### SetReviewedNil

`func (o *APIPendingWebhookEventComment) SetReviewedNil(b bool)`

 SetReviewedNil sets the value for Reviewed to be an explicit nil

### UnsetReviewed
`func (o *APIPendingWebhookEventComment) UnsetReviewed()`

UnsetReviewed ensures that no value is present for Reviewed, not even an explicit nil
### GetApproved

`func (o *APIPendingWebhookEventComment) GetApproved() bool`

GetApproved returns the Approved field if non-nil, zero value otherwise.

### GetApprovedOk

`func (o *APIPendingWebhookEventComment) GetApprovedOk() (*bool, bool)`

GetApprovedOk returns a tuple with the Approved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApproved

`func (o *APIPendingWebhookEventComment) SetApproved(v bool)`

SetApproved sets Approved field to given value.

### HasApproved

`func (o *APIPendingWebhookEventComment) HasApproved() bool`

HasApproved returns a boolean if a field has been set.

### SetApprovedNil

`func (o *APIPendingWebhookEventComment) SetApprovedNil(b bool)`

 SetApprovedNil sets the value for Approved to be an explicit nil

### UnsetApproved
`func (o *APIPendingWebhookEventComment) UnsetApproved()`

UnsetApproved ensures that no value is present for Approved, not even an explicit nil
### GetImported

`func (o *APIPendingWebhookEventComment) GetImported() bool`

GetImported returns the Imported field if non-nil, zero value otherwise.

### GetImportedOk

`func (o *APIPendingWebhookEventComment) GetImportedOk() (*bool, bool)`

GetImportedOk returns a tuple with the Imported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImported

`func (o *APIPendingWebhookEventComment) SetImported(v bool)`

SetImported sets Imported field to given value.

### HasImported

`func (o *APIPendingWebhookEventComment) HasImported() bool`

HasImported returns a boolean if a field has been set.

### SetImportedNil

`func (o *APIPendingWebhookEventComment) SetImportedNil(b bool)`

 SetImportedNil sets the value for Imported to be an explicit nil

### UnsetImported
`func (o *APIPendingWebhookEventComment) UnsetImported()`

UnsetImported ensures that no value is present for Imported, not even an explicit nil
### GetIsSpam

`func (o *APIPendingWebhookEventComment) GetIsSpam() bool`

GetIsSpam returns the IsSpam field if non-nil, zero value otherwise.

### GetIsSpamOk

`func (o *APIPendingWebhookEventComment) GetIsSpamOk() (*bool, bool)`

GetIsSpamOk returns a tuple with the IsSpam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSpam

`func (o *APIPendingWebhookEventComment) SetIsSpam(v bool)`

SetIsSpam sets IsSpam field to given value.

### HasIsSpam

`func (o *APIPendingWebhookEventComment) HasIsSpam() bool`

HasIsSpam returns a boolean if a field has been set.

### SetIsSpamNil

`func (o *APIPendingWebhookEventComment) SetIsSpamNil(b bool)`

 SetIsSpamNil sets the value for IsSpam to be an explicit nil

### UnsetIsSpam
`func (o *APIPendingWebhookEventComment) UnsetIsSpam()`

UnsetIsSpam ensures that no value is present for IsSpam, not even an explicit nil
### GetIsDeleted

`func (o *APIPendingWebhookEventComment) GetIsDeleted() bool`

GetIsDeleted returns the IsDeleted field if non-nil, zero value otherwise.

### GetIsDeletedOk

`func (o *APIPendingWebhookEventComment) GetIsDeletedOk() (*bool, bool)`

GetIsDeletedOk returns a tuple with the IsDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeleted

`func (o *APIPendingWebhookEventComment) SetIsDeleted(v bool)`

SetIsDeleted sets IsDeleted field to given value.

### HasIsDeleted

`func (o *APIPendingWebhookEventComment) HasIsDeleted() bool`

HasIsDeleted returns a boolean if a field has been set.

### SetIsDeletedNil

`func (o *APIPendingWebhookEventComment) SetIsDeletedNil(b bool)`

 SetIsDeletedNil sets the value for IsDeleted to be an explicit nil

### UnsetIsDeleted
`func (o *APIPendingWebhookEventComment) UnsetIsDeleted()`

UnsetIsDeleted ensures that no value is present for IsDeleted, not even an explicit nil
### GetIsDeletedUser

`func (o *APIPendingWebhookEventComment) GetIsDeletedUser() bool`

GetIsDeletedUser returns the IsDeletedUser field if non-nil, zero value otherwise.

### GetIsDeletedUserOk

`func (o *APIPendingWebhookEventComment) GetIsDeletedUserOk() (*bool, bool)`

GetIsDeletedUserOk returns a tuple with the IsDeletedUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeletedUser

`func (o *APIPendingWebhookEventComment) SetIsDeletedUser(v bool)`

SetIsDeletedUser sets IsDeletedUser field to given value.

### HasIsDeletedUser

`func (o *APIPendingWebhookEventComment) HasIsDeletedUser() bool`

HasIsDeletedUser returns a boolean if a field has been set.

### SetIsDeletedUserNil

`func (o *APIPendingWebhookEventComment) SetIsDeletedUserNil(b bool)`

 SetIsDeletedUserNil sets the value for IsDeletedUser to be an explicit nil

### UnsetIsDeletedUser
`func (o *APIPendingWebhookEventComment) UnsetIsDeletedUser()`

UnsetIsDeletedUser ensures that no value is present for IsDeletedUser, not even an explicit nil
### GetIsByAdmin

`func (o *APIPendingWebhookEventComment) GetIsByAdmin() bool`

GetIsByAdmin returns the IsByAdmin field if non-nil, zero value otherwise.

### GetIsByAdminOk

`func (o *APIPendingWebhookEventComment) GetIsByAdminOk() (*bool, bool)`

GetIsByAdminOk returns a tuple with the IsByAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsByAdmin

`func (o *APIPendingWebhookEventComment) SetIsByAdmin(v bool)`

SetIsByAdmin sets IsByAdmin field to given value.

### HasIsByAdmin

`func (o *APIPendingWebhookEventComment) HasIsByAdmin() bool`

HasIsByAdmin returns a boolean if a field has been set.

### SetIsByAdminNil

`func (o *APIPendingWebhookEventComment) SetIsByAdminNil(b bool)`

 SetIsByAdminNil sets the value for IsByAdmin to be an explicit nil

### UnsetIsByAdmin
`func (o *APIPendingWebhookEventComment) UnsetIsByAdmin()`

UnsetIsByAdmin ensures that no value is present for IsByAdmin, not even an explicit nil
### GetIsByModerator

`func (o *APIPendingWebhookEventComment) GetIsByModerator() bool`

GetIsByModerator returns the IsByModerator field if non-nil, zero value otherwise.

### GetIsByModeratorOk

`func (o *APIPendingWebhookEventComment) GetIsByModeratorOk() (*bool, bool)`

GetIsByModeratorOk returns a tuple with the IsByModerator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsByModerator

`func (o *APIPendingWebhookEventComment) SetIsByModerator(v bool)`

SetIsByModerator sets IsByModerator field to given value.

### HasIsByModerator

`func (o *APIPendingWebhookEventComment) HasIsByModerator() bool`

HasIsByModerator returns a boolean if a field has been set.

### SetIsByModeratorNil

`func (o *APIPendingWebhookEventComment) SetIsByModeratorNil(b bool)`

 SetIsByModeratorNil sets the value for IsByModerator to be an explicit nil

### UnsetIsByModerator
`func (o *APIPendingWebhookEventComment) UnsetIsByModerator()`

UnsetIsByModerator ensures that no value is present for IsByModerator, not even an explicit nil
### GetIsPinned

`func (o *APIPendingWebhookEventComment) GetIsPinned() bool`

GetIsPinned returns the IsPinned field if non-nil, zero value otherwise.

### GetIsPinnedOk

`func (o *APIPendingWebhookEventComment) GetIsPinnedOk() (*bool, bool)`

GetIsPinnedOk returns a tuple with the IsPinned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPinned

`func (o *APIPendingWebhookEventComment) SetIsPinned(v bool)`

SetIsPinned sets IsPinned field to given value.

### HasIsPinned

`func (o *APIPendingWebhookEventComment) HasIsPinned() bool`

HasIsPinned returns a boolean if a field has been set.

### SetIsPinnedNil

`func (o *APIPendingWebhookEventComment) SetIsPinnedNil(b bool)`

 SetIsPinnedNil sets the value for IsPinned to be an explicit nil

### UnsetIsPinned
`func (o *APIPendingWebhookEventComment) UnsetIsPinned()`

UnsetIsPinned ensures that no value is present for IsPinned, not even an explicit nil
### GetIsLocked

`func (o *APIPendingWebhookEventComment) GetIsLocked() bool`

GetIsLocked returns the IsLocked field if non-nil, zero value otherwise.

### GetIsLockedOk

`func (o *APIPendingWebhookEventComment) GetIsLockedOk() (*bool, bool)`

GetIsLockedOk returns a tuple with the IsLocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsLocked

`func (o *APIPendingWebhookEventComment) SetIsLocked(v bool)`

SetIsLocked sets IsLocked field to given value.

### HasIsLocked

`func (o *APIPendingWebhookEventComment) HasIsLocked() bool`

HasIsLocked returns a boolean if a field has been set.

### SetIsLockedNil

`func (o *APIPendingWebhookEventComment) SetIsLockedNil(b bool)`

 SetIsLockedNil sets the value for IsLocked to be an explicit nil

### UnsetIsLocked
`func (o *APIPendingWebhookEventComment) UnsetIsLocked()`

UnsetIsLocked ensures that no value is present for IsLocked, not even an explicit nil
### GetHasImages

`func (o *APIPendingWebhookEventComment) GetHasImages() bool`

GetHasImages returns the HasImages field if non-nil, zero value otherwise.

### GetHasImagesOk

`func (o *APIPendingWebhookEventComment) GetHasImagesOk() (*bool, bool)`

GetHasImagesOk returns a tuple with the HasImages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasImages

`func (o *APIPendingWebhookEventComment) SetHasImages(v bool)`

SetHasImages sets HasImages field to given value.

### HasHasImages

`func (o *APIPendingWebhookEventComment) HasHasImages() bool`

HasHasImages returns a boolean if a field has been set.

### SetHasImagesNil

`func (o *APIPendingWebhookEventComment) SetHasImagesNil(b bool)`

 SetHasImagesNil sets the value for HasImages to be an explicit nil

### UnsetHasImages
`func (o *APIPendingWebhookEventComment) UnsetHasImages()`

UnsetHasImages ensures that no value is present for HasImages, not even an explicit nil
### GetHasLinks

`func (o *APIPendingWebhookEventComment) GetHasLinks() bool`

GetHasLinks returns the HasLinks field if non-nil, zero value otherwise.

### GetHasLinksOk

`func (o *APIPendingWebhookEventComment) GetHasLinksOk() (*bool, bool)`

GetHasLinksOk returns a tuple with the HasLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasLinks

`func (o *APIPendingWebhookEventComment) SetHasLinks(v bool)`

SetHasLinks sets HasLinks field to given value.

### HasHasLinks

`func (o *APIPendingWebhookEventComment) HasHasLinks() bool`

HasHasLinks returns a boolean if a field has been set.

### SetHasLinksNil

`func (o *APIPendingWebhookEventComment) SetHasLinksNil(b bool)`

 SetHasLinksNil sets the value for HasLinks to be an explicit nil

### UnsetHasLinks
`func (o *APIPendingWebhookEventComment) UnsetHasLinks()`

UnsetHasLinks ensures that no value is present for HasLinks, not even an explicit nil
### GetHasCode

`func (o *APIPendingWebhookEventComment) GetHasCode() bool`

GetHasCode returns the HasCode field if non-nil, zero value otherwise.

### GetHasCodeOk

`func (o *APIPendingWebhookEventComment) GetHasCodeOk() (*bool, bool)`

GetHasCodeOk returns a tuple with the HasCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasCode

`func (o *APIPendingWebhookEventComment) SetHasCode(v bool)`

SetHasCode sets HasCode field to given value.

### HasHasCode

`func (o *APIPendingWebhookEventComment) HasHasCode() bool`

HasHasCode returns a boolean if a field has been set.

### SetHasCodeNil

`func (o *APIPendingWebhookEventComment) SetHasCodeNil(b bool)`

 SetHasCodeNil sets the value for HasCode to be an explicit nil

### UnsetHasCode
`func (o *APIPendingWebhookEventComment) UnsetHasCode()`

UnsetHasCode ensures that no value is present for HasCode, not even an explicit nil
### GetLocale

`func (o *APIPendingWebhookEventComment) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *APIPendingWebhookEventComment) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *APIPendingWebhookEventComment) SetLocale(v string)`

SetLocale sets Locale field to given value.

### HasLocale

`func (o *APIPendingWebhookEventComment) HasLocale() bool`

HasLocale returns a boolean if a field has been set.

### SetLocaleNil

`func (o *APIPendingWebhookEventComment) SetLocaleNil(b bool)`

 SetLocaleNil sets the value for Locale to be an explicit nil

### UnsetLocale
`func (o *APIPendingWebhookEventComment) UnsetLocale()`

UnsetLocale ensures that no value is present for Locale, not even an explicit nil
### GetExternalId

`func (o *APIPendingWebhookEventComment) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *APIPendingWebhookEventComment) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *APIPendingWebhookEventComment) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *APIPendingWebhookEventComment) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### SetExternalIdNil

`func (o *APIPendingWebhookEventComment) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *APIPendingWebhookEventComment) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
### GetExternalParentId

`func (o *APIPendingWebhookEventComment) GetExternalParentId() string`

GetExternalParentId returns the ExternalParentId field if non-nil, zero value otherwise.

### GetExternalParentIdOk

`func (o *APIPendingWebhookEventComment) GetExternalParentIdOk() (*string, bool)`

GetExternalParentIdOk returns a tuple with the ExternalParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalParentId

`func (o *APIPendingWebhookEventComment) SetExternalParentId(v string)`

SetExternalParentId sets ExternalParentId field to given value.

### HasExternalParentId

`func (o *APIPendingWebhookEventComment) HasExternalParentId() bool`

HasExternalParentId returns a boolean if a field has been set.

### SetExternalParentIdNil

`func (o *APIPendingWebhookEventComment) SetExternalParentIdNil(b bool)`

 SetExternalParentIdNil sets the value for ExternalParentId to be an explicit nil

### UnsetExternalParentId
`func (o *APIPendingWebhookEventComment) UnsetExternalParentId()`

UnsetExternalParentId ensures that no value is present for ExternalParentId, not even an explicit nil
### GetAvatarSrc

`func (o *APIPendingWebhookEventComment) GetAvatarSrc() string`

GetAvatarSrc returns the AvatarSrc field if non-nil, zero value otherwise.

### GetAvatarSrcOk

`func (o *APIPendingWebhookEventComment) GetAvatarSrcOk() (*string, bool)`

GetAvatarSrcOk returns a tuple with the AvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarSrc

`func (o *APIPendingWebhookEventComment) SetAvatarSrc(v string)`

SetAvatarSrc sets AvatarSrc field to given value.

### HasAvatarSrc

`func (o *APIPendingWebhookEventComment) HasAvatarSrc() bool`

HasAvatarSrc returns a boolean if a field has been set.

### SetAvatarSrcNil

`func (o *APIPendingWebhookEventComment) SetAvatarSrcNil(b bool)`

 SetAvatarSrcNil sets the value for AvatarSrc to be an explicit nil

### UnsetAvatarSrc
`func (o *APIPendingWebhookEventComment) UnsetAvatarSrc()`

UnsetAvatarSrc ensures that no value is present for AvatarSrc, not even an explicit nil
### GetDisplayLabel

`func (o *APIPendingWebhookEventComment) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *APIPendingWebhookEventComment) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *APIPendingWebhookEventComment) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.

### HasDisplayLabel

`func (o *APIPendingWebhookEventComment) HasDisplayLabel() bool`

HasDisplayLabel returns a boolean if a field has been set.

### SetDisplayLabelNil

`func (o *APIPendingWebhookEventComment) SetDisplayLabelNil(b bool)`

 SetDisplayLabelNil sets the value for DisplayLabel to be an explicit nil

### UnsetDisplayLabel
`func (o *APIPendingWebhookEventComment) UnsetDisplayLabel()`

UnsetDisplayLabel ensures that no value is present for DisplayLabel, not even an explicit nil
### GetDomain

`func (o *APIPendingWebhookEventComment) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *APIPendingWebhookEventComment) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *APIPendingWebhookEventComment) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *APIPendingWebhookEventComment) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### SetDomainNil

`func (o *APIPendingWebhookEventComment) SetDomainNil(b bool)`

 SetDomainNil sets the value for Domain to be an explicit nil

### UnsetDomain
`func (o *APIPendingWebhookEventComment) UnsetDomain()`

UnsetDomain ensures that no value is present for Domain, not even an explicit nil
### GetMentions

`func (o *APIPendingWebhookEventComment) GetMentions() []CommentUserMentionInfo`

GetMentions returns the Mentions field if non-nil, zero value otherwise.

### GetMentionsOk

`func (o *APIPendingWebhookEventComment) GetMentionsOk() (*[]CommentUserMentionInfo, bool)`

GetMentionsOk returns a tuple with the Mentions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMentions

`func (o *APIPendingWebhookEventComment) SetMentions(v []CommentUserMentionInfo)`

SetMentions sets Mentions field to given value.

### HasMentions

`func (o *APIPendingWebhookEventComment) HasMentions() bool`

HasMentions returns a boolean if a field has been set.

### SetMentionsNil

`func (o *APIPendingWebhookEventComment) SetMentionsNil(b bool)`

 SetMentionsNil sets the value for Mentions to be an explicit nil

### UnsetMentions
`func (o *APIPendingWebhookEventComment) UnsetMentions()`

UnsetMentions ensures that no value is present for Mentions, not even an explicit nil
### GetHashTags

`func (o *APIPendingWebhookEventComment) GetHashTags() []CommentUserHashTagInfo`

GetHashTags returns the HashTags field if non-nil, zero value otherwise.

### GetHashTagsOk

`func (o *APIPendingWebhookEventComment) GetHashTagsOk() (*[]CommentUserHashTagInfo, bool)`

GetHashTagsOk returns a tuple with the HashTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHashTags

`func (o *APIPendingWebhookEventComment) SetHashTags(v []CommentUserHashTagInfo)`

SetHashTags sets HashTags field to given value.

### HasHashTags

`func (o *APIPendingWebhookEventComment) HasHashTags() bool`

HasHashTags returns a boolean if a field has been set.

### SetHashTagsNil

`func (o *APIPendingWebhookEventComment) SetHashTagsNil(b bool)`

 SetHashTagsNil sets the value for HashTags to be an explicit nil

### UnsetHashTags
`func (o *APIPendingWebhookEventComment) UnsetHashTags()`

UnsetHashTags ensures that no value is present for HashTags, not even an explicit nil
### GetBadges

`func (o *APIPendingWebhookEventComment) GetBadges() []CommentUserBadgeInfo`

GetBadges returns the Badges field if non-nil, zero value otherwise.

### GetBadgesOk

`func (o *APIPendingWebhookEventComment) GetBadgesOk() (*[]CommentUserBadgeInfo, bool)`

GetBadgesOk returns a tuple with the Badges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadges

`func (o *APIPendingWebhookEventComment) SetBadges(v []CommentUserBadgeInfo)`

SetBadges sets Badges field to given value.

### HasBadges

`func (o *APIPendingWebhookEventComment) HasBadges() bool`

HasBadges returns a boolean if a field has been set.

### SetBadgesNil

`func (o *APIPendingWebhookEventComment) SetBadgesNil(b bool)`

 SetBadgesNil sets the value for Badges to be an explicit nil

### UnsetBadges
`func (o *APIPendingWebhookEventComment) UnsetBadges()`

UnsetBadges ensures that no value is present for Badges, not even an explicit nil
### GetModerationGroupIds

`func (o *APIPendingWebhookEventComment) GetModerationGroupIds() []string`

GetModerationGroupIds returns the ModerationGroupIds field if non-nil, zero value otherwise.

### GetModerationGroupIdsOk

`func (o *APIPendingWebhookEventComment) GetModerationGroupIdsOk() (*[]string, bool)`

GetModerationGroupIdsOk returns a tuple with the ModerationGroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModerationGroupIds

`func (o *APIPendingWebhookEventComment) SetModerationGroupIds(v []string)`

SetModerationGroupIds sets ModerationGroupIds field to given value.

### HasModerationGroupIds

`func (o *APIPendingWebhookEventComment) HasModerationGroupIds() bool`

HasModerationGroupIds returns a boolean if a field has been set.

### SetModerationGroupIdsNil

`func (o *APIPendingWebhookEventComment) SetModerationGroupIdsNil(b bool)`

 SetModerationGroupIdsNil sets the value for ModerationGroupIds to be an explicit nil

### UnsetModerationGroupIds
`func (o *APIPendingWebhookEventComment) UnsetModerationGroupIds()`

UnsetModerationGroupIds ensures that no value is present for ModerationGroupIds, not even an explicit nil
### GetFeedbackIds

`func (o *APIPendingWebhookEventComment) GetFeedbackIds() []string`

GetFeedbackIds returns the FeedbackIds field if non-nil, zero value otherwise.

### GetFeedbackIdsOk

`func (o *APIPendingWebhookEventComment) GetFeedbackIdsOk() (*[]string, bool)`

GetFeedbackIdsOk returns a tuple with the FeedbackIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeedbackIds

`func (o *APIPendingWebhookEventComment) SetFeedbackIds(v []string)`

SetFeedbackIds sets FeedbackIds field to given value.

### HasFeedbackIds

`func (o *APIPendingWebhookEventComment) HasFeedbackIds() bool`

HasFeedbackIds returns a boolean if a field has been set.

### SetFeedbackIdsNil

`func (o *APIPendingWebhookEventComment) SetFeedbackIdsNil(b bool)`

 SetFeedbackIdsNil sets the value for FeedbackIds to be an explicit nil

### UnsetFeedbackIds
`func (o *APIPendingWebhookEventComment) UnsetFeedbackIds()`

UnsetFeedbackIds ensures that no value is present for FeedbackIds, not even an explicit nil
### GetPoll

`func (o *APIPendingWebhookEventComment) GetPoll() map[string]interface{}`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *APIPendingWebhookEventComment) GetPollOk() (*map[string]interface{}, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *APIPendingWebhookEventComment) SetPoll(v map[string]interface{})`

SetPoll sets Poll field to given value.

### HasPoll

`func (o *APIPendingWebhookEventComment) HasPoll() bool`

HasPoll returns a boolean if a field has been set.

### SetPollNil

`func (o *APIPendingWebhookEventComment) SetPollNil(b bool)`

 SetPollNil sets the value for Poll to be an explicit nil

### UnsetPoll
`func (o *APIPendingWebhookEventComment) UnsetPoll()`

UnsetPoll ensures that no value is present for Poll, not even an explicit nil
### GetMeta

`func (o *APIPendingWebhookEventComment) GetMeta() map[string]interface{}`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *APIPendingWebhookEventComment) GetMetaOk() (*map[string]interface{}, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *APIPendingWebhookEventComment) SetMeta(v map[string]interface{})`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *APIPendingWebhookEventComment) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### SetMetaNil

`func (o *APIPendingWebhookEventComment) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *APIPendingWebhookEventComment) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


