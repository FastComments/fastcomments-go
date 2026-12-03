# GetPollVoteResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**PollVote** | [**PublicPollVote**](PublicPollVote.md) |  | 

## Methods

### NewGetPollVoteResponse

`func NewGetPollVoteResponse(status APIStatus, pollVote PublicPollVote, ) *GetPollVoteResponse`

NewGetPollVoteResponse instantiates a new GetPollVoteResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPollVoteResponseWithDefaults

`func NewGetPollVoteResponseWithDefaults() *GetPollVoteResponse`

NewGetPollVoteResponseWithDefaults instantiates a new GetPollVoteResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetPollVoteResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetPollVoteResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetPollVoteResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPollVote

`func (o *GetPollVoteResponse) GetPollVote() PublicPollVote`

GetPollVote returns the PollVote field if non-nil, zero value otherwise.

### GetPollVoteOk

`func (o *GetPollVoteResponse) GetPollVoteOk() (*PublicPollVote, bool)`

GetPollVoteOk returns a tuple with the PollVote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPollVote

`func (o *GetPollVoteResponse) SetPollVote(v PublicPollVote)`

SetPollVote sets PollVote field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


