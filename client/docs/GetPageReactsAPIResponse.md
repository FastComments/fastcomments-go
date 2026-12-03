# GetPageReactsAPIResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reason** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**Users** | Pointer to [**[]PageCustomReactUser**](PageCustomReactUser.md) | One entry per react, most recent first. Present when includeUserInfo is passed. Capped at 100 reacts. | [optional] 
**Counts** | Pointer to **map[string]float64** | Construct a type with a set of properties K of type T | [optional] 
**Status** | **string** |  | 

## Methods

### NewGetPageReactsAPIResponse

`func NewGetPageReactsAPIResponse(status string, ) *GetPageReactsAPIResponse`

NewGetPageReactsAPIResponse instantiates a new GetPageReactsAPIResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPageReactsAPIResponseWithDefaults

`func NewGetPageReactsAPIResponseWithDefaults() *GetPageReactsAPIResponse`

NewGetPageReactsAPIResponseWithDefaults instantiates a new GetPageReactsAPIResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReason

`func (o *GetPageReactsAPIResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *GetPageReactsAPIResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *GetPageReactsAPIResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *GetPageReactsAPIResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetCode

`func (o *GetPageReactsAPIResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetPageReactsAPIResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetPageReactsAPIResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetPageReactsAPIResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetUsers

`func (o *GetPageReactsAPIResponse) GetUsers() []PageCustomReactUser`

GetUsers returns the Users field if non-nil, zero value otherwise.

### GetUsersOk

`func (o *GetPageReactsAPIResponse) GetUsersOk() (*[]PageCustomReactUser, bool)`

GetUsersOk returns a tuple with the Users field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsers

`func (o *GetPageReactsAPIResponse) SetUsers(v []PageCustomReactUser)`

SetUsers sets Users field to given value.

### HasUsers

`func (o *GetPageReactsAPIResponse) HasUsers() bool`

HasUsers returns a boolean if a field has been set.

### GetCounts

`func (o *GetPageReactsAPIResponse) GetCounts() map[string]float64`

GetCounts returns the Counts field if non-nil, zero value otherwise.

### GetCountsOk

`func (o *GetPageReactsAPIResponse) GetCountsOk() (*map[string]float64, bool)`

GetCountsOk returns a tuple with the Counts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCounts

`func (o *GetPageReactsAPIResponse) SetCounts(v map[string]float64)`

SetCounts sets Counts field to given value.

### HasCounts

`func (o *GetPageReactsAPIResponse) HasCounts() bool`

HasCounts returns a boolean if a field has been set.

### GetStatus

`func (o *GetPageReactsAPIResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetPageReactsAPIResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetPageReactsAPIResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


