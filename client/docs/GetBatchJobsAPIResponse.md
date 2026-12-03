# GetBatchJobsAPIResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reason** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**BatchJobs** | Pointer to [**[]APIBatchJob**](APIBatchJob.md) | Newest first, 100 per page. | [optional] 
**Status** | **string** |  | 

## Methods

### NewGetBatchJobsAPIResponse

`func NewGetBatchJobsAPIResponse(status string, ) *GetBatchJobsAPIResponse`

NewGetBatchJobsAPIResponse instantiates a new GetBatchJobsAPIResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetBatchJobsAPIResponseWithDefaults

`func NewGetBatchJobsAPIResponseWithDefaults() *GetBatchJobsAPIResponse`

NewGetBatchJobsAPIResponseWithDefaults instantiates a new GetBatchJobsAPIResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReason

`func (o *GetBatchJobsAPIResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *GetBatchJobsAPIResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *GetBatchJobsAPIResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *GetBatchJobsAPIResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetCode

`func (o *GetBatchJobsAPIResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetBatchJobsAPIResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetBatchJobsAPIResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetBatchJobsAPIResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetBatchJobs

`func (o *GetBatchJobsAPIResponse) GetBatchJobs() []APIBatchJob`

GetBatchJobs returns the BatchJobs field if non-nil, zero value otherwise.

### GetBatchJobsOk

`func (o *GetBatchJobsAPIResponse) GetBatchJobsOk() (*[]APIBatchJob, bool)`

GetBatchJobsOk returns a tuple with the BatchJobs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchJobs

`func (o *GetBatchJobsAPIResponse) SetBatchJobs(v []APIBatchJob)`

SetBatchJobs sets BatchJobs field to given value.

### HasBatchJobs

`func (o *GetBatchJobsAPIResponse) HasBatchJobs() bool`

HasBatchJobs returns a boolean if a field has been set.

### GetStatus

`func (o *GetBatchJobsAPIResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetBatchJobsAPIResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetBatchJobsAPIResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


