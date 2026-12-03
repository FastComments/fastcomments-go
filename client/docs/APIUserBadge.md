# APIUserBadge

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**UserId** | **string** |  | 
**BadgeId** | **string** |  | 
**FromTenantId** | **string** |  | 
**CreatedAt** | Pointer to **NullableInt64** |  | [optional] 
**ReceivedAt** | Pointer to **NullableInt64** |  | [optional] 
**Type** | **int32** |  | 
**Threshold** | Pointer to **NullableInt64** |  | [optional] 
**Description** | Pointer to **NullableString** |  | [optional] 
**DisplayLabel** | Pointer to **NullableString** |  | [optional] 
**DisplaySrc** | Pointer to **NullableString** |  | [optional] 
**BackgroundColor** | Pointer to **NullableString** |  | [optional] 
**BorderColor** | Pointer to **NullableString** |  | [optional] 
**TextColor** | Pointer to **NullableString** |  | [optional] 
**CssClass** | Pointer to **NullableString** |  | [optional] 
**VeteranUserThresholdMillis** | Pointer to **NullableInt64** |  | [optional] 
**DisplayedOnComments** | Pointer to **NullableBool** |  | [optional] 
**Order** | Pointer to **NullableInt32** |  | [optional] 

## Methods

### NewAPIUserBadge

`func NewAPIUserBadge(id string, userId string, badgeId string, fromTenantId string, type_ int32, ) *APIUserBadge`

NewAPIUserBadge instantiates a new APIUserBadge object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIUserBadgeWithDefaults

`func NewAPIUserBadgeWithDefaults() *APIUserBadge`

NewAPIUserBadgeWithDefaults instantiates a new APIUserBadge object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIUserBadge) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIUserBadge) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIUserBadge) SetId(v string)`

SetId sets Id field to given value.


### GetUserId

`func (o *APIUserBadge) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *APIUserBadge) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *APIUserBadge) SetUserId(v string)`

SetUserId sets UserId field to given value.


### GetBadgeId

`func (o *APIUserBadge) GetBadgeId() string`

GetBadgeId returns the BadgeId field if non-nil, zero value otherwise.

### GetBadgeIdOk

`func (o *APIUserBadge) GetBadgeIdOk() (*string, bool)`

GetBadgeIdOk returns a tuple with the BadgeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadgeId

`func (o *APIUserBadge) SetBadgeId(v string)`

SetBadgeId sets BadgeId field to given value.


### GetFromTenantId

`func (o *APIUserBadge) GetFromTenantId() string`

GetFromTenantId returns the FromTenantId field if non-nil, zero value otherwise.

### GetFromTenantIdOk

`func (o *APIUserBadge) GetFromTenantIdOk() (*string, bool)`

GetFromTenantIdOk returns a tuple with the FromTenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromTenantId

`func (o *APIUserBadge) SetFromTenantId(v string)`

SetFromTenantId sets FromTenantId field to given value.


### GetCreatedAt

`func (o *APIUserBadge) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIUserBadge) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIUserBadge) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APIUserBadge) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APIUserBadge) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APIUserBadge) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetReceivedAt

`func (o *APIUserBadge) GetReceivedAt() int64`

GetReceivedAt returns the ReceivedAt field if non-nil, zero value otherwise.

### GetReceivedAtOk

`func (o *APIUserBadge) GetReceivedAtOk() (*int64, bool)`

GetReceivedAtOk returns a tuple with the ReceivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedAt

`func (o *APIUserBadge) SetReceivedAt(v int64)`

SetReceivedAt sets ReceivedAt field to given value.

### HasReceivedAt

`func (o *APIUserBadge) HasReceivedAt() bool`

HasReceivedAt returns a boolean if a field has been set.

### SetReceivedAtNil

`func (o *APIUserBadge) SetReceivedAtNil(b bool)`

 SetReceivedAtNil sets the value for ReceivedAt to be an explicit nil

### UnsetReceivedAt
`func (o *APIUserBadge) UnsetReceivedAt()`

UnsetReceivedAt ensures that no value is present for ReceivedAt, not even an explicit nil
### GetType

