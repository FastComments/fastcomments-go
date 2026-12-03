# PageMigrationUndoCounts

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Restored** | **int32** | Records put back to their pre-migration values. | 
**Skipped** | **int32** | Records left alone because they changed after the migration, or no longer exist. | 
**NotRestorable** | **int32** | Records a page merge or duplicate cleanup deleted during the migration. These cannot be brought back. | 

## Methods

### NewPageMigrationUndoCounts

`func NewPageMigrationUndoCounts(restored int32, skipped int32, notRestorable int32, ) *PageMigrationUndoCounts`

NewPageMigrationUndoCounts instantiates a new PageMigrationUndoCounts object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageMigrationUndoCountsWithDefaults

`func NewPageMigrationUndoCountsWithDefaults() *PageMigrationUndoCounts`

NewPageMigrationUndoCountsWithDefaults instantiates a new PageMigrationUndoCounts object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRestored

`func (o *PageMigrationUndoCounts) GetRestored() int32`

GetRestored returns the Restored field if non-nil, zero value otherwise.

### GetRestoredOk

`func (o *PageMigrationUndoCounts) GetRestoredOk() (*int32, bool)`

GetRestoredOk returns a tuple with the Restored field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestored

`func (o *PageMigrationUndoCounts) SetRestored(v int32)`

SetRestored sets Restored field to given value.


### GetSkipped

`func (o *PageMigrationUndoCounts) GetSkipped() int32`

GetSkipped returns the Skipped field if non-nil, zero value otherwise.

### GetSkippedOk

`func (o *PageMigrationUndoCounts) GetSkippedOk() (*int32, bool)`

GetSkippedOk returns a tuple with the Skipped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipped

`func (o *PageMigrationUndoCounts) SetSkipped(v int32)`

SetSkipped sets Skipped field to given value.


### GetNotRestorable

`func (o *PageMigrationUndoCounts) GetNotRestorable() int32`

GetNotRestorable returns the NotRestorable field if non-nil, zero value otherwise.

### GetNotRestorableOk

`func (o *PageMigrationUndoCounts) GetNotRestorableOk() (*int32, bool)`

GetNotRestorableOk returns a tuple with the NotRestorable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotRestorable

`func (o *PageMigrationUndoCounts) SetNotRestorable(v int32)`

SetNotRestorable sets NotRestorable field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


