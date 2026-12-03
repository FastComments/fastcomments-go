# APIBatchJob

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PageMigrationUndoResult** | Pointer to [**PageMigrationUndoCounts**](PageMigrationUndoCounts.md) |  | [optional] 
**UndoId** | Pointer to **string** | migrate-pages: set once the job has finished. Pass to POST /api/v1/pages/migrations/{undoId}/undo within 90 days. undo-page-migration: the migration being undone. | [optional] 
**PageMigrationResults** | Pointer to [**[]APIBatchJobPageMigrationResultsInner**](APIBatchJobPageMigrationResultsInner.md) | migrate-pages: one entry per finished migration, in request order. | [optional] 
**TotalCount** | Pointer to **int32** | Total work, when known up front. | [optional] 
**ProcessedCount** | **int32** | Work done so far. The unit depends on the type: migrations finished for migrate-pages, records restored for undo-page-migration, rows for imports and exports. | 
**CompletedAt** | Pointer to **time.Time** |  | [optional] 
**CreatedAt** | **time.Time** |  | 
**Status** | **string** | requested, running, success or failed. | 
**Type** | **string** | For example migrate-pages, undo-page-migration, export, import. | 
**Id** | **string** |  | 

## Methods

### NewAPIBatchJob

`func NewAPIBatchJob(processedCount int32, createdAt time.Time, status string, type_ string, id string, ) *APIBatchJob`

NewAPIBatchJob instantiates a new APIBatchJob object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIBatchJobWithDefaults

`func NewAPIBatchJobWithDefaults() *APIBatchJob`

NewAPIBatchJobWithDefaults instantiates a new APIBatchJob object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPageMigrationUndoResult

`func (o *APIBatchJob) GetPageMigrationUndoResult() PageMigrationUndoCounts`

GetPageMigrationUndoResult returns the PageMigrationUndoResult field if non-nil, zero value otherwise.

### GetPageMigrationUndoResultOk

`func (o *APIBatchJob) GetPageMigrationUndoResultOk() (*PageMigrationUndoCounts, bool)`

GetPageMigrationUndoResultOk returns a tuple with the PageMigrationUndoResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageMigrationUndoResult

`func (o *APIBatchJob) SetPageMigrationUndoResult(v PageMigrationUndoCounts)`

SetPageMigrationUndoResult sets PageMigrationUndoResult field to given value.

### HasPageMigrationUndoResult

`func (o *APIBatchJob) HasPageMigrationUndoResult() bool`

HasPageMigrationUndoResult returns a boolean if a field has been set.

### GetUndoId

`func (o *APIBatchJob) GetUndoId() string`

GetUndoId returns the UndoId field if non-nil, zero value otherwise.

### GetUndoIdOk

`func (o *APIBatchJob) GetUndoIdOk() (*string, bool)`

GetUndoIdOk returns a tuple with the UndoId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUndoId

`func (o *APIBatchJob) SetUndoId(v string)`

SetUndoId sets UndoId field to given value.

### HasUndoId

`func (o *APIBatchJob) HasUndoId() bool`

HasUndoId returns a boolean if a field has been set.

### GetPageMigrationResults

`func (o *APIBatchJob) GetPageMigrationResults() []APIBatchJobPageMigrationResultsInner`

GetPageMigrationResults returns the PageMigrationResults field if non-nil, zero value otherwise.

### GetPageMigrationResultsOk

`func (o *APIBatchJob) GetPageMigrationResultsOk() (*[]APIBatchJobPageMigrationResultsInner, bool)`

GetPageMigrationResultsOk returns a tuple with the PageMigrationResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageMigrationResults

`func (o *APIBatchJob) SetPageMigrationResults(v []APIBatchJobPageMigrationResultsInner)`

SetPageMigrationResults sets PageMigrationResults field to given value.

### HasPageMigrationResults

`func (o *APIBatchJob) HasPageMigrationResults() bool`

HasPageMigrationResults returns a boolean if a field has been set.

### GetTotalCount

`func (o *APIBatchJob) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *APIBatchJob) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *APIBatchJob) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *APIBatchJob) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetProcessedCount

`func (o *APIBatchJob) GetProcessedCount() int32`

GetProcessedCount returns the ProcessedCount field if non-nil, zero value otherwise.

### GetProcessedCountOk

`func (o *APIBatchJob) GetProcessedCountOk() (*int32, bool)`

GetProcessedCountOk returns a tuple with the ProcessedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedCount

`func (o *APIBatchJob) SetProcessedCount(v int32)`

SetProcessedCount sets ProcessedCount field to given value.


### GetCompletedAt

`func (o *APIBatchJob) GetCompletedAt() time.Time`

GetCompletedAt returns the CompletedAt field if non-nil, zero value otherwise.

### GetCompletedAtOk

`func (o *APIBatchJob) GetCompletedAtOk() (*time.Time, bool)`

GetCompletedAtOk returns a tuple with the CompletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletedAt

`func (o *APIBatchJob) SetCompletedAt(v time.Time)`

SetCompletedAt sets CompletedAt field to given value.

### HasCompletedAt

`func (o *APIBatchJob) HasCompletedAt() bool`

HasCompletedAt returns a boolean if a field has been set.

### GetCreatedAt

`func (o *APIBatchJob) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIBatchJob) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIBatchJob) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetStatus

`func (o *APIBatchJob) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *APIBatchJob) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *APIBatchJob) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetType

`func (o *APIBatchJob) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIBatchJob) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIBatchJob) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *APIBatchJob) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIBatchJob) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIBatchJob) SetId(v string)`

SetId sets Id field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


