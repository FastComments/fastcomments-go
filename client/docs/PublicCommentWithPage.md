# PublicCommentWithPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**UserId** | Pointer to **NullableString** |  | [optional] 
**CommenterName** | **string** |  | 
**CommenterLink** | Pointer to **NullableString** |  | [optional] 
**CommentHTML** | **string** |  | 
**ParentId** | Pointer to **NullableString** |  | [optional] 
**Date** | **NullableTime** |  | 
**Votes** | Pointer to **NullableInt32** |  | [optional] 
**VotesUp** | Pointer to **NullableInt32** |  | [optional] 
**VotesDown** | Pointer to **NullableInt32** |  | [optional] 
**Verified** | **bool** |  | 
**AvatarSrc** | Pointer to **NullableString** |  | [optional] 
**HasImages** | Pointer to **bool** |  | [optional] 
**IsByAdmin** | Pointer to **bool** |  | [optional] 
**IsByModerator** | Pointer to **bool** |  | [optional] 
**IsPinned** | Pointer to **NullableBool** |  | [optional] 
**IsLocked** | Pointer to **NullableBool** |  | [optional] 
**DisplayLabel** | Pointer to **NullableString** |  | [optional] 
**Rating** | Pointer to **NullableFloat64** |  | [optional] 
**Badges** | Pointer to [**[]CommentUserBadgeInfo**](CommentUserBadgeInfo.md) |  | [optional] 
**ViewCount** | Pointer to **NullableInt64** |  | [optional] 
**IsDeleted** | Pointer to **bool** |  | [optional] 
**IsDeletedUser** | Pointer to **bool** |  | [optional] 
**IsSpam** | Pointer to **bool** |  | [optional] 
**AnonUserId** | Pointer to **NullableString** |  | [optional] 
**FeedbackIds** | Pointer to **[]string** |  | [optional] 
**Poll** | Pointer to [**NullableCommentPoll**](CommentPoll.md) |  | [optional] 
**RequiresVerification** | Pointer to **bool** |  | [optional] 
**EditKey** | Pointer to **string** |  | [optional] 
**Approved** | Pointer to **bool** |  | [optional] 
**TenantId** | Pointer to **string** |  | [optional] 
**UrlId** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **NullableString** |  | [optional] 
**PageTitle** | Pointer to **NullableString** |  | [optional] 
**IsBlocked** | Pointer to **bool** |  | [optional] 
**IsFlagged** | Pointer to **bool** |  | [optional] 
**IsVotedUp** | Pointer to **bool** |  | [optional] 
**IsVotedDown** | Pointer to **bool** |  | [optional] 
**MyVoteId** | Pointer to **string** |  | [optional] 
**MyPollVotes** | Pointer to **[]string** | Ids of the options the current viewer voted for on this comment&#39;s poll. Only set when polls are enabled and they have voted. | [optional] 
**IsUnread** | Pointer to **bool** |  | [optional] 

## Methods

### NewPublicCommentWithPage

`func NewPublicCommentWithPage(id string, commenterName string, commentHTML string, date NullableTime, verified bool, ) *PublicCommentWithPage`

NewPublicCommentWithPage instantiates a new PublicCommentWithPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPublicCommentWithPageWithDefaults

`func NewPublicCommentWithPageWithDefaults() *PublicCommentWithPage`

NewPublicCommentWithPageWithDefaults instantiates a new PublicCommentWithPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PublicCommentWithPage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PublicCommentWithPage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PublicCommentWithPage) SetId(v string)`

SetId sets Id field to given value.


### GetUserId

`func (o *PublicCommentWithPage) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *PublicCommentWithPage) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *PublicCommentWithPage) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *PublicCommentWithPage) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *PublicCommentWithPage) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *PublicCommentWithPage) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetCommenterName

`func (o *PublicCommentWithPage) GetCommenterName() string`

GetCommenterName returns the CommenterName field if non-nil, zero value otherwise.

### GetCommenterNameOk

`func (o *PublicCommentWithPage) GetCommenterNameOk() (*string, bool)`

GetCommenterNameOk returns a tuple with the CommenterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterName

`func (o *PublicCommentWithPage) SetCommenterName(v string)`

SetCommenterName sets CommenterName field to given value.


### GetCommenterLink

`func (o *PublicCommentWithPage) GetCommenterLink() string`

GetCommenterLink returns the CommenterLink field if non-nil, zero value otherwise.

