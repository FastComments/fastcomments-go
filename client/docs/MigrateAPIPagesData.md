# MigrateAPIPagesData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Migrations** | [**[]PageMigration**](PageMigration.md) | Run in the order given, so a -&gt; b then b -&gt; c works. At most 100. | 

## Methods

### NewMigrateAPIPagesData

`func NewMigrateAPIPagesData(migrations []PageMigration, ) *MigrateAPIPagesData`

NewMigrateAPIPagesData instantiates a new MigrateAPIPagesData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMigrateAPIPagesDataWithDefaults

`func NewMigrateAPIPagesDataWithDefaults() *MigrateAPIPagesData`

NewMigrateAPIPagesDataWithDefaults instantiates a new MigrateAPIPagesData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMigrations

`func (o *MigrateAPIPagesData) GetMigrations() []PageMigration`

GetMigrations returns the Migrations field if non-nil, zero value otherwise.

### GetMigrationsOk

`func (o *MigrateAPIPagesData) GetMigrationsOk() (*[]PageMigration, bool)`

GetMigrationsOk returns a tuple with the Migrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMigrations

`func (o *MigrateAPIPagesData) SetMigrations(v []PageMigration)`

SetMigrations sets Migrations field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


