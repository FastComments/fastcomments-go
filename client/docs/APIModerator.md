# APIModerator

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**Name** | Pointer to **NullableString** |  | [optional] 
**UserId** | Pointer to **NullableString** |  | [optional] 
**AcceptedInvite** | Pointer to **NullableBool** |  | [optional] 
**Email** | Pointer to **NullableString** |  | [optional] 
**MarkReviewedCount** | Pointer to **NullableFloat64** |  | [optional] 
**DeletedCount** | Pointer to **NullableFloat64** |  | [optional] 
**MarkedSpamCount** | Pointer to **NullableFloat64** |  | [optional] 
**ApprovedCount** | Pointer to **NullableFloat64** |  | [optional] 
**EditedCount** | Pointer to **NullableFloat64** |  | [optional] 
**BannedCount** | Pointer to **NullableFloat64** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**ModerationGroupIds** | Pointer to **[]string** |  | [optional] 

## Methods

### NewAPIModerator

`func NewAPIModerator(id string, tenantId string, ) *APIModerator`

NewAPIModerator instantiates a new APIModerator object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIModeratorWithDefaults

`func NewAPIModeratorWithDefaults() *APIModerator`

NewAPIModeratorWithDefaults instantiates a new APIModerator object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIModerator) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIModerator) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIModerator) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIModerator) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIModerator) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIModerator) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetName

`func (o *APIModerator) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *APIModerator) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *APIModerator) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *APIModerator) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *APIModerator) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *APIModerator) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetUserId

`func (o *APIModerator) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIModerator) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIModerator) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *APIModerator) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *APIModerator) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *APIModerator) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetAcceptedInvite

`func (o *APIModerator) GetAcceptedInvite() bool`

GetAcceptedInvite returns the AcceptedInvite field if non-nil, zero value otherwise.

### GetAcceptedInviteOk

`func (o *APIModerator) GetAcceptedInviteOk() (*bool, bool)`

GetAcceptedInviteOk returns a tuple with the AcceptedInvite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptedInvite

`func (o *APIModerator) SetAcceptedInvite(v bool)`

SetAcceptedInvite sets AcceptedInvite field to given value.

### HasAcceptedInvite

`func (o *APIModerator) HasAcceptedInvite() bool`

HasAcceptedInvite returns a boolean if a field has been set.

### SetAcceptedInviteNil

`func (o *APIModerator) SetAcceptedInviteNil(b bool)`

 SetAcceptedInviteNil sets the value for AcceptedInvite to be an explicit nil

### UnsetAcceptedInvite
`func (o *APIModerator) UnsetAcceptedInvite()`

UnsetAcceptedInvite ensures that no value is present for AcceptedInvite, not even an explicit nil
### GetEmail

`func (o *APIModerator) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *APIModerator) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *APIModerator) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *APIModerator) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### SetEmailNil

`func (o *APIModerator) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *APIModerator) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetMarkReviewedCount

`func (o *APIModerator) GetMarkReviewedCount() float64`

GetMarkReviewedCount returns the MarkReviewedCount field if non-nil, zero value otherwise.

### GetMarkReviewedCountOk

`func (o *APIModerator) GetMarkReviewedCountOk() (*float64, bool)`

GetMarkReviewedCountOk returns a tuple with the MarkReviewedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkReviewedCount

`func (o *APIModerator) SetMarkReviewedCount(v float64)`

SetMarkReviewedCount sets MarkReviewedCount field to given value.

### HasMarkReviewedCount

`func (o *APIModerator) HasMarkReviewedCount() bool`

HasMarkReviewedCount returns a boolean if a field has been set.

### SetMarkReviewedCountNil

`func (o *APIModerator) SetMarkReviewedCountNil(b bool)`

 SetMarkReviewedCountNil sets the value for MarkReviewedCount to be an explicit nil

### UnsetMarkReviewedCount
`func (o *APIModerator) UnsetMarkReviewedCount()`

UnsetMarkReviewedCount ensures that no value is present for MarkReviewedCount, not even an explicit nil
### GetDeletedCount

`func (o *APIModerator) GetDeletedCount() float64`

GetDeletedCount returns the DeletedCount field if non-nil, zero value otherwise.

### GetDeletedCountOk

`func (o *APIModerator) GetDeletedCountOk() (*float64, bool)`

GetDeletedCountOk returns a tuple with the DeletedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletedCount

`func (o *APIModerator) SetDeletedCount(v float64)`

SetDeletedCount sets DeletedCount field to given value.

### HasDeletedCount

`func (o *APIModerator) HasDeletedCount() bool`

HasDeletedCount returns a boolean if a field has been set.

### SetDeletedCountNil

`func (o *APIModerator) SetDeletedCountNil(b bool)`

 SetDeletedCountNil sets the value for DeletedCount to be an explicit nil

### UnsetDeletedCount
`func (o *APIModerator) UnsetDeletedCount()`

UnsetDeletedCount ensures that no value is present for DeletedCount, not even an explicit nil
### GetMarkedSpamCount

`func (o *APIModerator) GetMarkedSpamCount() float64`

