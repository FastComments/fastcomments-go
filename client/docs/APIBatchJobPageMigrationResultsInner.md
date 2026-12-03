# APIBatchJobPageMigrationResultsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** |  | 
**To** | **string** |  | 
**Type** | [**PageMigrationType**](PageMigrationType.md) |  | 
**Status** | [**APIStatus**](APIStatus.md) |  | 
**CommentsMigrated** | **int32** |  | 
**Code** | **string** |  | 
**Reason** | **string** |  | 

## Methods

### NewAPIBatchJobPageMigrationResultsInner

`func NewAPIBatchJobPageMigrationResultsInner(from string, to string, type_ PageMigrationType, status APIStatus, commentsMigrated int32, code string, reason string, ) *APIBatchJobPageMigrationResultsInner`

NewAPIBatchJobPageMigrationResultsInner instantiates a new APIBatchJobPageMigrationResultsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIBatchJobPageMigrationResultsInnerWithDefaults

`func NewAPIBatchJobPageMigrationResultsInnerWithDefaults() *APIBatchJobPageMigrationResultsInner`

NewAPIBatchJobPageMigrationResultsInnerWithDefaults instantiates a new APIBatchJobPageMigrationResultsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *APIBatchJobPageMigrationResultsInner) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *APIBatchJobPageMigrationResultsInner) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *APIBatchJobPageMigrationResultsInner) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *APIBatchJobPageMigrationResultsInner) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *APIBatchJobPageMigrationResultsInner) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *APIBatchJobPageMigrationResultsInner) SetTo(v string)`

SetTo sets To field to given value.


### GetType

`func (o *APIBatchJobPageMigrationResultsInner) GetType() PageMigrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIBatchJobPageMigrationResultsInner) GetTypeOk() (*PageMigrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIBatchJobPageMigrationResultsInner) SetType(v PageMigrationType)`

SetType sets Type field to given value.


### GetStatus

`func (o *APIBatchJobPageMigrationResultsInner) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *APIBatchJobPageMigrationResultsInner) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *APIBatchJobPageMigrationResultsInner) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetCommentsMigrated

`func (o *APIBatchJobPageMigrationResultsInner) GetCommentsMigrated() int32`

GetCommentsMigrated returns the CommentsMigrated field if non-nil, zero value otherwise.

### GetCommentsMigratedOk

`func (o *APIBatchJobPageMigrationResultsInner) GetCommentsMigratedOk() (*int32, bool)`

GetCommentsMigratedOk returns a tuple with the CommentsMigrated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentsMigrated

`func (o *APIBatchJobPageMigrationResultsInner) SetCommentsMigrated(v int32)`

SetCommentsMigrated sets CommentsMigrated field to given value.


### GetCode

`func (o *APIBatchJobPageMigrationResultsInner) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *APIBatchJobPageMigrationResultsInner) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *APIBatchJobPageMigrationResultsInner) SetCode(v string)`

SetCode sets Code field to given value.


### GetReason

`func (o *APIBatchJobPageMigrationResultsInner) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *APIBatchJobPageMigrationResultsInner) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *APIBatchJobPageMigrationResultsInner) SetReason(v string)`

SetReason sets Reason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


