# UpdateQuestionResultBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UrlId** | Pointer to **string** |  | [optional] 
**AnonUserId** | Pointer to **string** |  | [optional] 
**UserId** | Pointer to **string** |  | [optional] 
**Value** | Pointer to **float64** |  | [optional] 
**Values** | Pointer to **[]float64** | Selected option indexes for multi-choice questions. | [optional] 
**CommentId** | Pointer to **string** |  | [optional] 
**QuestionId** | Pointer to **string** |  | [optional] 
**Meta** | Pointer to [**[]MetaItem**](MetaItem.md) |  | [optional] 

## Methods

### NewUpdateQuestionResultBody

`func NewUpdateQuestionResultBody() *UpdateQuestionResultBody`

NewUpdateQuestionResultBody instantiates a new UpdateQuestionResultBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateQuestionResultBodyWithDefaults

`func NewUpdateQuestionResultBodyWithDefaults() *UpdateQuestionResultBody`

NewUpdateQuestionResultBodyWithDefaults instantiates a new UpdateQuestionResultBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrlId

`func (o *UpdateQuestionResultBody) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *UpdateQuestionResultBody) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *UpdateQuestionResultBody) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *UpdateQuestionResultBody) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### GetAnonUserId

`func (o *UpdateQuestionResultBody) GetAnonUserId() string`

GetAnonUserId returns the AnonUserId field if non-nil, zero value otherwise.

### GetAnonUserIdOk

`func (o *UpdateQuestionResultBody) GetAnonUserIdOk() (*string, bool)`

GetAnonUserIdOk returns a tuple with the AnonUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonUserId

`func (o *UpdateQuestionResultBody) SetAnonUserId(v string)`

SetAnonUserId sets AnonUserId field to given value.

### HasAnonUserId

`func (o *UpdateQuestionResultBody) HasAnonUserId() bool`

HasAnonUserId returns a boolean if a field has been set.

### GetUserId

`func (o *UpdateQuestionResultBody) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *UpdateQuestionResultBody) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *UpdateQuestionResultBody) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *UpdateQuestionResultBody) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetValue

`func (o *UpdateQuestionResultBody) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *UpdateQuestionResultBody) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *UpdateQuestionResultBody) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *UpdateQuestionResultBody) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetValues

`func (o *UpdateQuestionResultBody) GetValues() []float64`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *UpdateQuestionResultBody) GetValuesOk() (*[]float64, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *UpdateQuestionResultBody) SetValues(v []float64)`

SetValues sets Values field to given value.

### HasValues

`func (o *UpdateQuestionResultBody) HasValues() bool`

HasValues returns a boolean if a field has been set.

### GetCommentId

`func (o *UpdateQuestionResultBody) GetCommentId() string`

GetCommentId returns the CommentId field if non-nil, zero value otherwise.

### GetCommentIdOk

`func (o *UpdateQuestionResultBody) GetCommentIdOk() (*string, bool)`

GetCommentIdOk returns a tuple with the CommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentId

`func (o *UpdateQuestionResultBody) SetCommentId(v string)`

SetCommentId sets CommentId field to given value.

### HasCommentId

`func (o *UpdateQuestionResultBody) HasCommentId() bool`

HasCommentId returns a boolean if a field has been set.

### GetQuestionId

`func (o *UpdateQuestionResultBody) GetQuestionId() string`

GetQuestionId returns the QuestionId field if non-nil, zero value otherwise.

### GetQuestionIdOk

`func (o *UpdateQuestionResultBody) GetQuestionIdOk() (*string, bool)`

GetQuestionIdOk returns a tuple with the QuestionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestionId

`func (o *UpdateQuestionResultBody) SetQuestionId(v string)`

SetQuestionId sets QuestionId field to given value.

### HasQuestionId

`func (o *UpdateQuestionResultBody) HasQuestionId() bool`

HasQuestionId returns a boolean if a field has been set.

### GetMeta

`func (o *UpdateQuestionResultBody) GetMeta() []MetaItem`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *UpdateQuestionResultBody) GetMetaOk() (*[]MetaItem, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *UpdateQuestionResultBody) SetMeta(v []MetaItem)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *UpdateQuestionResultBody) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### SetMetaNil

`func (o *UpdateQuestionResultBody) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *UpdateQuestionResultBody) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


