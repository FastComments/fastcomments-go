# APIQuestionResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**UrlId** | Pointer to **NullableString** |  | [optional] 
**AnonUserId** | Pointer to **NullableString** |  | [optional] 
**UserId** | Pointer to **NullableString** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**Value** | Pointer to **NullableInt32** | The answer. For multi-choice questions this is the number of selected options and the options are in values. | [optional] 
**Values** | Pointer to **[]float64** | Selected option indexes, multi-choice questions only. | [optional] 
**CommentId** | Pointer to **NullableString** |  | [optional] 
**QuestionId** | **string** |  | 
**Meta** | Pointer to [**[]MetaItem**](MetaItem.md) |  | [optional] 

## Methods

### NewAPIQuestionResult

`func NewAPIQuestionResult(id string, tenantId string, questionId string, ) *APIQuestionResult`

NewAPIQuestionResult instantiates a new APIQuestionResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIQuestionResultWithDefaults

`func NewAPIQuestionResultWithDefaults() *APIQuestionResult`

NewAPIQuestionResultWithDefaults instantiates a new APIQuestionResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIQuestionResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIQuestionResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIQuestionResult) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIQuestionResult) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIQuestionResult) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIQuestionResult) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetUrlId

`func (o *APIQuestionResult) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *APIQuestionResult) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *APIQuestionResult) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *APIQuestionResult) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### SetUrlIdNil

`func (o *APIQuestionResult) SetUrlIdNil(b bool)`

 SetUrlIdNil sets the value for UrlId to be an explicit nil

### UnsetUrlId
`func (o *APIQuestionResult) UnsetUrlId()`

UnsetUrlId ensures that no value is present for UrlId, not even an explicit nil
### GetAnonUserId

`func (o *APIQuestionResult) GetAnonUserId() string`

GetAnonUserId returns the AnonUserId field if non-nil, zero value otherwise.

### GetAnonUserIdOk

`func (o *APIQuestionResult) GetAnonUserIdOk() (*string, bool)`

GetAnonUserIdOk returns a tuple with the AnonUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonUserId

`func (o *APIQuestionResult) SetAnonUserId(v string)`

SetAnonUserId sets AnonUserId field to given value.

### HasAnonUserId

`func (o *APIQuestionResult) HasAnonUserId() bool`

HasAnonUserId returns a boolean if a field has been set.

### SetAnonUserIdNil

`func (o *APIQuestionResult) SetAnonUserIdNil(b bool)`

 SetAnonUserIdNil sets the value for AnonUserId to be an explicit nil

### UnsetAnonUserId
`func (o *APIQuestionResult) UnsetAnonUserId()`

UnsetAnonUserId ensures that no value is present for AnonUserId, not even an explicit nil
### GetUserId

`func (o *APIQuestionResult) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIQuestionResult) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIQuestionResult) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *APIQuestionResult) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *APIQuestionResult) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *APIQuestionResult) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetCreatedAt

`func (o *APIQuestionResult) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIQuestionResult) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIQuestionResult) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APIQuestionResult) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APIQuestionResult) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APIQuestionResult) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetValue

`func (o *APIQuestionResult) GetValue() int32`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *APIQuestionResult) GetValueOk() (*int32, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *APIQuestionResult) SetValue(v int32)`

SetValue sets Value field to given value.

### HasValue

`func (o *APIQuestionResult) HasValue() bool`

HasValue returns a boolean if a field has been set.

### SetValueNil

`func (o *APIQuestionResult) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *APIQuestionResult) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil
### GetValues

`func (o *APIQuestionResult) GetValues() []float64`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *APIQuestionResult) GetValuesOk() (*[]float64, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *APIQuestionResult) SetValues(v []float64)`

SetValues sets Values field to given value.

### HasValues

`func (o *APIQuestionResult) HasValues() bool`

HasValues returns a boolean if a field has been set.

### SetValuesNil

`func (o *APIQuestionResult) SetValuesNil(b bool)`

 SetValuesNil sets the value for Values to be an explicit nil

### UnsetValues
`func (o *APIQuestionResult) UnsetValues()`

UnsetValues ensures that no value is present for Values, not even an explicit nil
### GetCommentId

`func (o *APIQuestionResult) GetCommentId() string`

GetCommentId returns the CommentId field if non-nil, zero value otherwise.

### GetCommentIdOk

`func (o *APIQuestionResult) GetCommentIdOk() (*string, bool)`

GetCommentIdOk returns a tuple with the CommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentId

`func (o *APIQuestionResult) SetCommentId(v string)`

SetCommentId sets CommentId field to given value.

### HasCommentId

`func (o *APIQuestionResult) HasCommentId() bool`

HasCommentId returns a boolean if a field has been set.

### SetCommentIdNil

`func (o *APIQuestionResult) SetCommentIdNil(b bool)`

 SetCommentIdNil sets the value for CommentId to be an explicit nil

### UnsetCommentId
`func (o *APIQuestionResult) UnsetCommentId()`

UnsetCommentId ensures that no value is present for CommentId, not even an explicit nil
### GetQuestionId

`func (o *APIQuestionResult) GetQuestionId() string`

GetQuestionId returns the QuestionId field if non-nil, zero value otherwise.

### GetQuestionIdOk

`func (o *APIQuestionResult) GetQuestionIdOk() (*string, bool)`

GetQuestionIdOk returns a tuple with the QuestionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestionId

`func (o *APIQuestionResult) SetQuestionId(v string)`

SetQuestionId sets QuestionId field to given value.


### GetMeta

`func (o *APIQuestionResult) GetMeta() []MetaItem`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *APIQuestionResult) GetMetaOk() (*[]MetaItem, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *APIQuestionResult) SetMeta(v []MetaItem)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *APIQuestionResult) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### SetMetaNil

`func (o *APIQuestionResult) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *APIQuestionResult) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


