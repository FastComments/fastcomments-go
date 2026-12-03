# GetPollVoterNamesSuccessResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Voters** | [**[]PollVoterEntry**](PollVoterEntry.md) |  | 
**Page** | **int32** |  | 
**PageSize** | **int32** |  | 
**Total** | **int32** |  | 
**HasMore** | **bool** |  | 

## Methods

### NewGetPollVoterNamesSuccessResponse

`func NewGetPollVoterNamesSuccessResponse(status APIStatus, voters []PollVoterEntry, page int32, pageSize int32, total int32, hasMore bool, ) *GetPollVoterNamesSuccessResponse`

NewGetPollVoterNamesSuccessResponse instantiates a new GetPollVoterNamesSuccessResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPollVoterNamesSuccessResponseWithDefaults

`func NewGetPollVoterNamesSuccessResponseWithDefaults() *GetPollVoterNamesSuccessResponse`

NewGetPollVoterNamesSuccessResponseWithDefaults instantiates a new GetPollVoterNamesSuccessResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetPollVoterNamesSuccessResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetPollVoterNamesSuccessResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetPollVoterNamesSuccessResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetVoters

`func (o *GetPollVoterNamesSuccessResponse) GetVoters() []PollVoterEntry`

GetVoters returns the Voters field if non-nil, zero value otherwise.

### GetVotersOk

`func (o *GetPollVoterNamesSuccessResponse) GetVotersOk() (*[]PollVoterEntry, bool)`

GetVotersOk returns a tuple with the Voters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoters

`func (o *GetPollVoterNamesSuccessResponse) SetVoters(v []PollVoterEntry)`

SetVoters sets Voters field to given value.


### GetPage

`func (o *GetPollVoterNamesSuccessResponse) GetPage() int32`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *GetPollVoterNamesSuccessResponse) GetPageOk() (*int32, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *GetPollVoterNamesSuccessResponse) SetPage(v int32)`

SetPage sets Page field to given value.


### GetPageSize

`func (o *GetPollVoterNamesSuccessResponse) GetPageSize() int32`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *GetPollVoterNamesSuccessResponse) GetPageSizeOk() (*int32, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *GetPollVoterNamesSuccessResponse) SetPageSize(v int32)`

SetPageSize sets PageSize field to given value.


### GetTotal

`func (o *GetPollVoterNamesSuccessResponse) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *GetPollVoterNamesSuccessResponse) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *GetPollVoterNamesSuccessResponse) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetHasMore

`func (o *GetPollVoterNamesSuccessResponse) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *GetPollVoterNamesSuccessResponse) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *GetPollVoterNamesSuccessResponse) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


