# SavePollResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Poll** | [**CommentPoll**](CommentPoll.md) |  | 

## Methods

### NewSavePollResponse

`func NewSavePollResponse(status APIStatus, poll CommentPoll, ) *SavePollResponse`

NewSavePollResponse instantiates a new SavePollResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSavePollResponseWithDefaults

`func NewSavePollResponseWithDefaults() *SavePollResponse`

NewSavePollResponseWithDefaults instantiates a new SavePollResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *SavePollResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SavePollResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SavePollResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPoll

`func (o *SavePollResponse) GetPoll() CommentPoll`

GetPoll returns the Poll field if non-nil, zero value otherwise.

### GetPollOk

`func (o *SavePollResponse) GetPollOk() (*CommentPoll, bool)`

GetPollOk returns a tuple with the Poll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoll

`func (o *SavePollResponse) SetPoll(v CommentPoll)`

SetPoll sets Poll field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