### GetCommenterLinkOk

`func (o *PublicCommentWithPage) GetCommenterLinkOk() (*string, bool)`

GetCommenterLinkOk returns a tuple with the CommenterLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterLink

`func (o *PublicCommentWithPage) SetCommenterLink(v string)`

SetCommenterLink sets CommenterLink field to given value.

### HasCommenterLink

`func (o *PublicCommentWithPage) HasCommenterLink() bool`

HasCommenterLink returns a boolean if a field has been set.

### SetCommenterLinkNil

`func (o *PublicCommentWithPage) SetCommenterLinkNil(b bool)`

 SetCommenterLinkNil sets the value for CommenterLink to be an explicit nil

### UnsetCommenterLink
`func (o *PublicCommentWithPage) UnsetCommenterLink()`

UnsetCommenterLink ensures that no value is present for CommenterLink, not even an explicit nil
### GetCommentHTML

`func (o *PublicCommentWithPage) GetCommentHTML() string`

GetCommentHTML returns the CommentHTML field if non-nil, zero value otherwise.

### GetCommentHTMLOk

`func (o *PublicCommentWithPage) GetCommentHTMLOk() (*string, bool)`

GetCommentHTMLOk returns a tuple with the CommentHTML field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentHTML

`func (o *PublicCommentWithPage) SetCommentHTML(v string)`

SetCommentHTML sets CommentHTML field to given value.


### GetParentId

