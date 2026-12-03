# QueuePageMigrationJobAPIResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reason** | Pointer to **string** |  | [optional] 
**Code** | Pointer to **string** |  | [optional] 
**BatchJobId** | Pointer to **string** | Poll GET /api/v1/batch-jobs/{batchJobId} for progress and the result. | [optional] 
**Status** | **string** |  | 

## Methods

### NewQueuePageMigrationJobAPIResponse

`func NewQueuePageMigrationJobAPIResponse(status string, ) *QueuePageMigrationJobAPIResponse`

NewQueuePageMigrationJobAPIResponse instantiates a new QueuePageMigrationJobAPIResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueuePageMigrationJobAPIResponseWithDefaults

`func NewQueuePageMigrationJobAPIResponseWithDefaults() *QueuePageMigrationJobAPIResponse`

NewQueuePageMigrationJobAPIResponseWithDefaults instantiates a new QueuePageMigrationJobAPIResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReason

`func (o *QueuePageMigrationJobAPIResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *QueuePageMigrationJobAPIResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *QueuePageMigrationJobAPIResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *QueuePageMigrationJobAPIResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetCode

`func (o *QueuePageMigrationJobAPIResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *QueuePageMigrationJobAPIResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *QueuePageMigrationJobAPIResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *QueuePageMigrationJobAPIResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetBatchJobId

`func (o *QueuePageMigrationJobAPIResponse) GetBatchJobId() string`

GetBatchJobId returns the BatchJobId field if non-nil, zero value otherwise.

### GetBatchJobIdOk

`func (o *QueuePageMigrationJobAPIResponse) GetBatchJobIdOk() (*string, bool)`

GetBatchJobIdOk returns a tuple with the BatchJobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchJobId

`func (o *QueuePageMigrationJobAPIResponse) SetBatchJobId(v string)`

SetBatchJobId sets BatchJobId field to given value.

### HasBatchJobId

`func (o *QueuePageMigrationJobAPIResponse) HasBatchJobId() bool`

HasBatchJobId returns a boolean if a field has been set.

### GetStatus

`func (o *QueuePageMigrationJobAPIResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *QueuePageMigrationJobAPIResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *QueuePageMigrationJobAPIResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


