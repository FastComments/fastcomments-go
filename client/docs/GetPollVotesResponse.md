# GetPollVotesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**PollVotes** | [**[]PublicPollVote**](PublicPollVote.md) |  | 

## Methods

### NewGetPollVotesResponse

`func NewGetPollVotesResponse(status APIStatus, pollVotes []PublicPollVote, ) *GetPollVotesResponse`

NewGetPollVotesResponse instantiates a new GetPollVotesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPollVotesResponseWithDefaults

`func NewGetPollVotesResponseWithDefaults() *GetPollVotesResponse`

NewGetPollVotesResponseWithDefaults instantiates a new GetPollVotesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetPollVotesResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetPollVotesResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetPollVotesResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPollVotes

`func (o *GetPollVotesResponse) GetPollVotes() []PublicPollVote`

GetPollVotes returns the PollVotes field if non-nil, zero value otherwise.

### GetPollVotesOk

`func (o *GetPollVotesResponse) GetPollVotesOk() (*[]PublicPollVote, bool)`

GetPollVotesOk returns a tuple with the PollVotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPollVotes

`func (o *GetPollVotesResponse) SetPollVotes(v []PublicPollVote)`

SetPollVotes sets PollVotes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


