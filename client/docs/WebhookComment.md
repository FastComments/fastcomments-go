# WebhookComment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**UrlId** | **string** |  | 
**Url** | **NullableString** |  | 
**UserId** | **NullableString** |  | 
**CommenterEmail** | **NullableString** |  | 
**CommenterName** | **string** |  | 
**Comment** | **string** |  | 
**CommentHTML** | **string** |  | 
**ExternalId** | **NullableString** |  | 
**ParentId** | **NullableString** |  | 
**Date** | **string** |  | 
**Votes** | **float64** |  | 
**VotesUp** | **float64** |  | 
**VotesDown** | **float64** |  | 
**Verified** | **bool** |  | 
**VerifiedDate** | **NullableString** |  | 
**Reviewed** | **bool** |  | 
**AvatarSrc** | **NullableString** |  | 
**IsSpam** | **bool** |  | 
**AiDeterminedSpam** | **bool** |  | 
**HasImages** | **bool** |  | 
**PageNumber** | **NullableFloat64** |  | 
**PageNumberOF** | **NullableFloat64** |  | 
**PageNumberNF** | **NullableFloat64** |  | 
**Approved** | **bool** |  | 
**Locale** | **NullableString** |  | 
**Mentions** | [**[]CommentUserMentionInfo**](CommentUserMentionInfo.md) |  | 
**Domain** | **NullableString** |  | 
**ModerationGroupIds** | **[]string** |  | 
**Badges** | [**[]CommentUserBadgeInfo**](CommentUserBadgeInfo.md) |  | 

## Methods

### NewWebhookComment

`func NewWebhookComment(id string, urlId string, url NullableString, userId NullableString, commenterEmail NullableString, commenterName string, comment string, commentHTML string, externalId NullableString, parentId NullableString, date string, votes float64, votesUp float64, votesDown float64, verified bool, verifiedDate NullableString, reviewed bool, avatarSrc NullableString, isSpam bool, aiDeterminedSpam bool, hasImages bool, pageNumber NullableFloat64, pageNumberOF NullableFloat64, pageNumberNF NullableFloat64, approved bool, locale NullableString, mentions []CommentUserMentionInfo, domain NullableString, moderationGroupIds []string, badges []CommentUserBadgeInfo, ) *WebhookComment`

NewWebhookComment instantiates a new WebhookComment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookCommentWithDefaults

`func NewWebhookCommentWithDefaults() *WebhookComment`

NewWebhookCommentWithDefaults instantiates a new WebhookComment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *WebhookComment) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WebhookComment) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WebhookComment) SetId(v string)`

SetId sets Id field to given value.


### GetUrlId

`func (o *WebhookComment) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *WebhookComment) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *WebhookComment) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.


### GetUrl

`func (o *WebhookComment) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *WebhookComment) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *WebhookComment) SetUrl(v string)`

SetUrl sets Url field to given value.


### SetUrlNil

`func (o *WebhookComment) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *WebhookComment) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetUserId

`func (o *WebhookComment) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *WebhookComment) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *WebhookComment) SetUserId(v string)`

SetUserId sets UserId field to given value.


### SetUserIdNil

`func (o *WebhookComment) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *WebhookComment) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetCommenterEmail

`func (o *WebhookComment) GetCommenterEmail() string`

GetCommenterEmail returns the CommenterEmail field if non-nil, zero value otherwise.

### GetCommenterEmailOk

`func (o *WebhookComment) GetCommenterEmailOk() (*string, bool)`

GetCommenterEmailOk returns a tuple with the CommenterEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterEmail

`func (o *WebhookComment) SetCommenterEmail(v string)`

SetCommenterEmail sets CommenterEmail field to given value.


### SetCommenterEmailNil

`func (o *WebhookComment) SetCommenterEmailNil(b bool)`

 SetCommenterEmailNil sets the value for CommenterEmail to be an explicit nil

### UnsetCommenterEmail
`func (o *WebhookComment) UnsetCommenterEmail()`

UnsetCommenterEmail ensures that no value is present for CommenterEmail, not even an explicit nil
### GetCommenterName

`func (o *WebhookComment) GetCommenterName() string`

GetCommenterName returns the CommenterName field if non-nil, zero value otherwise.

### GetCommenterNameOk

