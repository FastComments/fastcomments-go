# PageMigrationFailure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** |  | 
**To** | **string** |  | 
**Type** | [**PageMigrationType**](PageMigrationType.md) |  | 
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Code** | **string** |  | 
**Reason** | **string** |  | 

## Methods

### NewPageMigrationFailure

`func NewPageMigrationFailure(from string, to string, type_ PageMigrationType, status APIStatus, code string, reason string, ) *PageMigrationFailure`

NewPageMigrationFailure instantiates a new PageMigrationFailure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageMigrationFailureWithDefaults

`func NewPageMigrationFailureWithDefaults() *PageMigrationFailure`

NewPageMigrationFailureWithDefaults instantiates a new PageMigrationFailure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *PageMigrationFailure) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *PageMigrationFailure) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *PageMigrationFailure) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *PageMigrationFailure) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *PageMigrationFailure) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *PageMigrationFailure) SetTo(v string)`

SetTo sets To field to given value.


### GetType

`func (o *PageMigrationFailure) GetType() PageMigrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PageMigrationFailure) GetTypeOk() (*PageMigrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PageMigrationFailure) SetType(v PageMigrationType)`

SetType sets Type field to given value.


### GetStatus

`func (o *PageMigrationFailure) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageMigrationFailure) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageMigrationFailure) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetCode

`func (o *PageMigrationFailure) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *PageMigrationFailure) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *PageMigrationFailure) SetCode(v string)`

SetCode sets Code field to given value.


### GetReason

`func (o *PageMigrationFailure) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *PageMigrationFailure) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *PageMigrationFailure) SetReason(v string)`

SetReason sets Reason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


