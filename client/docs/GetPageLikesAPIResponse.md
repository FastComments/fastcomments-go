# GetPageLikesAPIResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reason** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**Users** | Pointer to [**[]PageReactUser**](PageReactUser.md) | Most recent first. Present when includeUserInfo is passed. Capped at 100 reacts. | [optional] 
**LikeCount** | Pointer to **int32** |  | [optional] 
**Status** | **string** |  | 

## Methods

### NewGetPageLikesAPIResponse

`func NewGetPageLikesAPIResponse(status string, ) *GetPageLikesAPIResponse`

NewGetPageLikesAPIResponse instantiates a new GetPageLikesAPIResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPageLikesAPIResponseWithDefaults

`func NewGetPageLikesAPIResponseWithDefaults() *GetPageLikesAPIResponse`

NewGetPageLikesAPIResponseWithDefaults instantiates a new GetPageLikesAPIResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReason

`func (o *GetPageLikesAPIResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *GetPageLikesAPIResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *GetPageLikesAPIResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *GetPageLikesAPIResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetCode

`func (o *GetPageLikesAPIResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetPageLikesAPIResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetPageLikesAPIResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetPageLikesAPIResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetUsers

`func (o *GetPageLikesAPIResponse) GetUsers() []PageReactUser`

GetUsers returns the Users field if non-nil, zero value otherwise.

### GetUsersOk

`func (o *GetPageLikesAPIResponse) GetUsersOk() (*[]PageReactUser, bool)`

GetUsersOk returns a tuple with the Users field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsers

`func (o *GetPageLikesAPIResponse) SetUsers(v []PageReactUser)`

SetUsers sets Users field to given value.

### HasUsers

`func (o *GetPageLikesAPIResponse) HasUsers() bool`

HasUsers returns a boolean if a field has been set.

### GetLikeCount

`func (o *GetPageLikesAPIResponse) GetLikeCount() int32`

GetLikeCount returns the LikeCount field if non-nil, zero value otherwise.

### GetLikeCountOk

`func (o *GetPageLikesAPIResponse) GetLikeCountOk() (*int32, bool)`

GetLikeCountOk returns a tuple with the LikeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLikeCount

`func (o *GetPageLikesAPIResponse) SetLikeCount(v int32)`

SetLikeCount sets LikeCount field to given value.

### HasLikeCount

`func (o *GetPageLikesAPIResponse) HasLikeCount() bool`

HasLikeCount returns a boolean if a field has been set.

### GetStatus

`func (o *GetPageLikesAPIResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetPageLikesAPIResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetPageLikesAPIResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


