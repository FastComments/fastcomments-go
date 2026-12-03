# PageMigration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** |  | 
**To** | **string** |  | 
**Type** | [**PageMigrationType**](PageMigrationType.md) |  | 

## Methods

### NewPageMigration

`func NewPageMigration(from string, to string, type_ PageMigrationType, ) *PageMigration`

NewPageMigration instantiates a new PageMigration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageMigrationWithDefaults

`func NewPageMigrationWithDefaults() *PageMigration`

NewPageMigrationWithDefaults instantiates a new PageMigration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *PageMigration) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *PageMigration) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *PageMigration) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *PageMigration) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *PageMigration) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *PageMigration) SetTo(v string)`

SetTo sets To field to given value.


### GetType

`func (o *PageMigration) GetType() PageMigrationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PageMigration) GetTypeOk() (*PageMigrationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PageMigration) SetType(v PageMigrationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