`func (o *PublicCommentWithPage) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *PublicCommentWithPage) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *PublicCommentWithPage) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *PublicCommentWithPage) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### SetParentIdNil

`func (o *PublicCommentWithPage) SetParentIdNil(b bool)`

 SetParentIdNil sets the value for ParentId to be an explicit nil

### UnsetParentId
`func (o *PublicCommentWithPage) UnsetParentId()`

UnsetParentId ensures that no value is present for ParentId, not even an explicit nil
### GetDate

`func (o *PublicCommentWithPage) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *PublicCommentWithPage) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *PublicCommentWithPage) SetDate(v time.Time)`

SetDate sets Date field to given value.


### SetDateNil

`func (o *PublicCommentWithPage) SetDateNil(b bool)`

 SetDateNil sets the value for Date to be an explicit nil

### UnsetDate
`func (o *PublicCommentWithPage) UnsetDate()`

UnsetDate ensures that no value is present for Date, not even an explicit nil
### GetVotes

`func (o *PublicCommentWithPage) GetVotes() int32`

GetVotes returns the Votes field if non-nil, zero value otherwise.

### GetVotesOk

`func (o *PublicCommentWithPage) GetVotesOk() (*int32, bool)`

GetVotesOk returns a tuple with the Votes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotes

`func (o *PublicCommentWithPage) SetVotes(v int32)`

SetVotes sets Votes field to given value.

### HasVotes

`func (o *PublicCommentWithPage) HasVotes() bool`

HasVotes returns a boolean if a field has been set.

### SetVotesNil

`func (o *PublicCommentWithPage) SetVotesNil(b bool)`

 SetVotesNil sets the value for Votes to be an explicit nil

### UnsetVotes
`func (o *PublicCommentWithPage) UnsetVotes()`

UnsetVotes ensures that no value is present for Votes, not even an explicit nil
### GetVotesUp

`func (o *PublicCommentWithPage) GetVotesUp() int32`

GetVotesUp returns the VotesUp field if non-nil, zero value otherwise.

### GetVotesUpOk

`func (o *PublicCommentWithPage) GetVotesUpOk() (*int32, bool)`

GetVotesUpOk returns a tuple with the VotesUp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotesUp

`func (o *PublicCommentWithPage) SetVotesUp(v int32)`

SetVotesUp sets VotesUp field to given value.

### HasVotesUp

`func (o *PublicCommentWithPage) HasVotesUp() bool`

HasVotesUp returns a boolean if a field has been set.

### SetVotesUpNil

`func (o *PublicCommentWithPage) SetVotesUpNil(b bool)`

 SetVotesUpNil sets the value for VotesUp to be an explicit nil

### UnsetVotesUp
`func (o *PublicCommentWithPage) UnsetVotesUp()`

UnsetVotesUp ensures that no value is present for VotesUp, not even an explicit nil
### GetVotesDown

`func (o *PublicCommentWithPage) GetVotesDown() int32`

GetVotesDown returns the VotesDown field if non-nil, zero value otherwise.

### GetVotesDownOk

`func (o *PublicCommentWithPage) GetVotesDownOk() (*int32, bool)`

GetVotesDownOk returns a tuple with the VotesDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotesDown

`func (o *PublicCommentWithPage) SetVotesDown(v int32)`

SetVotesDown sets VotesDown field to given value.

### HasVotesDown

`func (o *PublicCommentWithPage) HasVotesDown() bool`

HasVotesDown returns a boolean if a field has been set.

### SetVotesDownNil

`func (o *PublicCommentWithPage) SetVotesDownNil(b bool)`

 SetVotesDownNil sets the value for VotesDown to be an explicit nil

### UnsetVotesDown
`func (o *PublicCommentWithPage) UnsetVotesDown()`

UnsetVotesDown ensures that no value is present for VotesDown, not even an explicit nil
### GetVerified

`func (o *PublicCommentWithPage) GetVerified() bool`

GetVerified returns the Verified field if non-nil, zero value otherwise.

### GetVerifiedOk

`func (o *PublicCommentWithPage) GetVerifiedOk() (*bool, bool)`

GetVerifiedOk returns a tuple with the Verified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerified

`func (o *PublicCommentWithPage) SetVerified(v bool)`

SetVerified sets Verified field to given value.


### GetAvatarSrc

`func (o *PublicCommentWithPage) GetAvatarSrc() string`

GetAvatarSrc returns the AvatarSrc field if non-nil, zero value otherwise.

### GetAvatarSrcOk

`func (o *PublicCommentWithPage) GetAvatarSrcOk() (*string, bool)`

GetAvatarSrcOk returns a tuple with the AvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarSrc

`func (o *PublicCommentWithPage) SetAvatarSrc(v string)`

SetAvatarSrc sets AvatarSrc field to given value.

### HasAvatarSrc

`func (o *PublicCommentWithPage) HasAvatarSrc() bool`

HasAvatarSrc returns a boolean if a field has been set.

### SetAvatarSrcNil

`func (o *PublicCommentWithPage) SetAvatarSrcNil(b bool)`

 SetAvatarSrcNil sets the value for AvatarSrc to be an explicit nil

### UnsetAvatarSrc
`func (o *PublicCommentWithPage) UnsetAvatarSrc()`

UnsetAvatarSrc ensures that no value is present for AvatarSrc, not even an explicit nil
### GetHasImages

`func (o *PublicCommentWithPage) GetHasImages() bool`

GetHasImages returns the HasImages field if non-nil, zero value otherwise.

### GetHasImagesOk

`func (o *PublicCommentWithPage) GetHasImagesOk() (*bool, bool)`

GetHasImagesOk returns a tuple with the HasImages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasImages

`func (o *PublicCommentWithPage) SetHasImages(v bool)`

SetHasImages sets HasImages field to given value.

### HasHasImages

`func (o *PublicCommentWithPage) HasHasImages() bool`

HasHasImages returns a boolean if a field has been set.

### GetIsByAdmin

`func (o *PublicCommentWithPage) GetIsByAdmin() bool`

GetIsByAdmin returns the IsByAdmin field if non-nil, zero value otherwise.

### GetIsByAdminOk

`func (o *PublicCommentWithPage) GetIsByAdminOk() (*bool, bool)`

GetIsByAdminOk returns a tuple with the IsByAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsByAdmin

`func (o *PublicCommentWithPage) SetIsByAdmin(v bool)`

SetIsByAdmin sets IsByAdmin field to given value.

### HasIsByAdmin

`func (o *PublicCommentWithPage) HasIsByAdmin() bool`

HasIsByAdmin returns a boolean if a field has been set.

### GetIsByModerator

`func (o *PublicCommentWithPage) GetIsByModerator() bool`

GetIsByModerator returns the IsByModerator field if non-nil, zero value otherwise.

### GetIsByModeratorOk

`func (o *PublicCommentWithPage) GetIsByModeratorOk() (*bool, bool)`

GetIsByModeratorOk returns a tuple with the IsByModerator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsByModerator

`func (o *PublicCommentWithPage) SetIsByModerator(v bool)`

SetIsByModerator sets IsByModerator field to given value.

### HasIsByModerator

`func (o *PublicCommentWithPage) HasIsByModerator() bool`

HasIsByModerator returns a boolean if a field has been set.

### GetIsPinned

`func (o *PublicCommentWithPage) GetIsPinned() bool`

GetIsPinned returns the IsPinned field if non-nil, zero value otherwise.

### GetIsPinnedOk

`func (o *PublicCommentWithPage) GetIsPinnedOk() (*bool, bool)`

GetIsPinnedOk returns a tuple with the IsPinned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPinned

`func (o *PublicCommentWithPage) SetIsPinned(v bool)`

SetIsPinned sets IsPinned field to given value.

### HasIsPinned

`func (o *PublicCommentWithPage) HasIsPinned() bool`

HasIsPinned returns a boolean if a field has been set.

### SetIsPinnedNil

`func (o *PublicCommentWithPage) SetIsPinnedNil(b bool)`

 SetIsPinnedNil sets the value for IsPinned to be an explicit nil

### UnsetIsPinned
`func (o *PublicCommentWithPage) UnsetIsPinned()`

UnsetIsPinned ensures that no value is present for IsPinned, not even an explicit nil
### GetIsLocked

`func (o *PublicCommentWithPage) GetIsLocked() bool`

GetIsLocked returns the IsLocked field if non-nil, zero value otherwise.

### GetIsLockedOk

`func (o *PublicCommentWithPage) GetIsLockedOk() (*bool, bool)`

GetIsLockedOk returns a tuple with the IsLocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsLocked

`func (o *PublicCommentWithPage) SetIsLocked(v bool)`

SetIsLocked sets IsLocked field to given value.

### HasIsLocked

`func (o *PublicCommentWithPage) HasIsLocked() bool`

HasIsLocked returns a boolean if a field has been set.

### SetIsLockedNil

`func (o *PublicCommentWithPage) SetIsLockedNil(b bool)`

 SetIsLockedNil sets the value for IsLocked to be an explicit nil

### UnsetIsLocked
`func (o *PublicCommentWithPage) UnsetIsLocked()`

UnsetIsLocked ensures that no value is present for IsLocked, not even an explicit nil
### GetDisplayLabel

`func (o *PublicCommentWithPage) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *PublicCommentWithPage) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *PublicCommentWithPage) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.

