# CommentPollPutInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Question** | **string** |  | 
**Options** | [**[]CommentPollOptionInput**](CommentPollOptionInput.md) |  | 
**ClosesAt** | Pointer to **NullableString** |  | [optional] 
**Privacy** | Pointer to **NullableInt32** |  | [optional] 
**RequireVoteToSeeResults** | Pointer to **NullableBool** |  | [optional] 

## Methods

### NewCommentPollPutInput

`func NewCommentPollPutInput(question string, options []CommentPollOptionInput, ) *CommentPollPutInput`

NewCommentPollPutInput instantiates a new CommentPollPutInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommentPollPutInputWithDefaults

`func NewCommentPollPutInputWithDefaults() *CommentPollPutInput`

NewCommentPollPutInputWithDefaults instantiates a new CommentPollPutInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuestion

`func (o *CommentPollPutInput) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *CommentPollPutInput) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *CommentPollPutInput) SetQuestion(v string)`

SetQuestion sets Question field to given value.


### GetOptions

`func (o *CommentPollPutInput) GetOptions() []CommentPollOptionInput`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CommentPollPutInput) GetOptionsOk() (*[]CommentPollOptionInput, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CommentPollPutInput) SetOptions(v []CommentPollOptionInput)`

SetOptions sets Options field to given value.


### GetClosesAt

`func (o *CommentPollPutInput) GetClosesAt() string`

GetClosesAt returns the ClosesAt field if non-nil, zero value otherwise.

### GetClosesAtOk

`func (o *CommentPollPutInput) GetClosesAtOk() (*string, bool)`

GetClosesAtOk returns a tuple with the ClosesAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosesAt

`func (o *CommentPollPutInput) SetClosesAt(v string)`

SetClosesAt sets ClosesAt field to given value.

### HasClosesAt

`func (o *CommentPollPutInput) HasClosesAt() bool`

HasClosesAt returns a boolean if a field has been set.

### SetClosesAtNil

`func (o *CommentPollPutInput) SetClosesAtNil(b bool)`

 SetClosesAtNil sets the value for ClosesAt to be an explicit nil

### UnsetClosesAt
`func (o *CommentPollPutInput) UnsetClosesAt()`

UnsetClosesAt ensures that no value is present for ClosesAt, not even an explicit nil
### GetPrivacy

`func (o *CommentPollPutInput) GetPrivacy() int32`

GetPrivacy returns the Privacy field if non-nil, zero value otherwise.

### GetPrivacyOk

`func (o *CommentPollPutInput) GetPrivacyOk() (*int32, bool)`

GetPrivacyOk returns a tuple with the Privacy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivacy

`func (o *CommentPollPutInput) SetPrivacy(v int32)`

SetPrivacy sets Privacy field to given value.

### HasPrivacy

`func (o *CommentPollPutInput) HasPrivacy() bool`

HasPrivacy returns a boolean if a field has been set.

### SetPrivacyNil

`func (o *CommentPollPutInput) SetPrivacyNil(b bool)`

 SetPrivacyNil sets the value for Privacy to be an explicit nil

### UnsetPrivacy
`func (o *CommentPollPutInput) UnsetPrivacy()`

UnsetPrivacy ensures that no value is present for Privacy, not even an explicit nil
### GetRequireVoteToSeeResults

`func (o *CommentPollPutInput) GetRequireVoteToSeeResults() bool`

GetRequireVoteToSeeResults returns the RequireVoteToSeeResults field if non-nil, zero value otherwise.

### GetRequireVoteToSeeResultsOk

`func (o *CommentPollPutInput) GetRequireVoteToSeeResultsOk() (*bool, bool)`

GetRequireVoteToSeeResultsOk returns a tuple with the RequireVoteToSeeResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireVoteToSeeResults

`func (o *CommentPollPutInput) SetRequireVoteToSeeResults(v bool)`

SetRequireVoteToSeeResults sets RequireVoteToSeeResults field to given value.

### HasRequireVoteToSeeResults

`func (o *CommentPollPutInput) HasRequireVoteToSeeResults() bool`

HasRequireVoteToSeeResults returns a boolean if a field has been set.

### SetRequireVoteToSeeResultsNil

`func (o *CommentPollPutInput) SetRequireVoteToSeeResultsNil(b bool)`

 SetRequireVoteToSeeResultsNil sets the value for RequireVoteToSeeResults to be an explicit nil

### UnsetRequireVoteToSeeResults
`func (o *CommentPollPutInput) UnsetRequireVoteToSeeResults()`

UnsetRequireVoteToSeeResults ensures that no value is present for RequireVoteToSeeResults, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