`func (o *APIUserBadge) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIUserBadge) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIUserBadge) SetType(v int32)`

SetType sets Type field to given value.


### GetThreshold

`func (o *APIUserBadge) GetThreshold() int64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *APIUserBadge) GetThresholdOk() (*int64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *APIUserBadge) SetThreshold(v int64)`

SetThreshold sets Threshold field to given value.

### HasThreshold

`func (o *APIUserBadge) HasThreshold() bool`

HasThreshold returns a boolean if a field has been set.

### SetThresholdNil

`func (o *APIUserBadge) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *APIUserBadge) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil
### GetDescription

`func (o *APIUserBadge) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *APIUserBadge) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *APIUserBadge) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *APIUserBadge) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *APIUserBadge) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *APIUserBadge) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetDisplayLabel

`func (o *APIUserBadge) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *APIUserBadge) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *APIUserBadge) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.

### HasDisplayLabel

`func (o *APIUserBadge) HasDisplayLabel() bool`

HasDisplayLabel returns a boolean if a field has been set.

### SetDisplayLabelNil

`func (o *APIUserBadge) SetDisplayLabelNil(b bool)`

 SetDisplayLabelNil sets the value for DisplayLabel to be an explicit nil

### UnsetDisplayLabel
`func (o *APIUserBadge) UnsetDisplayLabel()`

UnsetDisplayLabel ensures that no value is present for DisplayLabel, not even an explicit nil
### GetDisplaySrc

`func (o *APIUserBadge) GetDisplaySrc() string`

GetDisplaySrc returns the DisplaySrc field if non-nil, zero value otherwise.

### GetDisplaySrcOk

`func (o *APIUserBadge) GetDisplaySrcOk() (*string, bool)`

GetDisplaySrcOk returns a tuple with the DisplaySrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplaySrc

`func (o *APIUserBadge) SetDisplaySrc(v string)`

SetDisplaySrc sets DisplaySrc field to given value.

### HasDisplaySrc

`func (o *APIUserBadge) HasDisplaySrc() bool`

HasDisplaySrc returns a boolean if a field has been set.

### SetDisplaySrcNil

`func (o *APIUserBadge) SetDisplaySrcNil(b bool)`

 SetDisplaySrcNil sets the value for DisplaySrc to be an explicit nil

### UnsetDisplaySrc
`func (o *APIUserBadge) UnsetDisplaySrc()`

UnsetDisplaySrc ensures that no value is present for DisplaySrc, not even an explicit nil
### GetBackgroundColor

`func (o *APIUserBadge) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *APIUserBadge) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *APIUserBadge) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *APIUserBadge) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### SetBackgroundColorNil

`func (o *APIUserBadge) SetBackgroundColorNil(b bool)`

 SetBackgroundColorNil sets the value for BackgroundColor to be an explicit nil

### UnsetBackgroundColor
`func (o *APIUserBadge) UnsetBackgroundColor()`

UnsetBackgroundColor ensures that no value is present for BackgroundColor, not even an explicit nil
### GetBorderColor

`func (o *APIUserBadge) GetBorderColor() string`

GetBorderColor returns the BorderColor field if non-nil, zero value otherwise.

### GetBorderColorOk

`func (o *APIUserBadge) GetBorderColorOk() (*string, bool)`

GetBorderColorOk returns a tuple with the BorderColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderColor

`func (o *APIUserBadge) SetBorderColor(v string)`

SetBorderColor sets BorderColor field to given value.

### HasBorderColor

`func (o *APIUserBadge) HasBorderColor() bool`

HasBorderColor returns a boolean if a field has been set.

### SetBorderColorNil

`func (o *APIUserBadge) SetBorderColorNil(b bool)`

 SetBorderColorNil sets the value for BorderColor to be an explicit nil

### UnsetBorderColor
`func (o *APIUserBadge) UnsetBorderColor()`

UnsetBorderColor ensures that no value is present for BorderColor, not even an explicit nil
### GetTextColor