### HasDisplayLabel

`func (o *PublicCommentWithPage) HasDisplayLabel() bool`

HasDisplayLabel returns a boolean if a field has been set.

### SetDisplayLabelNil

`func (o *PublicCommentWithPage) SetDisplayLabelNil(b bool)`

 SetDisplayLabelNil sets the value for DisplayLabel to be an explicit nil

### UnsetDisplayLabel
`func (o *PublicCommentWithPage) UnsetDisplayLabel()`

UnsetDisplayLabel ensures that no value is present for DisplayLabel, not even an explicit nil
### GetRating

`func (o *PublicCommentWithPage) GetRating() float64`

GetRating returns the Rating field if non-nil, zero value otherwise.

### GetRatingOk

`func (o *PublicCommentWithPage) GetRatingOk() (*float64, bool)`

GetRatingOk returns a tuple with the Rating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRating

`func (o *PublicCommentWithPage) SetRating(v float64)`

SetRating sets Rating field to given value.

### HasRating

`func (o *PublicCommentWithPage) HasRating() bool`

HasRating returns a boolean if a field has been set.

### SetRatingNil

`func (o *PublicCommentWithPage) SetRatingNil(b bool)`

 SetRatingNil sets the value for Rating to be an explicit nil

### UnsetRating
`func (o *PublicCommentWithPage) UnsetRating()`

UnsetRating ensures that no value is present for Rating, not even an explicit nil
### GetBadges

`func (o *PublicCommentWithPage) GetBadges() []CommentUserBadgeInfo`

GetBadges returns the Badges field if non-nil, zero value otherwise.

### GetBadgesOk

`func (o *PublicCommentWithPage) GetBadgesOk() (*[]CommentUserBadgeInfo, bool)`

GetBadgesOk returns a tuple with the Badges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadges

`func (o *PublicCommentWithPage) SetBadges(v []CommentUserBadgeInfo)`

SetBadges sets Badges field to given value.

### HasBadges

`func (o *PublicCommentWithPage) HasBadges() bool`

HasBadges returns a boolean if a field has been set.

### SetBadgesNil

`func (o *PublicCommentWithPage) SetBadgesNil(b bool)`

 SetBadgesNil sets the value for Badges to be an explicit nil

### UnsetBadges
`func (o *PublicCommentWithPage) UnsetBadges()`

UnsetBadges ensures that no value is present for Badges, not even an explicit nil
### GetViewCount

