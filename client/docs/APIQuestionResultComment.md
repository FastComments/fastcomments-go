# APIQuestionResultComment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**CommenterName** | Pointer to **NullableString** |  | [optional] 
**UserId** | Pointer to **NullableString** |  | [optional] 
**Date** | Pointer to **NullableTime** |  | [optional] 
**CommentHTML** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewAPIQuestionResultComment

`func NewAPIQuestionResultComment(id string, ) *APIQuestionResultComment`

NewAPIQuestionResultComment instantiates a new APIQuestionResultComment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIQuestionResultCommentWithDefaults

`func NewAPIQuestionResultCommentWithDefaults() *APIQuestionResultComment`

NewAPIQuestionResultCommentWithDefaults instantiates a new APIQuestionResultComment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIQuestionResultComment) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIQuestionResultComment) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIQuestionResultComment) SetId(v string)`

SetId sets Id field to given value.


### GetCommenterName

`func (o *APIQuestionResultComment) GetCommenterName() string`

GetCommenterName returns the CommenterName field if non-nil, zero value otherwise.

### GetCommenterNameOk

`func (o *APIQuestionResultComment) GetCommenterNameOk() (*string, bool)`

GetCommenterNameOk returns a tuple with the CommenterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommenterName

`func (o *APIQuestionResultComment) SetCommenterName(v string)`

SetCommenterName sets CommenterName field to given value.

### HasCommenterName

`func (o *APIQuestionResultComment) HasCommenterName() bool`

HasCommenterName returns a boolean if a field has been set.

### SetCommenterNameNil

`func (o *APIQuestionResultComment) SetCommenterNameNil(b bool)`

 SetCommenterNameNil sets the value for CommenterName to be an explicit nil

### UnsetCommenterName
`func (o *APIQuestionResultComment) UnsetCommenterName()`

UnsetCommenterName ensures that no value is present for CommenterName, not even an explicit nil
### GetUserId

`func (o *APIQuestionResultComment) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIQuestionResultComment) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIQuestionResultComment) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *APIQuestionResultComment) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *APIQuestionResultComment) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *APIQuestionResultComment) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetDate

`func (o *APIQuestionResultComment) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *APIQuestionResultComment) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *APIQuestionResultComment) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *APIQuestionResultComment) HasDate() bool`

HasDate returns a boolean if a field has been set.

### SetDateNil

`func (o *APIQuestionResultComment) SetDateNil(b bool)`

 SetDateNil sets the value for Date to be an explicit nil

### UnsetDate
`func (o *APIQuestionResultComment) UnsetDate()`

UnsetDate ensures that no value is present for Date, not even an explicit nil
### GetCommentHTML

`func (o *APIQuestionResultComment) GetCommentHTML() string`

GetCommentHTML returns the CommentHTML field if non-nil, zero value otherwise.

### GetCommentHTMLOk

`func (o *APIQuestionResultComment) GetCommentHTMLOk() (*string, bool)`

GetCommentHTMLOk returns a tuple with the CommentHTML field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentHTML

`func (o *APIQuestionResultComment) SetCommentHTML(v string)`

SetCommentHTML sets CommentHTML field to given value.

### HasCommentHTML

`func (o *APIQuestionResultComment) HasCommentHTML() bool`

HasCommentHTML returns a boolean if a field has been set.

### SetCommentHTMLNil

`func (o *APIQuestionResultComment) SetCommentHTMLNil(b bool)`

 SetCommentHTMLNil sets the value for CommentHTML to be an explicit nil

### UnsetCommentHTML
`func (o *APIQuestionResultComment) UnsetCommentHTML()`

UnsetCommentHTML ensures that no value is present for CommentHTML, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


