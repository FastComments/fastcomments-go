# VotePollResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Poll** | [**CommentPoll**](CommentPoll.md) |  | 
**MyPollVotes** | **[]string** |  | 
**VoterId** | **string** |  | 

## Methods

### NewVotePollResponse

`func NewVotePollResponse(status APIStatus, poll CommentPoll, myPollVotes []string, voterId string, ) *VotePollResponse`

NewVotePollResponse instantiates a new VotePollResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVotePollResponseWithDefaults

`func NewVotePollResponseWithDefaults() *VotePollResponse`

NewVotePollResponseWithDefaults instantiates a new VotePollResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *VotePollResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *VotePollResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *VotePollResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPoll

`func (o *VotePollResponse) GetPoll() CommentPoll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *VotePollResponse) GetPollOk() (*CommentPoll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *VotePollResponse) SetPoll(v CommentPoll)`

SetPoll sets Poll field to given value.


### GetMyPollVotes

`func (o *VotePollResponse) GetMyPollVotes() []string`

GetMyPollVotes returns the MyPollVotes field if non-nil, zero value otherwise.

### GetMyPollVotesOk

`func (o *VotePollResponse) GetMyPollVotesOk() (*[]string, bool)`

GetMyPollVotesOk returns a tuple with the MyPollVotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMyPollVotes

`func (o *VotePollResponse) SetMyPollVotes(v []string)`

SetMyPollVotes sets MyPollVotes field to given value.


### GetVoterId

`func (o *VotePollResponse) GetVoterId() string`

GetVoterId returns the VoterId field if non-nil, zero value otherwise.

### GetVoterIdOk

`func (o *VotePollResponse) GetVoterIdOk() (*string, bool)`

GetVoterIdOk returns a tuple with the VoterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoterId

`func (o *VotePollResponse) SetVoterId(v string)`

SetVoterId sets VoterId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


