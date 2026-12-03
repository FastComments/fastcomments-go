# APIUserBadgeProgress

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**UserId** | **string** |  | 
**FirstCommentId** | Pointer to **NullableString** |  | [optional] 
**FirstCommentDate** | Pointer to **NullableInt64** |  | [optional] 
**AutoTrustFactor** | Pointer to **NullableFloat64** |  | [optional] 
**ManualTrustFactor** | Pointer to **NullableFloat64** |  | [optional] 
**Progress** | Pointer to **map[string]float64** | Construct a type with a set of properties K of type T | [optional] 

## Methods

### NewAPIUserBadgeProgress

`func NewAPIUserBadgeProgress(id string, tenantId string, userId string, ) *APIUserBadgeProgress`

NewAPIUserBadgeProgress instantiates a new APIUserBadgeProgress object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIUserBadgeProgressWithDefaults

`func NewAPIUserBadgeProgressWithDefaults() *APIUserBadgeProgress`

NewAPIUserBadgeProgressWithDefaults instantiates a new APIUserBadgeProgress object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIUserBadgeProgress) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIUserBadgeProgress) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIUserBadgeProgress) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIUserBadgeProgress) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIUserBadgeProgress) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIUserBadgeProgress) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetUserId

`func (o *APIUserBadgeProgress) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIUserBadgeProgress) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIUserBadgeProgress) SetUserId(v string)`

SetUserId sets UserId field to given value.


### GetFirstCommentId

`func (o *APIUserBadgeProgress) GetFirstCommentId() string`

GetFirstCommentId returns the FirstCommentId field if non-nil, zero value otherwise.

### GetFirstCommentIdOk

`func (o *APIUserBadgeProgress) GetFirstCommentIdOk() (*string, bool)`

GetFirstCommentIdOk returns a tuple with the FirstCommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstCommentId

`func (o *APIUserBadgeProgress) SetFirstCommentId(v string)`

SetFirstCommentId sets FirstCommentId field to given value.

### HasFirstCommentId

`func (o *APIUserBadgeProgress) HasFirstCommentId() bool`

HasFirstCommentId returns a boolean if a field has been set.

### SetFirstCommentIdNil

`func (o *APIUserBadgeProgress) SetFirstCommentIdNil(b bool)`

 SetFirstCommentIdNil sets the value for FirstCommentId to be an explicit nil

### UnsetFirstCommentId
`func (o *APIUserBadgeProgress) UnsetFirstCommentId()`

UnsetFirstCommentId ensures that no value is present for FirstCommentId, not even an explicit nil
### GetFirstCommentDate

`func (o *APIUserBadgeProgress) GetFirstCommentDate() int64`

GetFirstCommentDate returns the FirstCommentDate field if non-nil, zero value otherwise.

### GetFirstCommentDateOk

`func (o *APIUserBadgeProgress) GetFirstCommentDateOk() (*int64, bool)`

GetFirstCommentDateOk returns a tuple with the FirstCommentDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstCommentDate

`func (o *APIUserBadgeProgress) SetFirstCommentDate(v int64)`

SetFirstCommentDate sets FirstCommentDate field to given value.

### HasFirstCommentDate

`func (o *APIUserBadgeProgress) HasFirstCommentDate() bool`

HasFirstCommentDate returns a boolean if a field has been set.

### SetFirstCommentDateNil

`func (o *APIUserBadgeProgress) SetFirstCommentDateNil(b bool)`

 SetFirstCommentDateNil sets the value for FirstCommentDate to be an explicit nil

### UnsetFirstCommentDate
`func (o *APIUserBadgeProgress) UnsetFirstCommentDate()`

UnsetFirstCommentDate ensures that no value is present for FirstCommentDate, not even an explicit nil
### GetAutoTrustFactor

`func (o *APIUserBadgeProgress) GetAutoTrustFactor() float64`

GetAutoTrustFactor returns the AutoTrustFactor field if non-nil, zero value otherwise.

### GetAutoTrustFactorOk

`func (o *APIUserBadgeProgress) GetAutoTrustFactorOk() (*float64, bool)`

GetAutoTrustFactorOk returns a tuple with the AutoTrustFactor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoTrustFactor

`func (o *APIUserBadgeProgress) SetAutoTrustFactor(v float64)`

SetAutoTrustFactor sets AutoTrustFactor field to given value.

### HasAutoTrustFactor

`func (o *APIUserBadgeProgress) HasAutoTrustFactor() bool`

HasAutoTrustFactor returns a boolean if a field has been set.

### SetAutoTrustFactorNil

`func (o *APIUserBadgeProgress) SetAutoTrustFactorNil(b bool)`

 SetAutoTrustFactorNil sets the value for AutoTrustFactor to be an explicit nil

### UnsetAutoTrustFactor
`func (o *APIUserBadgeProgress) UnsetAutoTrustFactor()`

UnsetAutoTrustFactor ensures that no value is present for AutoTrustFactor, not even an explicit nil
### GetManualTrustFactor

`func (o *APIUserBadgeProgress) GetManualTrustFactor() float64`

GetManualTrustFactor returns the ManualTrustFactor field if non-nil, zero value otherwise.

### GetManualTrustFactorOk

`func (o *APIUserBadgeProgress) GetManualTrustFactorOk() (*float64, bool)`

GetManualTrustFactorOk returns a tuple with the ManualTrustFactor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManualTrustFactor

`func (o *APIUserBadgeProgress) SetManualTrustFactor(v float64)`

SetManualTrustFactor sets ManualTrustFactor field to given value.

### HasManualTrustFactor

`func (o *APIUserBadgeProgress) HasManualTrustFactor() bool`

HasManualTrustFactor returns a boolean if a field has been set.

### SetManualTrustFactorNil

`func (o *APIUserBadgeProgress) SetManualTrustFactorNil(b bool)`

 SetManualTrustFactorNil sets the value for ManualTrustFactor to be an explicit nil

### UnsetManualTrustFactor
`func (o *APIUserBadgeProgress) UnsetManualTrustFactor()`

UnsetManualTrustFactor ensures that no value is present for ManualTrustFactor, not even an explicit nil
### GetProgress

`func (o *APIUserBadgeProgress) GetProgress() map[string]float64`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *APIUserBadgeProgress) GetProgressOk() (*map[string]float64, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *APIUserBadgeProgress) SetProgress(v map[string]float64)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *APIUserBadgeProgress) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### SetProgressNil

`func (o *APIUserBadgeProgress) SetProgressNil(b bool)`

 SetProgressNil sets the value for Progress to be an explicit nil

### UnsetProgress
`func (o *APIUserBadgeProgress) UnsetProgress()`

UnsetProgress ensures that no value is present for Progress, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