`func (o *WebhookComment) GetCommenterNameOk() (*string, bool)`

GetCommenterNameOk returns a tuple with the CommenterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterName

`func (o *WebhookComment) SetCommenterName(v string)`

SetCommenterName sets CommenterName field to given value.


### GetComment

`func (o *WebhookComment) GetComment() string`

GetComment returns the Comment field if non-nil, zero value otherwise.

### GetCommentOk

`func (o *WebhookComment) GetCommentOk() (*string, bool)`

GetCommentOk returns a tuple with the Comment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComment

`func (o *WebhookComment) SetComment(v string)`

SetComment sets Comment field to given value.


### GetCommentHTML

`func (o *WebhookComment) GetCommentHTML() string`

GetCommentHTML returns the CommentHTML field if non-nil, zero value otherwise.

### GetCommentHTMLOk

`func (o *WebhookComment) GetCommentHTMLOk() (*string, bool)`

GetCommentHTMLOk returns a tuple with the CommentHTML field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentHTML

`func (o *WebhookComment) SetCommentHTML(v string)`

SetCommentHTML sets CommentHTML field to given value.


### GetExternalId

`func (o *WebhookComment) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *WebhookComment) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *WebhookComment) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.


### SetExternalIdNil

`func (o *WebhookComment) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *WebhookComment) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
### GetParentId

`func (o *WebhookComment) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *WebhookComment) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *WebhookComment) SetParentId(v string)`

SetParentId sets ParentId field to given value.


### SetParentIdNil

`func (o *WebhookComment) SetParentIdNil(b bool)`

 SetParentIdNil sets the value for ParentId to be an explicit nil

### UnsetParentId
`func (o *WebhookComment) UnsetParentId()`

UnsetParentId ensures that no value is present for ParentId, not even an explicit nil
### GetDate

`func (o *WebhookComment) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *WebhookComment) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *WebhookComment) SetDate(v string)`

SetDate sets Date field to given value.


### GetVotes

`func (o *WebhookComment) GetVotes() float64`

GetVotes returns the Votes field if non-nil, zero value otherwise.

### GetVotesOk

`func (o *WebhookComment) GetVotesOk() (*float64, bool)`

GetVotesOk returns a tuple with the Votes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotes

`func (o *WebhookComment) SetVotes(v float64)`

SetVotes sets Votes field to given value.


### GetVotesUp

`func (o *WebhookComment) GetVotesUp() float64`

GetVotesUp returns the VotesUp field if non-nil, zero value otherwise.

### GetVotesUpOk

`func (o *WebhookComment) GetVotesUpOk() (*float64, bool)`

GetVotesUpOk returns a tuple with the VotesUp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotesUp

`func (o *WebhookComment) SetVotesUp(v float64)`

SetVotesUp sets VotesUp field to given value.


### GetVotesDown

`func (o *WebhookComment) GetVotesDown() float64`

GetVotesDown returns the VotesDown field if non-nil, zero value otherwise.

### GetVotesDownOk

`func (o *WebhookComment) GetVotesDownOk() (*float64, bool)`

GetVotesDownOk returns a tuple with the VotesDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVotesDown

`func (o *WebhookComment) SetVotesDown(v float64)`

SetVotesDown sets VotesDown field to given value.


### GetVerified

`func (o *WebhookComment) GetVerified() bool`

GetVerified returns the Verified field if non-nil, zero value otherwise.

### GetVerifiedOk

`func (o *WebhookComment) GetVerifiedOk() (*bool, bool)`

GetVerifiedOk returns a tuple with the Verified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerified

`func (o *WebhookComment) SetVerified(v bool)`

SetVerified sets Verified field to given value.


### GetVerifiedDate

`func (o *WebhookComment) GetVerifiedDate() string`

GetVerifiedDate returns the VerifiedDate field if non-nil, zero value otherwise.

### GetVerifiedDateOk

`func (o *WebhookComment) GetVerifiedDateOk() (*string, bool)`

GetVerifiedDateOk returns a tuple with the VerifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedDate

`func (o *WebhookComment) SetVerifiedDate(v string)`

SetVerifiedDate sets VerifiedDate field to given value.


### SetVerifiedDateNil

`func (o *WebhookComment) SetVerifiedDateNil(b bool)`

 SetVerifiedDateNil sets the value for VerifiedDate to be an explicit nil