`func (o *PublicCommentWithPage) GetViewCount() int64`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *PublicCommentWithPage) GetViewCountOk() (*int64, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *PublicCommentWithPage) SetViewCount(v int64)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *PublicCommentWithPage) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### SetViewCountNil

`func (o *PublicCommentWithPage) SetViewCountNil(b bool)`

 SetViewCountNil sets the value for ViewCount to be an explicit nil

### UnsetViewCount
`func (o *PublicCommentWithPage) UnsetViewCount()`

UnsetViewCount ensures that no value is present for ViewCount, not even an explicit nil
### GetIsDeleted

`func (o *PublicCommentWithPage) GetIsDeleted() bool`

GetIsDeleted returns the IsDeleted field if non-nil, zero value otherwise.

### GetIsDeletedOk

`func (o *PublicCommentWithPage) GetIsDeletedOk() (*bool, bool)`

GetIsDeletedOk returns a tuple with the IsDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeleted

`func (o *PublicCommentWithPage) SetIsDeleted(v bool)`

SetIsDeleted sets IsDeleted field to given value.

### HasIsDeleted

`func (o *PublicCommentWithPage) HasIsDeleted() bool`

HasIsDeleted returns a boolean if a field has been set.

### GetIsDeletedUser

`func (o *PublicCommentWithPage) GetIsDeletedUser() bool`

GetIsDeletedUser returns the IsDeletedUser field if non-nil, zero value otherwise.

### GetIsDeletedUserOk

`func (o *PublicCommentWithPage) GetIsDeletedUserOk() (*bool, bool)`

GetIsDeletedUserOk returns a tuple with the IsDeletedUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeletedUser

`func (o *PublicCommentWithPage) SetIsDeletedUser(v bool)`

SetIsDeletedUser sets IsDeletedUser field to given value.

### HasIsDeletedUser

`func (o *PublicCommentWithPage) HasIsDeletedUser() bool`

HasIsDeletedUser returns a boolean if a field has been set.

### GetIsSpam

`func (o *PublicCommentWithPage) GetIsSpam() bool`

GetIsSpam returns the IsSpam field if non-nil, zero value otherwise.

### GetIsSpamOk

`func (o *PublicCommentWithPage) GetIsSpamOk() (*bool, bool)`

GetIsSpamOk returns a tuple with the IsSpam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSpam

`func (o *PublicCommentWithPage) SetIsSpam(v bool)`

SetIsSpam sets IsSpam field to given value.

### HasIsSpam

`func (o *PublicCommentWithPage) HasIsSpam() bool`

HasIsSpam returns a boolean if a field has been set.

### GetAnonUserId

`func (o *PublicCommentWithPage) GetAnonUserId() string`

GetAnonUserId returns the AnonUserId field if non-nil, zero value otherwise.

### GetAnonUserIdOk

`func (o *PublicCommentWithPage) GetAnonUserIdOk() (*string, bool)`

GetAnonUserIdOk returns a tuple with the AnonUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonUserId

`func (o *PublicCommentWithPage) SetAnonUserId(v string)`

SetAnonUserId sets AnonUserId field to given value.

### HasAnonUserId

`func (o *PublicCommentWithPage) HasAnonUserId() bool`

HasAnonUserId returns a boolean if a field has been set.

### SetAnonUserIdNil

`func (o *PublicCommentWithPage) SetAnonUserIdNil(b bool)`

 SetAnonUserIdNil sets the value for AnonUserId to be an explicit nil

### UnsetAnonUserId
`func (o *PublicCommentWithPage) UnsetAnonUserId()`

UnsetAnonUserId ensures that no value is present for AnonUserId, not even an explicit nil
### GetFeedbackIds

`func (o *PublicCommentWithPage) GetFeedbackIds() []string`

GetFeedbackIds returns the FeedbackIds field if non-nil, zero value otherwise.

### GetFeedbackIdsOk

`func (o *PublicCommentWithPage) GetFeedbackIdsOk() (*[]string, bool)`

GetFeedbackIdsOk returns a tuple with the FeedbackIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeedbackIds

`func (o *PublicCommentWithPage) SetFeedbackIds(v []string)`

SetFeedbackIds sets FeedbackIds field to given value.

### HasFeedbackIds

`func (o *PublicCommentWithPage) HasFeedbackIds() bool`

HasFeedbackIds returns a boolean if a field has been set.

### GetPoll

