# CreatePollVoteResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**PollVote** | [**PublicPollVote**](PublicPollVote.md) |  | 
**Poll** | [**CommentPoll**](CommentPoll.md) |  | 

## Methods

### NewCreatePollVoteResponse

`func NewCreatePollVoteResponse(status APIStatus, pollVote PublicPollVote, poll CommentPoll, ) *CreatePollVoteResponse`

NewCreatePollVoteResponse instantiates a new CreatePollVoteResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePollVoteResponseWithDefaults

`func NewCreatePollVoteResponseWithDefaults() *CreatePollVoteResponse`

NewCreatePollVoteResponseWithDefaults instantiates a new CreatePollVoteResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *CreatePollVoteResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreatePollVoteResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreatePollVoteResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPollVote

`func (o *CreatePollVoteResponse) GetPollVote() PublicPollVote`

GetPollVote returns the PollVote field if non-nil, zero value otherwise.

### GetPollVoteOk

`func (o *CreatePollVoteResponse) GetPollVoteOk() (*PublicPollVote, bool)`

GetPollVoteOk returns a tuple with the PollVote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPollVote

`func (o *CreatePollVoteResponse) SetPollVote(v PublicPollVote)`

SetPollVote sets PollVote field to given value.


### GetPoll

`func (o *CreatePollVoteResponse) GetPoll() CommentPoll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *CreatePollVoteResponse) GetPollOk() (*CommentPoll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *CreatePollVoteResponse) SetPoll(v CommentPoll)`

SetPoll sets Poll field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


