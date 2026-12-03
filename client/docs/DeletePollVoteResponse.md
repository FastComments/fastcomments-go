# DeletePollVoteResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Poll** | [**CommentPoll**](CommentPoll.md) |  | 

## Methods

### NewDeletePollVoteResponse

`func NewDeletePollVoteResponse(status APIStatus, poll CommentPoll, ) *DeletePollVoteResponse`

NewDeletePollVoteResponse instantiates a new DeletePollVoteResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeletePollVoteResponseWithDefaults

`func NewDeletePollVoteResponseWithDefaults() *DeletePollVoteResponse`

NewDeletePollVoteResponseWithDefaults instantiates a new DeletePollVoteResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *DeletePollVoteResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DeletePollVoteResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DeletePollVoteResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPoll

`func (o *DeletePollVoteResponse) GetPoll() CommentPoll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *DeletePollVoteResponse) GetPollOk() (*CommentPoll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *DeletePollVoteResponse) SetPoll(v CommentPoll)`

SetPoll sets Poll field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