### UnsetVerifiedDate
`func (o *WebhookComment) UnsetVerifiedDate()`

UnsetVerifiedDate ensures that no value is present for VerifiedDate, not even an explicit nil
### GetReviewed

`func (o *WebhookComment) GetReviewed() bool`

GetReviewed returns the Reviewed field if non-nil, zero value otherwise.

### GetReviewedOk

`func (o *WebhookComment) GetReviewedOk() (*bool, bool)`

GetReviewedOk returns a tuple with the Reviewed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReviewed

`func (o *WebhookComment) SetReviewed(v bool)`

SetReviewed sets Reviewed field to given value.


### GetAvatarSrc

`func (o *WebhookComment) GetAvatarSrc() string`

GetAvatarSrc returns the AvatarSrc field if non-nil, zero value otherwise.

### GetAvatarSrcOk

`func (o *WebhookComment) GetAvatarSrcOk() (*string, bool)`

GetAvatarSrcOk returns a tuple with the AvatarSrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarSrc

`func (o *WebhookComment) SetAvatarSrc(v string)`

SetAvatarSrc sets AvatarSrc field to given value.


### SetAvatarSrcNil

`func (o *WebhookComment) SetAvatarSrcNil(b bool)`

 SetAvatarSrcNil sets the value for AvatarSrc to be an explicit nil

### UnsetAvatarSrc
`func (o *WebhookComment) UnsetAvatarSrc()`

UnsetAvatarSrc ensures that no value is present for AvatarSrc, not even an explicit nil
### GetIsSpam

`func (o *WebhookComment) GetIsSpam() bool`

GetIsSpam returns the IsSpam field if non-nil, zero value otherwise.

### GetIsSpamOk

`func (o *WebhookComment) GetIsSpamOk() (*bool, bool)`

GetIsSpamOk returns a tuple with the IsSpam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSpam

`func (o *WebhookComment) SetIsSpam(v bool)`

SetIsSpam sets IsSpam field to given value.


### GetAiDeterminedSpam

`func (o *WebhookComment) GetAiDeterminedSpam() bool`

GetAiDeterminedSpam returns the AiDeterminedSpam field if non-nil, zero value otherwise.

### GetAiDeterminedSpamOk

`func (o *WebhookComment) GetAiDeterminedSpamOk() (*bool, bool)`

GetAiDeterminedSpamOk returns a tuple with the AiDeterminedSpam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiDeterminedSpam

`func (o *WebhookComment) SetAiDeterminedSpam(v bool)`

SetAiDeterminedSpam sets AiDeterminedSpam field to given value.


### GetHasImages

`func (o *WebhookComment) GetHasImages() bool`

GetHasImages returns the HasImages field if non-nil, zero value otherwise.

### GetHasImagesOk

`func (o *WebhookComment) GetHasImagesOk() (*bool, bool)`

GetHasImagesOk returns a tuple with the HasImages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasImages

`func (o *WebhookComment) SetHasImages(v bool)`

SetHasImages sets HasImages field to given value.


### GetPageNumber

`func (o *WebhookComment) GetPageNumber() float64`

GetPageNumber returns the PageNumber field if non-nil, zero value otherwise.

### GetPageNumberOk

`func (o *WebhookComment) GetPageNumberOk() (*float64, bool)`

GetPageNumberOk returns a tuple with the PageNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageNumber

`func (o *WebhookComment) SetPageNumber(v float64)`

SetPageNumber sets PageNumber field to given value.


### SetPageNumberNil

`func (o *WebhookComment) SetPageNumberNil(b bool)`

 SetPageNumberNil sets the value for PageNumber to be an explicit nil

### UnsetPageNumber
`func (o *WebhookComment) UnsetPageNumber()`

UnsetPageNumber ensures that no value is present for PageNumber, not even an explicit nil
### GetPageNumberOF

`func (o *WebhookComment) GetPageNumberOF() float64`

GetPageNumberOF returns the PageNumberOF field if non-nil, zero value otherwise.

### GetPageNumberOFOk

`func (o *WebhookComment) GetPageNumberOFOk() (*float64, bool)`

GetPageNumberOFOk returns a tuple with the PageNumberOF field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageNumberOF

