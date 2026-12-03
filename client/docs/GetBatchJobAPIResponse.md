# GetBatchJobAPIResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reason** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**BatchJob** | Pointer to [**APIBatchJob**](APIBatchJob.md) |  | [optional] 
**Status** | **string** |  | 

## Methods

### NewGetBatchJobAPIResponse

`func NewGetBatchJobAPIResponse(status string, ) *GetBatchJobAPIResponse`

NewGetBatchJobAPIResponse instantiates a new GetBatchJobAPIResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetBatchJobAPIResponseWithDefaults

`func NewGetBatchJobAPIResponseWithDefaults() *GetBatchJobAPIResponse`

NewGetBatchJobAPIResponseWithDefaults instantiates a new GetBatchJobAPIResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReason

`func (o *GetBatchJobAPIResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *GetBatchJobAPIResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *GetBatchJobAPIResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *GetBatchJobAPIResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetCode

`func (o *GetBatchJobAPIResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetBatchJobAPIResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetBatchJobAPIResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetBatchJobAPIResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetBatchJob

`func (o *GetBatchJobAPIResponse) GetBatchJob() APIBatchJob`

GetBatchJob returns the BatchJob field if non-nil, zero value otherwise.

### GetBatchJobOk

`func (o *GetBatchJobAPIResponse) GetBatchJobOk() (*APIBatchJob, bool)`

GetBatchJobOk returns a tuple with the BatchJob field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchJob

`func (o *GetBatchJobAPIResponse) SetBatchJob(v APIBatchJob)`

SetBatchJob sets BatchJob field to given value.

### HasBatchJob

`func (o *GetBatchJobAPIResponse) HasBatchJob() bool`

HasBatchJob returns a boolean if a field has been set.

### GetStatus

`func (o *GetBatchJobAPIResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetBatchJobAPIResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetBatchJobAPIResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