`func (o *APIUserBadge) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *APIUserBadge) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *APIUserBadge) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *APIUserBadge) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### SetTextColorNil

`func (o *APIUserBadge) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *APIUserBadge) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
### GetCssClass

`func (o *APIUserBadge) GetCssClass() string`

GetCssClass returns the CssClass field if non-nil, zero value otherwise.

### GetCssClassOk

`func (o *APIUserBadge) GetCssClassOk() (*string, bool)`

GetCssClassOk returns a tuple with the CssClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCssClass

`func (o *APIUserBadge) SetCssClass(v string)`

SetCssClass sets CssClass field to given value.

### HasCssClass

`func (o *APIUserBadge) HasCssClass() bool`

HasCssClass returns a boolean if a field has been set.

### SetCssClassNil

`func (o *APIUserBadge) SetCssClassNil(b bool)`

 SetCssClassNil sets the value for CssClass to be an explicit nil

### UnsetCssClass
`func (o *APIUserBadge) UnsetCssClass()`

UnsetCssClass ensures that no value is present for CssClass, not even an explicit nil
### GetVeteranUserThresholdMillis

`func (o *APIUserBadge) GetVeteranUserThresholdMillis() int64`

GetVeteranUserThresholdMillis returns the VeteranUserThresholdMillis field if non-nil, zero value otherwise.

### GetVeteranUserThresholdMillisOk

`func (o *APIUserBadge) GetVeteranUserThresholdMillisOk() (*int64, bool)`

GetVeteranUserThresholdMillisOk returns a tuple with the VeteranUserThresholdMillis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVeteranUserThresholdMillis

`func (o *APIUserBadge) SetVeteranUserThresholdMillis(v int64)`

SetVeteranUserThresholdMillis sets VeteranUserThresholdMillis field to given value.

### HasVeteranUserThresholdMillis

`func (o *APIUserBadge) HasVeteranUserThresholdMillis() bool`

HasVeteranUserThresholdMillis returns a boolean if a field has been set.

### SetVeteranUserThresholdMillisNil

`func (o *APIUserBadge) SetVeteranUserThresholdMillisNil(b bool)`

 SetVeteranUserThresholdMillisNil sets the value for VeteranUserThresholdMillis to be an explicit nil

### UnsetVeteranUserThresholdMillis
`func (o *APIUserBadge) UnsetVeteranUserThresholdMillis()`

UnsetVeteranUserThresholdMillis ensures that no value is present for VeteranUserThresholdMillis, not even an explicit nil
### GetDisplayedOnComments

`func (o *APIUserBadge) GetDisplayedOnComments() bool`

GetDisplayedOnComments returns the DisplayedOnComments field if non-nil, zero value otherwise.

### GetDisplayedOnCommentsOk

`func (o *APIUserBadge) GetDisplayedOnCommentsOk() (*bool, bool)`

GetDisplayedOnCommentsOk returns a tuple with the DisplayedOnComments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayedOnComments

`func (o *APIUserBadge) SetDisplayedOnComments(v bool)`

SetDisplayedOnComments sets DisplayedOnComments field to given value.

### HasDisplayedOnComments

`func (o *APIUserBadge) HasDisplayedOnComments() bool`

HasDisplayedOnComments returns a boolean if a field has been set.

### SetDisplayedOnCommentsNil

`func (o *APIUserBadge) SetDisplayedOnCommentsNil(b bool)`

 SetDisplayedOnCommentsNil sets the value for DisplayedOnComments to be an explicit nil

### UnsetDisplayedOnComments
`func (o *APIUserBadge) UnsetDisplayedOnComments()`

UnsetDisplayedOnComments ensures that no value is present for DisplayedOnComments, not even an explicit nil
### GetOrder

`func (o *APIUserBadge) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *APIUserBadge) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *APIUserBadge) SetOrder(v int32)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *APIUserBadge) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### SetOrderNil

`func (o *APIUserBadge) SetOrderNil(b bool)`

 SetOrderNil sets the value for Order to be an explicit nil

### UnsetOrder
`func (o *APIUserBadge) UnsetOrder()`

UnsetOrder ensures that no value is present for Order, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


