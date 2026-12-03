# CommentPollUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Options** | [**[]CommentPollOption**](CommentPollOption.md) |  | 
**TotalVotes** | **int32** |  | 
**ClosesAt** | Pointer to **NullableTime** |  | [optional] 

## Methods

### NewCommentPollUpdate

`func NewCommentPollUpdate(options []CommentPollOption, totalVotes int32, ) *CommentPollUpdate`

NewCommentPollUpdate instantiates a new CommentPollUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommentPollUpdateWithDefaults

`func NewCommentPollUpdateWithDefaults() *CommentPollUpdate`

NewCommentPollUpdateWithDefaults instantiates a new CommentPollUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOptions

`func (o *CommentPollUpdate) GetOptions() []CommentPollOption`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CommentPollUpdate) GetOptionsOk() (*[]CommentPollOption, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CommentPollUpdate) SetOptions(v []CommentPollOption)`

SetOptions sets Options field to given value.


### GetTotalVotes

`func (o *CommentPollUpdate) GetTotalVotes() int32`

GetTotalVotes returns the TotalVotes field if non-nil, zero value otherwise.

### GetTotalVotesOk

`func (o *CommentPollUpdate) GetTotalVotesOk() (*int32, bool)`

GetTotalVotesOk returns a tuple with the TotalVotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalVotes

`func (o *CommentPollUpdate) SetTotalVotes(v int32)`

SetTotalVotes sets TotalVotes field to given value.


### GetClosesAt

`func (o *CommentPollUpdate) GetClosesAt() time.Time`

GetClosesAt returns the ClosesAt field if non-nil, zero value otherwise.

### GetClosesAtOk

`func (o *CommentPollUpdate) GetClosesAtOk() (*time.Time, bool)`

GetClosesAtOk returns a tuple with the ClosesAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosesAt

`func (o *CommentPollUpdate) SetClosesAt(v time.Time)`

SetClosesAt sets ClosesAt field to given value.

### HasClosesAt

`func (o *CommentPollUpdate) HasClosesAt() bool`

HasClosesAt returns a boolean if a field has been set.

### SetClosesAtNil

`func (o *CommentPollUpdate) SetClosesAtNil(b bool)`

 SetClosesAtNil sets the value for ClosesAt to be an explicit nil

### UnsetClosesAt
`func (o *CommentPollUpdate) UnsetClosesAt()`

UnsetClosesAt ensures that no value is present for ClosesAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


