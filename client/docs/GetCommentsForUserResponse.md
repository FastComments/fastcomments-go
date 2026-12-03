# GetCommentsForUserResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** |  | 
**Code** | Pointer to **string** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 
**Comments** | [**[]PublicCommentWithPage**](PublicCommentWithPage.md) |  | 
**User** | Pointer to [**NullableUserSessionInfo**](UserSessionInfo.md) |  | [optional] 
**IncludesPastPages** | Pointer to **bool** |  | [optional] 
**IsDemo** | Pointer to **bool** |  | [optional] 
**CustomConfig** | Pointer to [**CustomConfigParameters**](CustomConfigParameters.md) |  | [optional] 
**CommentCount** | Pointer to **int32** |  | [optional] 
**IsWhiteLabeled** | Pointer to **bool** |  | [optional] 
**IsSiteAdmin** | Pointer to **bool** |  | [optional] 
**IsProd** | Pointer to **bool** |  | [optional] 
**IsCrawler** | Pointer to **bool** |  | [optional] 
**HasMore** | Pointer to **bool** |  | [optional] 
**ModeratingTenantIds** | Pointer to **[]string** |  | [optional] 

## Methods

### NewGetCommentsForUserResponse

`func NewGetCommentsForUserResponse(status string, comments []PublicCommentWithPage, ) *GetCommentsForUserResponse`

NewGetCommentsForUserResponse instantiates a new GetCommentsForUserResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCommentsForUserResponseWithDefaults

`func NewGetCommentsForUserResponseWithDefaults() *GetCommentsForUserResponse`

NewGetCommentsForUserResponseWithDefaults instantiates a new GetCommentsForUserResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetCommentsForUserResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetCommentsForUserResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetCommentsForUserResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetCode

