# PublicPollVote

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**CommentId** | **string** |  | 
**UrlId** | **string** |  | 
**VoterId** | **string** |  | 
**OptionId** | **string** |  | 
**CreatedAt** | **time.Time** |  | 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewPublicPollVote

`func NewPublicPollVote(id string, tenantId string, commentId string, urlId string, voterId string, optionId string, createdAt time.Time, ) *PublicPollVote`

NewPublicPollVote instantiates a new PublicPollVote object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPublicPollVoteWithDefaults

`func NewPublicPollVoteWithDefaults() *PublicPollVote`

NewPublicPollVoteWithDefaults instantiates a new PublicPollVote object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PublicPollVote) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PublicPollVote) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PublicPollVote) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *PublicPollVote) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *PublicPollVote) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *PublicPollVote) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetCommentId

`func (o *PublicPollVote) GetCommentId() string`

GetCommentId returns the CommentId field if non-nil, zero value otherwise.

### GetCommentIdOk

`func (o *PublicPollVote) GetCommentIdOk() (*string, bool)`

GetCommentIdOk returns a tuple with the CommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentId

`func (o *PublicPollVote) SetCommentId(v string)`

SetCommentId sets CommentId field to given value.


### GetUrlId

`func (o *PublicPollVote) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *PublicPollVote) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *PublicPollVote) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.


### GetVoterId

`func (o *PublicPollVote) GetVoterId() string`

GetVoterId returns the VoterId field if non-nil, zero value otherwise.

### GetVoterIdOk

`func (o *PublicPollVote) GetVoterIdOk() (*string, bool)`

GetVoterIdOk returns a tuple with the VoterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoterId

`func (o *PublicPollVote) SetVoterId(v string)`

SetVoterId sets VoterId field to given value.


### GetOptionId

`func (o *PublicPollVote) GetOptionId() string`

GetOptionId returns the OptionId field if non-nil, zero value otherwise.

### GetOptionIdOk

`func (o *PublicPollVote) GetOptionIdOk() (*string, bool)`

GetOptionIdOk returns a tuple with the OptionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionId

`func (o *PublicPollVote) SetOptionId(v string)`

SetOptionId sets OptionId field to given value.


### GetCreatedAt

`func (o *PublicPollVote) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PublicPollVote) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PublicPollVote) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *PublicPollVote) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *PublicPollVote) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *PublicPollVote) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *PublicPollVote) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