`func (o *PublicCommentWithPage) GetPoll() CommentPoll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *PublicCommentWithPage) GetPollOk() (*CommentPoll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *PublicCommentWithPage) SetPoll(v CommentPoll)`

SetPoll sets Poll field to given value.

### HasPoll

`func (o *PublicCommentWithPage) HasPoll() bool`

HasPoll returns a boolean if a field has been set.

### SetPollNil

`func (o *PublicCommentWithPage) SetPollNil(b bool)`

 SetPollNil sets the value for Poll to be an explicit nil

### UnsetPoll
`func (o *PublicCommentWithPage) UnsetPoll()`

UnsetPoll ensures that no value is present for Poll, not even an explicit nil
### GetRequiresVerification

`func (o *PublicCommentWithPage) GetRequiresVerification() bool`

GetRequiresVerification returns the RequiresVerification field if non-nil, zero value otherwise.

### GetRequiresVerificationOk

`func (o *PublicCommentWithPage) GetRequiresVerificationOk() (*bool, bool)`

GetRequiresVerificationOk returns a tuple with the RequiresVerification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiresVerification

`func (o *PublicCommentWithPage) SetRequiresVerification(v bool)`

SetRequiresVerification sets RequiresVerification field to given value.

### HasRequiresVerification

`func (o *PublicCommentWithPage) HasRequiresVerification() bool`

HasRequiresVerification returns a boolean if a field has been set.

### GetEditKey

`func (o *PublicCommentWithPage) GetEditKey() string`

GetEditKey returns the EditKey field if non-nil, zero value otherwise.

### GetEditKeyOk

`func (o *PublicCommentWithPage) GetEditKeyOk() (*string, bool)`

GetEditKeyOk returns a tuple with the EditKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditKey

`func (o *PublicCommentWithPage) SetEditKey(v string)`

SetEditKey sets EditKey field to given value.

### HasEditKey

`func (o *PublicCommentWithPage) HasEditKey() bool`

HasEditKey returns a boolean if a field has been set.

### GetApproved

`func (o *PublicCommentWithPage) GetApproved() bool`

GetApproved returns the Approved field if non-nil, zero value otherwise.

### GetApprovedOk

`func (o *PublicCommentWithPage) GetApprovedOk() (*bool, bool)`

GetApprovedOk returns a tuple with the Approved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApproved

`func (o *PublicCommentWithPage) SetApproved(v bool)`

SetApproved sets Approved field to given value.

### HasApproved

`func (o *PublicCommentWithPage) HasApproved() bool`

HasApproved returns a boolean if a field has been set.

### GetTenantId

`func (o *PublicCommentWithPage) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *PublicCommentWithPage) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *PublicCommentWithPage) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *PublicCommentWithPage) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.

### GetUrlId

`func (o *PublicCommentWithPage) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *PublicCommentWithPage) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *PublicCommentWithPage) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *PublicCommentWithPage) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### GetUrl

