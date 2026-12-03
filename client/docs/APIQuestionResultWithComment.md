# APIQuestionResultWithComment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Comment** | Pointer to [**NullableAPIQuestionResultComment**](APIQuestionResultComment.md) | Null when the comment was deleted. | [optional] 
**Result** | [**APIQuestionResultValue**](APIQuestionResultValue.md) |  | 

## Methods

### NewAPIQuestionResultWithComment

`func NewAPIQuestionResultWithComment(result APIQuestionResultValue, ) *APIQuestionResultWithComment`

NewAPIQuestionResultWithComment instantiates a new APIQuestionResultWithComment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIQuestionResultWithCommentWithDefaults

`func NewAPIQuestionResultWithCommentWithDefaults() *APIQuestionResultWithComment`

NewAPIQuestionResultWithCommentWithDefaults instantiates a new APIQuestionResultWithComment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComment

`func (o *APIQuestionResultWithComment) GetComment() APIQuestionResultComment`

GetComment returns the Comment field if non-nil, zero value otherwise.

### GetCommentOk

`func (o *APIQuestionResultWithComment) GetCommentOk() (*APIQuestionResultComment, bool)`

GetCommentOk returns a tuple with the Comment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComment

`func (o *APIQuestionResultWithComment) SetComment(v APIQuestionResultComment)`

SetComment sets Comment field to given value.

### HasComment

`func (o *APIQuestionResultWithComment) HasComment() bool`

HasComment returns a boolean if a field has been set.

### SetCommentNil

`func (o *APIQuestionResultWithComment) SetCommentNil(b bool)`

 SetCommentNil sets the value for Comment to be an explicit nil

### UnsetComment
`func (o *APIQuestionResultWithComment) UnsetComment()`

UnsetComment ensures that no value is present for Comment, not even an explicit nil
### GetResult

`func (o *APIQuestionResultWithComment) GetResult() APIQuestionResultValue`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *APIQuestionResultWithComment) GetResultOk() (*APIQuestionResultValue, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *APIQuestionResultWithComment) SetResult(v APIQuestionResultValue)`

SetResult sets Result field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