`func (o *WebhookComment) SetPageNumberOF(v float64)`

SetPageNumberOF sets PageNumberOF field to given value.


### SetPageNumberOFNil

`func (o *WebhookComment) SetPageNumberOFNil(b bool)`

 SetPageNumberOFNil sets the value for PageNumberOF to be an explicit nil

### UnsetPageNumberOF
`func (o *WebhookComment) UnsetPageNumberOF()`

UnsetPageNumberOF ensures that no value is present for PageNumberOF, not even an explicit nil
### GetPageNumberNF

`func (o *WebhookComment) GetPageNumberNF() float64`

GetPageNumberNF returns the PageNumberNF field if non-nil, zero value otherwise.

### GetPageNumberNFOk

`func (o *WebhookComment) GetPageNumberNFOk() (*float64, bool)`

GetPageNumberNFOk returns a tuple with the PageNumberNF field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageNumberNF

`func (o *WebhookComment) SetPageNumberNF(v float64)`

SetPageNumberNF sets PageNumberNF field to given value.


### SetPageNumberNFNil

`func (o *WebhookComment) SetPageNumberNFNil(b bool)`

 SetPageNumberNFNil sets the value for PageNumberNF to be an explicit nil

### UnsetPageNumberNF
`func (o *WebhookComment) UnsetPageNumberNF()`

UnsetPageNumberNF ensures that no value is present for PageNumberNF, not even an explicit nil
### GetApproved

`func (o *WebhookComment) GetApproved() bool`

GetApproved returns the Approved field if non-nil, zero value otherwise.

### GetApprovedOk

`func (o *WebhookComment) GetApprovedOk() (*bool, bool)`

GetApprovedOk returns a tuple with the Approved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApproved

`func (o *WebhookComment) SetApproved(v bool)`

SetApproved sets Approved field to given value.


### GetLocale

`func (o *WebhookComment) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *WebhookComment) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *WebhookComment) SetLocale(v string)`

SetLocale sets Locale field to given value.


### SetLocaleNil

`func (o *WebhookComment) SetLocaleNil(b bool)`

 SetLocaleNil sets the value for Locale to be an explicit nil

### UnsetLocale
`func (o *WebhookComment) UnsetLocale()`

UnsetLocale ensures that no value is present for Locale, not even an explicit nil
### GetMentions

`func (o *WebhookComment) GetMentions() []CommentUserMentionInfo`

GetMentions returns the Mentions field if non-nil, zero value otherwise.

### GetMentionsOk

`func (o *WebhookComment) GetMentionsOk() (*[]CommentUserMentionInfo, bool)`

GetMentionsOk returns a tuple with the Mentions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMentions

`func (o *WebhookComment) SetMentions(v []CommentUserMentionInfo)`

SetMentions sets Mentions field to given value.


### GetDomain

`func (o *WebhookComment) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *WebhookComment) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *WebhookComment) SetDomain(v string)`

SetDomain sets Domain field to given value.


### SetDomainNil

`func (o *WebhookComment) SetDomainNil(b bool)`

 SetDomainNil sets the value for Domain to be an explicit nil

### UnsetDomain
`func (o *WebhookComment) UnsetDomain()`

UnsetDomain ensures that no value is present for Domain, not even an explicit nil
### GetModerationGroupIds

`func (o *WebhookComment) GetModerationGroupIds() []string`

GetModerationGroupIds returns the ModerationGroupIds field if non-nil, zero value otherwise.

### GetModerationGroupIdsOk

`func (o *WebhookComment) GetModerationGroupIdsOk() (*[]string, bool)`

GetModerationGroupIdsOk returns a tuple with the ModerationGroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModerationGroupIds

`func (o *WebhookComment) SetModerationGroupIds(v []string)`

SetModerationGroupIds sets ModerationGroupIds field to given value.


### GetBadges

`func (o *WebhookComment) GetBadges() []CommentUserBadgeInfo`

GetBadges returns the Badges field if non-nil, zero value otherwise.

### GetBadgesOk

`func (o *WebhookComment) GetBadgesOk() (*[]CommentUserBadgeInfo, bool)`

GetBadgesOk returns a tuple with the Badges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadges

`func (o *WebhookComment) SetBadges(v []CommentUserBadgeInfo)`

SetBadges sets Badges field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


