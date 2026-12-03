# PickCommentPollOptionsOrTotalVotesOrClosesAt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Options** | [**[]CommentPollOption**](CommentPollOption.md) |  | 
**TotalVotes** | **int32** |  | 
**ClosesAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewPickCommentPollOptionsOrTotalVotesOrClosesAt

`func NewPickCommentPollOptionsOrTotalVotesOrClosesAt(options []CommentPollOption, totalVotes int32, ) *PickCommentPollOptionsOrTotalVotesOrClosesAt`

NewPickCommentPollOptionsOrTotalVotesOrClosesAt instantiates a new PickCommentPollOptionsOrTotalVotesOrClosesAt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPickCommentPollOptionsOrTotalVotesOrClosesAtWithDefaults

`func NewPickCommentPollOptionsOrTotalVotesOrClosesAtWithDefaults() *PickCommentPollOptionsOrTotalVotesOrClosesAt`

NewPickCommentPollOptionsOrTotalVotesOrClosesAtWithDefaults instantiates a new PickCommentPollOptionsOrTotalVotesOrClosesAt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOptions

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) GetOptions() []CommentPollOption`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) GetOptionsOk() (*[]CommentPollOption, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) SetOptions(v []CommentPollOption)`

SetOptions sets Options field to given value.


### GetTotalVotes

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) GetTotalVotes() int32`

GetTotalVotes returns the TotalVotes field if non-nil, zero value otherwise.

### GetTotalVotesOk

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) GetTotalVotesOk() (*int32, bool)`

GetTotalVotesOk returns a tuple with the TotalVotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalVotes

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) SetTotalVotes(v int32)`

SetTotalVotes sets TotalVotes field to given value.


### GetClosesAt

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) GetClosesAt() time.Time`

GetClosesAt returns the ClosesAt field if non-nil, zero value otherwise.

### GetClosesAtOk

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) GetClosesAtOk() (*time.Time, bool)`

GetClosesAtOk returns a tuple with the ClosesAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClosesAt

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) SetClosesAt(v time.Time)`

SetClosesAt sets ClosesAt field to given value.

### HasClosesAt

`func (o *PickCommentPollOptionsOrTotalVotesOrClosesAt) HasClosesAt() bool`

HasClosesAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


