# PageMigrationSuccess

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** |  | 
**To** | **string** |  | 
**Type** | [**PageMigrationType**](PageMigrationType.md) |  | 
**Status** | [**APIStatus**](APIStatus.md) |  | 
**CommentsMigrated** | **int32** |  | 

## Methods

### NewPageMigrationSuccess

`func NewPageMigrationSuccess(from string, to string, type_ PageMigrationType, status APIStatus, commentsMigrated int32, ) *PageMigrationSuccess`

NewPageMigrationSuccess instantiates a new PageMigrationSuccess object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageMigrationSuccessWithDefaults

`func NewPageMigrationSuccessWithDefaults() *PageMigrationSuccess`

NewPageMigrationSuccessWithDefaults instantiates a new PageMigrationSuccess object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *PageMigrationSuccess) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *PageMigrationSuccess) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *PageMigrationSuccess) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *PageMigrationSuccess) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *PageMigrationSuccess) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *PageMigrationSuccess) SetTo(v string)`

SetTo sets To field to given value.


### GetType

`func (o *PageMigrationSuccess) GetType() PageMigrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PageMigrationSuccess) GetTypeOk() (*PageMigrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PageMigrationSuccess) SetType(v PageMigrationType)`

SetType sets Type field to given value.


### GetStatus

`func (o *PageMigrationSuccess) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageMigrationSuccess) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageMigrationSuccess) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetCommentsMigrated

`func (o *PageMigrationSuccess) GetCommentsMigrated() int32`

GetCommentsMigrated returns the CommentsMigrated field if non-nil, zero value otherwise.

### GetCommentsMigratedOk

`func (o *PageMigrationSuccess) GetCommentsMigratedOk() (*int32, bool)`

GetCommentsMigratedOk returns a tuple with the CommentsMigrated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentsMigrated

`func (o *PageMigrationSuccess) SetCommentsMigrated(v int32)`

SetCommentsMigrated sets CommentsMigrated field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