GetMarkedSpamCount returns the MarkedSpamCount field if non-nil, zero value otherwise.

### GetMarkedSpamCountOk

`func (o *APIModerator) GetMarkedSpamCountOk() (*float64, bool)`

GetMarkedSpamCountOk returns a tuple with the MarkedSpamCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkedSpamCount

`func (o *APIModerator) SetMarkedSpamCount(v float64)`

SetMarkedSpamCount sets MarkedSpamCount field to given value.

### HasMarkedSpamCount

`func (o *APIModerator) HasMarkedSpamCount() bool`

HasMarkedSpamCount returns a boolean if a field has been set.

### SetMarkedSpamCountNil

`func (o *APIModerator) SetMarkedSpamCountNil(b bool)`

 SetMarkedSpamCountNil sets the value for MarkedSpamCount to be an explicit nil

### UnsetMarkedSpamCount
`func (o *APIModerator) UnsetMarkedSpamCount()`

UnsetMarkedSpamCount ensures that no value is present for MarkedSpamCount, not even an explicit nil
### GetApprovedCount

`func (o *APIModerator) GetApprovedCount() float64`

GetApprovedCount returns the ApprovedCount field if non-nil, zero value otherwise.

### GetApprovedCountOk

`func (o *APIModerator) GetApprovedCountOk() (*float64, bool)`

GetApprovedCountOk returns a tuple with the ApprovedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedCount

`func (o *APIModerator) SetApprovedCount(v float64)`

SetApprovedCount sets ApprovedCount field to given value.

### HasApprovedCount

`func (o *APIModerator) HasApprovedCount() bool`

HasApprovedCount returns a boolean if a field has been set.

### SetApprovedCountNil

`func (o *APIModerator) SetApprovedCountNil(b bool)`

 SetApprovedCountNil sets the value for ApprovedCount to be an explicit nil

### UnsetApprovedCount
`func (o *APIModerator) UnsetApprovedCount()`

UnsetApprovedCount ensures that no value is present for ApprovedCount, not even an explicit nil
### GetEditedCount

`func (o *APIModerator) GetEditedCount() float64`

GetEditedCount returns the EditedCount field if non-nil, zero value otherwise.

### GetEditedCountOk

`func (o *APIModerator) GetEditedCountOk() (*float64, bool)`

GetEditedCountOk returns a tuple with the EditedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditedCount

`func (o *APIModerator) SetEditedCount(v float64)`

SetEditedCount sets EditedCount field to given value.

### HasEditedCount

`func (o *APIModerator) HasEditedCount() bool`

HasEditedCount returns a boolean if a field has been set.

### SetEditedCountNil

`func (o *APIModerator) SetEditedCountNil(b bool)`

 SetEditedCountNil sets the value for EditedCount to be an explicit nil

### UnsetEditedCount
`func (o *APIModerator) UnsetEditedCount()`

UnsetEditedCount ensures that no value is present for EditedCount, not even an explicit nil
### GetBannedCount

`func (o *APIModerator) GetBannedCount() float64`

GetBannedCount returns the BannedCount field if non-nil, zero value otherwise.

### GetBannedCountOk

`func (o *APIModerator) GetBannedCountOk() (*float64, bool)`

GetBannedCountOk returns a tuple with the BannedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBannedCount

`func (o *APIModerator) SetBannedCount(v float64)`

SetBannedCount sets BannedCount field to given value.

### HasBannedCount

`func (o *APIModerator) HasBannedCount() bool`

HasBannedCount returns a boolean if a field has been set.

### SetBannedCountNil

`func (o *APIModerator) SetBannedCountNil(b bool)`

 SetBannedCountNil sets the value for BannedCount to be an explicit nil

### UnsetBannedCount
`func (o *APIModerator) UnsetBannedCount()`

UnsetBannedCount ensures that no value is present for BannedCount, not even an explicit nil
### GetCreatedAt

`func (o *APIModerator) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIModerator) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIModerator) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APIModerator) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APIModerator) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APIModerator) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetModerationGroupIds

`func (o *APIModerator) GetModerationGroupIds() []string`

GetModerationGroupIds returns the ModerationGroupIds field if non-nil, zero value otherwise.

### GetModerationGroupIdsOk

`func (o *APIModerator) GetModerationGroupIdsOk() (*[]string, bool)`

GetModerationGroupIdsOk returns a tuple with the ModerationGroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModerationGroupIds

`func (o *APIModerator) SetModerationGroupIds(v []string)`

SetModerationGroupIds sets ModerationGroupIds field to given value.

### HasModerationGroupIds

`func (o *APIModerator) HasModerationGroupIds() bool`

HasModerationGroupIds returns a boolean if a field has been set.

### SetModerationGroupIdsNil

`func (o *APIModerator) SetModerationGroupIdsNil(b bool)`

 SetModerationGroupIdsNil sets the value for ModerationGroupIds to be an explicit nil

### UnsetModerationGroupIds
`func (o *APIModerator) UnsetModerationGroupIds()`

UnsetModerationGroupIds ensures that no value is present for ModerationGroupIds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