`func (o *PublicCommentWithPage) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *PublicCommentWithPage) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *PublicCommentWithPage) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *PublicCommentWithPage) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *PublicCommentWithPage) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *PublicCommentWithPage) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetPageTitle

`func (o *PublicCommentWithPage) GetPageTitle() string`

GetPageTitle returns the PageTitle field if non-nil, zero value otherwise.

### GetPageTitleOk

`func (o *PublicCommentWithPage) GetPageTitleOk() (*string, bool)`

GetPageTitleOk returns a tuple with the PageTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTitle

`func (o *PublicCommentWithPage) SetPageTitle(v string)`

SetPageTitle sets PageTitle field to given value.

### HasPageTitle

`func (o *PublicCommentWithPage) HasPageTitle() bool`

HasPageTitle returns a boolean if a field has been set.

### SetPageTitleNil

`func (o *PublicCommentWithPage) SetPageTitleNil(b bool)`

 SetPageTitleNil sets the value for PageTitle to be an explicit nil

### UnsetPageTitle
`func (o *PublicCommentWithPage) UnsetPageTitle()`

UnsetPageTitle ensures that no value is present for PageTitle, not even an explicit nil
### GetIsBlocked

`func (o *PublicCommentWithPage) GetIsBlocked() bool`

GetIsBlocked returns the IsBlocked field if non-nil, zero value otherwise.

### GetIsBlockedOk

`func (o *PublicCommentWithPage) GetIsBlockedOk() (*bool, bool)`

GetIsBlockedOk returns a tuple with the IsBlocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBlocked

`func (o *PublicCommentWithPage) SetIsBlocked(v bool)`

SetIsBlocked sets IsBlocked field to given value.

### HasIsBlocked

`func (o *PublicCommentWithPage) HasIsBlocked() bool`

HasIsBlocked returns a boolean if a field has been set.

### GetIsFlagged

`func (o *PublicCommentWithPage) GetIsFlagged() bool`

GetIsFlagged returns the IsFlagged field if non-nil, zero value otherwise.

### GetIsFlaggedOk

`func (o *PublicCommentWithPage) GetIsFlaggedOk() (*bool, bool)`

GetIsFlaggedOk returns a tuple with the IsFlagged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsFlagged

`func (o *PublicCommentWithPage) SetIsFlagged(v bool)`

SetIsFlagged sets IsFlagged field to given value.

### HasIsFlagged

`func (o *PublicCommentWithPage) HasIsFlagged() bool`

HasIsFlagged returns a boolean if a field has been set.

### GetIsVotedUp

`func (o *PublicCommentWithPage) GetIsVotedUp() bool`

GetIsVotedUp returns the IsVotedUp field if non-nil, zero value otherwise.

### GetIsVotedUpOk

`func (o *PublicCommentWithPage) GetIsVotedUpOk() (*bool, bool)`

GetIsVotedUpOk returns a tuple with the IsVotedUp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsVotedUp

`func (o *PublicCommentWithPage) SetIsVotedUp(v bool)`

SetIsVotedUp sets IsVotedUp field to given value.

### HasIsVotedUp

`func (o *PublicCommentWithPage) HasIsVotedUp() bool`

HasIsVotedUp returns a boolean if a field has been set.

### GetIsVotedDown

`func (o *PublicCommentWithPage) GetIsVotedDown() bool`

GetIsVotedDown returns the IsVotedDown field if non-nil, zero value otherwise.

### GetIsVotedDownOk

`func (o *PublicCommentWithPage) GetIsVotedDownOk() (*bool, bool)`

GetIsVotedDownOk returns a tuple with the IsVotedDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsVotedDown

`func (o *PublicCommentWithPage) SetIsVotedDown(v bool)`

SetIsVotedDown sets IsVotedDown field to given value.

### HasIsVotedDown

`func (o *PublicCommentWithPage) HasIsVotedDown() bool`

HasIsVotedDown returns a boolean if a field has been set.

### GetMyVoteId

`func (o *PublicCommentWithPage) GetMyVoteId() string`

GetMyVoteId returns the MyVoteId field if non-nil, zero value otherwise.

### GetMyVoteIdOk

`func (o *PublicCommentWithPage) GetMyVoteIdOk() (*string, bool)`

GetMyVoteIdOk returns a tuple with the MyVoteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyVoteId

`func (o *PublicCommentWithPage) SetMyVoteId(v string)`

SetMyVoteId sets MyVoteId field to given value.

### HasMyVoteId

`func (o *PublicCommentWithPage) HasMyVoteId() bool`

HasMyVoteId returns a boolean if a field has been set.

### GetMyPollVotes

`func (o *PublicCommentWithPage) GetMyPollVotes() []string`

GetMyPollVotes returns the MyPollVotes field if non-nil, zero value otherwise.

### GetMyPollVotesOk

`func (o *PublicCommentWithPage) GetMyPollVotesOk() (*[]string, bool)`

GetMyPollVotesOk returns a tuple with the MyPollVotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPollVotes

`func (o *PublicCommentWithPage) SetMyPollVotes(v []string)`

SetMyPollVotes sets MyPollVotes field to given value.

### HasMyPollVotes

`func (o *PublicCommentWithPage) HasMyPollVotes() bool`

HasMyPollVotes returns a boolean if a field has been set.

### GetIsUnread

`func (o *PublicCommentWithPage) GetIsUnread() bool`

GetIsUnread returns the IsUnread field if non-nil, zero value otherwise.

### GetIsUnreadOk

`func (o *PublicCommentWithPage) GetIsUnreadOk() (*bool, bool)`

GetIsUnreadOk returns a tuple with the IsUnread field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsUnread

`func (o *PublicCommentWithPage) SetIsUnread(v bool)`

SetIsUnread sets IsUnread field to given value.

### HasIsUnread

`func (o *PublicCommentWithPage) HasIsUnread() bool`

HasIsUnread returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


