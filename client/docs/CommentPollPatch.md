# CommentPollPatch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Question** | Pointer to **NullableString** |  | [optional] 
**Options** | Pointer to [**[]CommentPollPatchOptionsInner**](CommentPollPatchOptionsInner.md) |  | [optional] 
**ClosesAt** | Pointer to **NullableString** |  | [optional] 
**Privacy** | Pointer to **NullableInt32** |  | [optional] 
**RequireVoteToSeeResults** | Pointer to **NullableBool** |  | [optional] 

## Methods

### NewCommentPollPatch

`func NewCommentPollPatch() *CommentPollPatch`

NewCommentPollPatch instantiates a new CommentPollPatch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommentPollPatchWithDefaults

`func NewCommentPollPatchWithDefaults() *CommentPollPatch`

NewCommentPollPatchWithDefaults instantiates a new CommentPollPatch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuestion

`func (o *CommentPollPatch) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *CommentPollPatch) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *CommentPollPatch) SetQuestion(v string)`

SetQuestion sets Question field to given value.

### HasQuestion

`func (o *CommentPollPatch) HasQuestion() bool`

HasQuestion returns a boolean if a field has been set.

### SetQuestionNil

`func (o *CommentPollPatch) SetQuestionNil(b bool)`

 SetQuestionNil sets the value for Question to be an explicit nil

### UnsetQuestion
`func (o *CommentPollPatch) UnsetQuestion()`

UnsetQuestion ensures that no value is present for Question, not even an explicit nil
### GetOptions

`func (o *CommentPollPatch) GetOptions() []CommentPollPatchOptionsInner`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CommentPollPatch) GetOptionsOk() (*[]CommentPollPatchOptionsInner, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CommentPollPatch) SetOptions(v []CommentPollPatchOptionsInner)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CommentPollPatch) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### SetOptionsNil

`func (o *CommentPollPatch) SetOptionsNil(b bool)`

 SetOptionsNil sets the value for Options to be an explicit nil

### UnsetOptions
`func (o *CommentPollPatch) UnsetOptions()`

UnsetOptions ensures that no value is present for Options, not even an explicit nil
### GetClosesAt

`func (o *CommentPollPatch) GetClosesAt() string`

GetClosesAt returns the ClosesAt field if non-nil, zero value otherwise.

### GetClosesAtOk

`func (o *CommentPollPatch) GetClosesAtOk() (*string, bool)`

GetClosesAtOk returns a tuple with the ClosesAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosesAt

`func (o *CommentPollPatch) SetClosesAt(v string)`

SetClosesAt sets ClosesAt field to given value.

### HasClosesAt

`func (o *CommentPollPatch) HasClosesAt() bool`

HasClosesAt returns a boolean if a field has been set.

### SetClosesAtNil

`func (o *CommentPollPatch) SetClosesAtNil(b bool)`

 SetClosesAtNil sets the value for ClosesAt to be an explicit nil

### UnsetClosesAt
`func (o *CommentPollPatch) UnsetClosesAt()`

UnsetClosesAt ensures that no value is present for ClosesAt, not even an explicit nil
### GetPrivacy

`func (o *CommentPollPatch) GetPrivacy() int32`

GetPrivacy returns the Privacy field if non-nil, zero value otherwise.

### GetPrivacyOk

`func (o *CommentPollPatch) GetPrivacyOk() (*int32, bool)`

GetPrivacyOk returns a tuple with the Privacy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivacy

`func (o *CommentPollPatch) SetPrivacy(v int32)`

SetPrivacy sets Privacy field to given value.

### HasPrivacy

`func (o *CommentPollPatch) HasPrivacy() bool`

HasPrivacy returns a boolean if a field has been set.

### SetPrivacyNil

`func (o *CommentPollPatch) SetPrivacyNil(b bool)`

 SetPrivacyNil sets the value for Privacy to be an explicit nil

### UnsetPrivacy
`func (o *CommentPollPatch) UnsetPrivacy()`

UnsetPrivacy ensures that no value is present for Privacy, not even an explicit nil
### GetRequireVoteToSeeResults

`func (o *CommentPollPatch) GetRequireVoteToSeeResults() bool`

GetRequireVoteToSeeResults returns the RequireVoteToSeeResults field if non-nil, zero value otherwise.

### GetRequireVoteToSeeResultsOk

`func (o *CommentPollPatch) GetRequireVoteToSeeResultsOk() (*bool, bool)`

GetRequireVoteToSeeResultsOk returns a tuple with the RequireVoteToSeeResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireVoteToSeeResults

`func (o *CommentPollPatch) SetRequireVoteToSeeResults(v bool)`

SetRequireVoteToSeeResults sets RequireVoteToSeeResults field to given value.

### HasRequireVoteToSeeResults

`func (o *CommentPollPatch) HasRequireVoteToSeeResults() bool`

HasRequireVoteToSeeResults returns a boolean if a field has been set.

### SetRequireVoteToSeeResultsNil

`func (o *CommentPollPatch) SetRequireVoteToSeeResultsNil(b bool)`

 SetRequireVoteToSeeResultsNil sets the value for RequireVoteToSeeResults to be an explicit nil

### UnsetRequireVoteToSeeResults
`func (o *CommentPollPatch) UnsetRequireVoteToSeeResults()`

UnsetRequireVoteToSeeResults ensures that no value is present for RequireVoteToSeeResults, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


