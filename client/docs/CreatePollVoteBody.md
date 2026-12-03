# CreatePollVoteBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CommentId** | **string** |  | 
**OptionId** | **string** |  | 
**UserId** | Pointer to **string** |  | [optional] 
**AnonUserId** | Pointer to **string** |  | [optional] 
**Ip** | Pointer to **string** |  | [optional] 

## Methods

### NewCreatePollVoteBody

`func NewCreatePollVoteBody(commentId string, optionId string, ) *CreatePollVoteBody`

NewCreatePollVoteBody instantiates a new CreatePollVoteBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePollVoteBodyWithDefaults

`func NewCreatePollVoteBodyWithDefaults() *CreatePollVoteBody`

NewCreatePollVoteBodyWithDefaults instantiates a new CreatePollVoteBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommentId

`func (o *CreatePollVoteBody) GetCommentId() string`

GetCommentId returns the CommentId field if non-nil, zero value otherwise.

### GetCommentIdOk

`func (o *CreatePollVoteBody) GetCommentIdOk() (*string, bool)`

GetCommentIdOk returns a tuple with the CommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentId

`func (o *CreatePollVoteBody) SetCommentId(v string)`

SetCommentId sets CommentId field to given value.


### GetOptionId

`func (o *CreatePollVoteBody) GetOptionId() string`

GetOptionId returns the OptionId field if non-nil, zero value otherwise.

### GetOptionIdOk

`func (o *CreatePollVoteBody) GetOptionIdOk() (*string, bool)`

GetOptionIdOk returns a tuple with the OptionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionId

`func (o *CreatePollVoteBody) SetOptionId(v string)`

SetOptionId sets OptionId field to given value.


### GetUserId

`func (o *CreatePollVoteBody) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *CreatePollVoteBody) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *CreatePollVoteBody) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *CreatePollVoteBody) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetAnonUserId

`func (o *CreatePollVoteBody) GetAnonUserId() string`

GetAnonUserId returns the AnonUserId field if non-nil, zero value otherwise.

### GetAnonUserIdOk

`func (o *CreatePollVoteBody) GetAnonUserIdOk() (*string, bool)`

GetAnonUserIdOk returns a tuple with the AnonUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonUserId

`func (o *CreatePollVoteBody) SetAnonUserId(v string)`

SetAnonUserId sets AnonUserId field to given value.

### HasAnonUserId

`func (o *CreatePollVoteBody) HasAnonUserId() bool`

HasAnonUserId returns a boolean if a field has been set.

### GetIp

`func (o *CreatePollVoteBody) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *CreatePollVoteBody) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *CreatePollVoteBody) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *CreatePollVoteBody) HasIp() bool`

HasIp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


