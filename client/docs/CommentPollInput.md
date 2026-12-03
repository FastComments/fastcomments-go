# CommentPollInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Question** | **string** |  | 
**Options** | **[]string** |  | 
**ClosesAt** | Pointer to **NullableString** |  | [optional] 
**Privacy** | Pointer to **NullableInt32** |  | [optional] 
**RequireVoteToSeeResults** | Pointer to **NullableBool** |  | [optional] 

## Methods

### NewCommentPollInput

`func NewCommentPollInput(question string, options []string, ) *CommentPollInput`

NewCommentPollInput instantiates a new CommentPollInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommentPollInputWithDefaults

`func NewCommentPollInputWithDefaults() *CommentPollInput`

NewCommentPollInputWithDefaults instantiates a new CommentPollInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuestion

`func (o *CommentPollInput) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *CommentPollInput) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *CommentPollInput) SetQuestion(v string)`

SetQuestion sets Question field to given value.


### GetOptions

`func (o *CommentPollInput) GetOptions() []string`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CommentPollInput) GetOptionsOk() (*[]string, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CommentPollInput) SetOptions(v []string)`

SetOptions sets Options field to given value.


### GetClosesAt

`func (o *CommentPollInput) GetClosesAt() string`

GetClosesAt returns the ClosesAt field if non-nil, zero value otherwise.

### GetClosesAtOk

`func (o *CommentPollInput) GetClosesAtOk() (*string, bool)`

GetClosesAtOk returns a tuple with the ClosesAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosesAt

`func (o *CommentPollInput) SetClosesAt(v string)`

SetClosesAt sets ClosesAt field to given value.

### HasClosesAt

`func (o *CommentPollInput) HasClosesAt() bool`

HasClosesAt returns a boolean if a field has been set.

### SetClosesAtNil

`func (o *CommentPollInput) SetClosesAtNil(b bool)`

 SetClosesAtNil sets the value for ClosesAt to be an explicit nil

### UnsetClosesAt
`func (o *CommentPollInput) UnsetClosesAt()`

UnsetClosesAt ensures that no value is present for ClosesAt, not even an explicit nil
### GetPrivacy

`func (o *CommentPollInput) GetPrivacy() int32`

GetPrivacy returns the Privacy field if non-nil, zero value otherwise.

### GetPrivacyOk

`func (o *CommentPollInput) GetPrivacyOk() (*int32, bool)`

GetPrivacyOk returns a tuple with the Privacy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivacy

`func (o *CommentPollInput) SetPrivacy(v int32)`

SetPrivacy sets Privacy field to given value.

### HasPrivacy

`func (o *CommentPollInput) HasPrivacy() bool`

HasPrivacy returns a boolean if a field has been set.

### SetPrivacyNil

`func (o *CommentPollInput) SetPrivacyNil(b bool)`

 SetPrivacyNil sets the value for Privacy to be an explicit nil

### UnsetPrivacy
`func (o *CommentPollInput) UnsetPrivacy()`

UnsetPrivacy ensures that no value is present for Privacy, not even an explicit nil
### GetRequireVoteToSeeResults

`func (o *CommentPollInput) GetRequireVoteToSeeResults() bool`

GetRequireVoteToSeeResults returns the RequireVoteToSeeResults field if non-nil, zero value otherwise.

### GetRequireVoteToSeeResultsOk

`func (o *CommentPollInput) GetRequireVoteToSeeResultsOk() (*bool, bool)`

GetRequireVoteToSeeResultsOk returns a tuple with the RequireVoteToSeeResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireVoteToSeeResults

`func (o *CommentPollInput) SetRequireVoteToSeeResults(v bool)`

SetRequireVoteToSeeResults sets RequireVoteToSeeResults field to given value.

### HasRequireVoteToSeeResults

`func (o *CommentPollInput) HasRequireVoteToSeeResults() bool`

HasRequireVoteToSeeResults returns a boolean if a field has been set.

### SetRequireVoteToSeeResultsNil

`func (o *CommentPollInput) SetRequireVoteToSeeResultsNil(b bool)`

 SetRequireVoteToSeeResultsNil sets the value for RequireVoteToSeeResults to be an explicit nil

### UnsetRequireVoteToSeeResults
`func (o *CommentPollInput) UnsetRequireVoteToSeeResults()`

UnsetRequireVoteToSeeResults ensures that no value is present for RequireVoteToSeeResults, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


