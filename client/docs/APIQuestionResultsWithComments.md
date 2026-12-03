# APIQuestionResultsWithComments

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | [**[]APIQuestionResultWithComment**](APIQuestionResultWithComment.md) |  | 
**CreatedAt** | **time.Time** |  | 

## Methods

### NewAPIQuestionResultsWithComments

`func NewAPIQuestionResultsWithComments(results []APIQuestionResultWithComment, createdAt time.Time, ) *APIQuestionResultsWithComments`

NewAPIQuestionResultsWithComments instantiates a new APIQuestionResultsWithComments object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIQuestionResultsWithCommentsWithDefaults

`func NewAPIQuestionResultsWithCommentsWithDefaults() *APIQuestionResultsWithComments`

NewAPIQuestionResultsWithCommentsWithDefaults instantiates a new APIQuestionResultsWithComments object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *APIQuestionResultsWithComments) GetResults() []APIQuestionResultWithComment`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *APIQuestionResultsWithComments) GetResultsOk() (*[]APIQuestionResultWithComment, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *APIQuestionResultsWithComments) SetResults(v []APIQuestionResultWithComment)`

SetResults sets Results field to given value.


### GetCreatedAt

`func (o *APIQuestionResultsWithComments) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIQuestionResultsWithComments) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIQuestionResultsWithComments) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


