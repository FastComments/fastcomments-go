# CommentPoll

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Question** | **string** |  | 
**Options** | [**[]CommentPollOption**](CommentPollOption.md) |  | 
**TotalVotes** | **int32** |  | 
**ClosesAt** | Pointer to **NullableTime** |  | [optional] 
**Privacy** | Pointer to [**NullablePollPrivacy**](PollPrivacy.md) |  | [optional] 
**RequireVoteToSeeResults** | Pointer to **NullableBool** |  | [optional] 

## Methods

### NewCommentPoll

`func NewCommentPoll(question string, options []CommentPollOption, totalVotes int32, ) *CommentPoll`

NewCommentPoll instantiates a new CommentPoll object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommentPollWithDefaults

`func NewCommentPollWithDefaults() *CommentPoll`

NewCommentPollWithDefaults instantiates a new CommentPoll object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuestion

`func (o *CommentPoll) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *CommentPoll) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *CommentPoll) SetQuestion(v string)`

SetQuestion sets Question field to given value.


### GetOptions

`func (o *CommentPoll) GetOptions() []CommentPollOption`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CommentPoll) GetOptionsOk() (*[]CommentPollOption, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CommentPoll) SetOptions(v []CommentPollOption)`

SetOptions sets Options field to given value.


### GetTotalVotes

`func (o *CommentPoll) GetTotalVotes() int32`

GetTotalVotes returns the TotalVotes field if non-nil, zero value otherwise.

### GetTotalVotesOk

`func (o *CommentPoll) GetTotalVotesOk() (*int32, bool)`

GetTotalVotesOk returns a tuple with the TotalVotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalVotes

`func (o *CommentPoll) SetTotalVotes(v int32)`

SetTotalVotes sets TotalVotes field to given value.


### GetClosesAt

`func (o *CommentPoll) GetClosesAt() time.Time`

GetClosesAt returns the ClosesAt field if non-nil, zero value otherwise.

### GetClosesAtOk

`func (o *CommentPoll) GetClosesAtOk() (*time.Time, bool)`

GetClosesAtOk returns a tuple with the ClosesAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosesAt

`func (o *CommentPoll) SetClosesAt(v time.Time)`

SetClosesAt sets ClosesAt field to given value.

### HasClosesAt

`func (o *CommentPoll) HasClosesAt() bool`

HasClosesAt returns a boolean if a field has been set.

### SetClosesAtNil

`func (o *CommentPoll) SetClosesAtNil(b bool)`

 SetClosesAtNil sets the value for ClosesAt to be an explicit nil

### UnsetClosesAt
`func (o *CommentPoll) UnsetClosesAt()`

UnsetClosesAt ensures that no value is present for ClosesAt, not even an explicit nil
### GetPrivacy

`func (o *CommentPoll) GetPrivacy() PollPrivacy`

GetPrivacy returns the Privacy field if non-nil, zero value otherwise.

### GetPrivacyOk

`func (o *CommentPoll) GetPrivacyOk() (*PollPrivacy, bool)`

GetPrivacyOk returns a tuple with the Privacy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivacy

`func (o *CommentPoll) SetPrivacy(v PollPrivacy)`

SetPrivacy sets Privacy field to given value.

### HasPrivacy

`func (o *CommentPoll) HasPrivacy() bool`

HasPrivacy returns a boolean if a field has been set.

### SetPrivacyNil

`func (o *CommentPoll) SetPrivacyNil(b bool)`

 SetPrivacyNil sets the value for Privacy to be an explicit nil

### UnsetPrivacy
`func (o *CommentPoll) UnsetPrivacy()`

UnsetPrivacy ensures that no value is present for Privacy, not even an explicit nil
### GetRequireVoteToSeeResults

`func (o *CommentPoll) GetRequireVoteToSeeResults() bool`

GetRequireVoteToSeeResults returns the RequireVoteToSeeResults field if non-nil, zero value otherwise.

### GetRequireVoteToSeeResultsOk

`func (o *CommentPoll) GetRequireVoteToSeeResultsOk() (*bool, bool)`

GetRequireVoteToSeeResultsOk returns a tuple with the RequireVoteToSeeResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireVoteToSeeResults

`func (o *CommentPoll) SetRequireVoteToSeeResults(v bool)`

SetRequireVoteToSeeResults sets RequireVoteToSeeResults field to given value.

### HasRequireVoteToSeeResults

`func (o *CommentPoll) HasRequireVoteToSeeResults() bool`

HasRequireVoteToSeeResults returns a boolean if a field has been set.

### SetRequireVoteToSeeResultsNil

`func (o *CommentPoll) SetRequireVoteToSeeResultsNil(b bool)`

 SetRequireVoteToSeeResultsNil sets the value for RequireVoteToSeeResults to be an explicit nil

### UnsetRequireVoteToSeeResults
`func (o *CommentPoll) UnsetRequireVoteToSeeResults()`

UnsetRequireVoteToSeeResults ensures that no value is present for RequireVoteToSeeResults, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