`func (o *GetCommentsForUserResponse) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *GetCommentsForUserResponse) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *GetCommentsForUserResponse) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *GetCommentsForUserResponse) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetReason

`func (o *GetCommentsForUserResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *GetCommentsForUserResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *GetCommentsForUserResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *GetCommentsForUserResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetComments

`func (o *GetCommentsForUserResponse) GetComments() []PublicCommentWithPage`

GetComments returns the Comments field if non-nil, zero value otherwise.

### GetCommentsOk

`func (o *GetCommentsForUserResponse) GetCommentsOk() (*[]PublicCommentWithPage, bool)`

GetCommentsOk returns a tuple with the Comments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComments

`func (o *GetCommentsForUserResponse) SetComments(v []PublicCommentWithPage)`

SetComments sets Comments field to given value.


### GetUser

`func (o *GetCommentsForUserResponse) GetUser() UserSessionInfo`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *GetCommentsForUserResponse) GetUserOk() (*UserSessionInfo, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *GetCommentsForUserResponse) SetUser(v UserSessionInfo)`

SetUser sets User field to given value.

### HasUser

`func (o *GetCommentsForUserResponse) HasUser() bool`

HasUser returns a boolean if a field has been set.

### SetUserNil

`func (o *GetCommentsForUserResponse) SetUserNil(b bool)`

 SetUserNil sets the value for User to be an explicit nil

### UnsetUser
`func (o *GetCommentsForUserResponse) UnsetUser()`

UnsetUser ensures that no value is present for User, not even an explicit nil
### GetIncludesPastPages

`func (o *GetCommentsForUserResponse) GetIncludesPastPages() bool`

GetIncludesPastPages returns the IncludesPastPages field if non-nil, zero value otherwise.

### GetIncludesPastPagesOk

`func (o *GetCommentsForUserResponse) GetIncludesPastPagesOk() (*bool, bool)`

GetIncludesPastPagesOk returns a tuple with the IncludesPastPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludesPastPages

`func (o *GetCommentsForUserResponse) SetIncludesPastPages(v bool)`

SetIncludesPastPages sets IncludesPastPages field to given value.

### HasIncludesPastPages

`func (o *GetCommentsForUserResponse) HasIncludesPastPages() bool`

HasIncludesPastPages returns a boolean if a field has been set.

### GetIsDemo

`func (o *GetCommentsForUserResponse) GetIsDemo() bool`

GetIsDemo returns the IsDemo field if non-nil, zero value otherwise.

### GetIsDemoOk

`func (o *GetCommentsForUserResponse) GetIsDemoOk() (*bool, bool)`

GetIsDemoOk returns a tuple with the IsDemo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDemo

`func (o *GetCommentsForUserResponse) SetIsDemo(v bool)`

SetIsDemo sets IsDemo field to given value.

### HasIsDemo

`func (o *GetCommentsForUserResponse) HasIsDemo() bool`

HasIsDemo returns a boolean if a field has been set.

### GetCustomConfig

`func (o *GetCommentsForUserResponse) GetCustomConfig() CustomConfigParameters`

GetCustomConfig returns the CustomConfig field if non-nil, zero value otherwise.

### GetCustomConfigOk

`func (o *GetCommentsForUserResponse) GetCustomConfigOk() (*CustomConfigParameters, bool)`

GetCustomConfigOk returns a tuple with the CustomConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomConfig

`func (o *GetCommentsForUserResponse) SetCustomConfig(v CustomConfigParameters)`

SetCustomConfig sets CustomConfig field to given value.

### HasCustomConfig

`func (o *GetCommentsForUserResponse) HasCustomConfig() bool`

HasCustomConfig returns a boolean if a field has been set.

### GetCommentCount

`func (o *GetCommentsForUserResponse) GetCommentCount() int32`

GetCommentCount returns the CommentCount field if non-nil, zero value otherwise.

### GetCommentCountOk

`func (o *GetCommentsForUserResponse) GetCommentCountOk() (*int32, bool)`

GetCommentCountOk returns a tuple with the CommentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentCount

`func (o *GetCommentsForUserResponse) SetCommentCount(v int32)`

SetCommentCount sets CommentCount field to given value.

### HasCommentCount

`func (o *GetCommentsForUserResponse) HasCommentCount() bool`

HasCommentCount returns a boolean if a field has been set.

### GetIsWhiteLabeled

`func (o *GetCommentsForUserResponse) GetIsWhiteLabeled() bool`

GetIsWhiteLabeled returns the IsWhiteLabeled field if non-nil, zero value otherwise.

### GetIsWhiteLabeledOk

`func (o *GetCommentsForUserResponse) GetIsWhiteLabeledOk() (*bool, bool)`

GetIsWhiteLabeledOk returns a tuple with the IsWhiteLabeled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsWhiteLabeled

`func (o *GetCommentsForUserResponse) SetIsWhiteLabeled(v bool)`

SetIsWhiteLabeled sets IsWhiteLabeled field to given value.

### HasIsWhiteLabeled

`func (o *GetCommentsForUserResponse) HasIsWhiteLabeled() bool`

HasIsWhiteLabeled returns a boolean if a field has been set.

### GetIsSiteAdmin

`func (o *GetCommentsForUserResponse) GetIsSiteAdmin() bool`

GetIsSiteAdmin returns the IsSiteAdmin field if non-nil, zero value otherwise.

### GetIsSiteAdminOk

`func (o *GetCommentsForUserResponse) GetIsSiteAdminOk() (*bool, bool)`

GetIsSiteAdminOk returns a tuple with the IsSiteAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSiteAdmin

`func (o *GetCommentsForUserResponse) SetIsSiteAdmin(v bool)`

SetIsSiteAdmin sets IsSiteAdmin field to given value.

### HasIsSiteAdmin

`func (o *GetCommentsForUserResponse) HasIsSiteAdmin() bool`

HasIsSiteAdmin returns a boolean if a field has been set.

### GetIsProd

`func (o *GetCommentsForUserResponse) GetIsProd() bool`

GetIsProd returns the IsProd field if non-nil, zero value otherwise.

### GetIsProdOk

`func (o *GetCommentsForUserResponse) GetIsProdOk() (*bool, bool)`

GetIsProdOk returns a tuple with the IsProd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsProd

`func (o *GetCommentsForUserResponse) SetIsProd(v bool)`

SetIsProd sets IsProd field to given value.

### HasIsProd

`func (o *GetCommentsForUserResponse) HasIsProd() bool`

HasIsProd returns a boolean if a field has been set.

### GetIsCrawler

`func (o *GetCommentsForUserResponse) GetIsCrawler() bool`

GetIsCrawler returns the IsCrawler field if non-nil, zero value otherwise.

### GetIsCrawlerOk

`func (o *GetCommentsForUserResponse) GetIsCrawlerOk() (*bool, bool)`

GetIsCrawlerOk returns a tuple with the IsCrawler field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCrawler

`func (o *GetCommentsForUserResponse) SetIsCrawler(v bool)`

SetIsCrawler sets IsCrawler field to given value.

### HasIsCrawler

`func (o *GetCommentsForUserResponse) HasIsCrawler() bool`

HasIsCrawler returns a boolean if a field has been set.

### GetHasMore

`func (o *GetCommentsForUserResponse) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *GetCommentsForUserResponse) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *GetCommentsForUserResponse) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.

### HasHasMore

`func (o *GetCommentsForUserResponse) HasHasMore() bool`

HasHasMore returns a boolean if a field has been set.

### GetModeratingTenantIds

`func (o *GetCommentsForUserResponse) GetModeratingTenantIds() []string`

GetModeratingTenantIds returns the ModeratingTenantIds field if non-nil, zero value otherwise.

### GetModeratingTenantIdsOk

`func (o *GetCommentsForUserResponse) GetModeratingTenantIdsOk() (*[]string, bool)`

GetModeratingTenantIdsOk returns a tuple with the ModeratingTenantIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModeratingTenantIds

`func (o *GetCommentsForUserResponse) SetModeratingTenantIds(v []string)`

SetModeratingTenantIds sets ModeratingTenantIds field to given value.

### HasModeratingTenantIds

`func (o *GetCommentsForUserResponse) HasModeratingTenantIds() bool`

HasModeratingTenantIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


