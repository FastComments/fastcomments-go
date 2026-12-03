# ModerationUserBadge

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Order** | Pointer to **NullableInt32** |  | [optional] 
**DisplayedOnComments** | Pointer to **NullableBool** |  | [optional] 
**UrlId** | Pointer to **NullableString** |  | [optional] 
**CssClass** | Pointer to **NullableString** |  | [optional] 
**TextColor** | Pointer to **NullableString** |  | [optional] 
**BorderColor** | Pointer to **NullableString** |  | [optional] 
**BackgroundColor** | Pointer to **NullableString** |  | [optional] 
**DisplaySrc** | Pointer to **NullableString** |  | [optional] 
**DisplayLabel** | **string** |  | 
**Description** | Pointer to **NullableString** |  | [optional] 
**VeteranUserThresholdMillis** | Pointer to **NullableInt64** |  | [optional] 
**Threshold** | Pointer to **NullableInt64** |  | [optional] 
**ReceivedAt** | Pointer to **NullableTime** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**Type** | **int32** |  | 
**FromTenantId** | **string** |  | 
**BadgeId** | **string** |  | 
**UserId** | **string** |  | 
**Id** | **string** |  | 

## Methods

### NewModerationUserBadge

`func NewModerationUserBadge(displayLabel string, type_ int32, fromTenantId string, badgeId string, userId string, id string, ) *ModerationUserBadge`

NewModerationUserBadge instantiates a new ModerationUserBadge object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModerationUserBadgeWithDefaults

`func NewModerationUserBadgeWithDefaults() *ModerationUserBadge`

NewModerationUserBadgeWithDefaults instantiates a new ModerationUserBadge object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrder

`func (o *ModerationUserBadge) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *ModerationUserBadge) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *ModerationUserBadge) SetOrder(v int32)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *ModerationUserBadge) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### SetOrderNil

`func (o *ModerationUserBadge) SetOrderNil(b bool)`

 SetOrderNil sets the value for Order to be an explicit nil

### UnsetOrder
`func (o *ModerationUserBadge) UnsetOrder()`

UnsetOrder ensures that no value is present for Order, not even an explicit nil
### GetDisplayedOnComments

`func (o *ModerationUserBadge) GetDisplayedOnComments() bool`

GetDisplayedOnComments returns the DisplayedOnComments field if non-nil, zero value otherwise.

### GetDisplayedOnCommentsOk

`func (o *ModerationUserBadge) GetDisplayedOnCommentsOk() (*bool, bool)`

GetDisplayedOnCommentsOk returns a tuple with the DisplayedOnComments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayedOnComments

`func (o *ModerationUserBadge) SetDisplayedOnComments(v bool)`

SetDisplayedOnComments sets DisplayedOnComments field to given value.

### HasDisplayedOnComments

`func (o *ModerationUserBadge) HasDisplayedOnComments() bool`

HasDisplayedOnComments returns a boolean if a field has been set.

### SetDisplayedOnCommentsNil

`func (o *ModerationUserBadge) SetDisplayedOnCommentsNil(b bool)`

 SetDisplayedOnCommentsNil sets the value for DisplayedOnComments to be an explicit nil

### UnsetDisplayedOnComments
`func (o *ModerationUserBadge) UnsetDisplayedOnComments()`

UnsetDisplayedOnComments ensures that no value is present for DisplayedOnComments, not even an explicit nil
### GetUrlId

`func (o *ModerationUserBadge) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *ModerationUserBadge) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *ModerationUserBadge) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *ModerationUserBadge) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### SetUrlIdNil

`func (o *ModerationUserBadge) SetUrlIdNil(b bool)`

 SetUrlIdNil sets the value for UrlId to be an explicit nil

### UnsetUrlId
`func (o *ModerationUserBadge) UnsetUrlId()`

UnsetUrlId ensures that no value is present for UrlId, not even an explicit nil
### GetCssClass

`func (o *ModerationUserBadge) GetCssClass() string`

GetCssClass returns the CssClass field if non-nil, zero value otherwise.

### GetCssClassOk

`func (o *ModerationUserBadge) GetCssClassOk() (*string, bool)`

GetCssClassOk returns a tuple with the CssClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCssClass

`func (o *ModerationUserBadge) SetCssClass(v string)`

SetCssClass sets CssClass field to given value.

### HasCssClass

`func (o *ModerationUserBadge) HasCssClass() bool`

HasCssClass returns a boolean if a field has been set.

### SetCssClassNil

`func (o *ModerationUserBadge) SetCssClassNil(b bool)`

 SetCssClassNil sets the value for CssClass to be an explicit nil

### UnsetCssClass
`func (o *ModerationUserBadge) UnsetCssClass()`

UnsetCssClass ensures that no value is present for CssClass, not even an explicit nil
### GetTextColor

`func (o *ModerationUserBadge) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *ModerationUserBadge) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *ModerationUserBadge) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *ModerationUserBadge) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### SetTextColorNil

`func (o *ModerationUserBadge) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *ModerationUserBadge) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
### GetBorderColor

`func (o *ModerationUserBadge) GetBorderColor() string`

GetBorderColor returns the BorderColor field if non-nil, zero value otherwise.

### GetBorderColorOk

`func (o *ModerationUserBadge) GetBorderColorOk() (*string, bool)`

GetBorderColorOk returns a tuple with the BorderColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderColor

`func (o *ModerationUserBadge) SetBorderColor(v string)`

SetBorderColor sets BorderColor field to given value.

### HasBorderColor

`func (o *ModerationUserBadge) HasBorderColor() bool`

HasBorderColor returns a boolean if a field has been set.

### SetBorderColorNil

`func (o *ModerationUserBadge) SetBorderColorNil(b bool)`

 SetBorderColorNil sets the value for BorderColor to be an explicit nil

### UnsetBorderColor
`func (o *ModerationUserBadge) UnsetBorderColor()`

UnsetBorderColor ensures that no value is present for BorderColor, not even an explicit nil
### GetBackgroundColor

`func (o *ModerationUserBadge) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *ModerationUserBadge) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *ModerationUserBadge) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *ModerationUserBadge) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### SetBackgroundColorNil

`func (o *ModerationUserBadge) SetBackgroundColorNil(b bool)`

 SetBackgroundColorNil sets the value for BackgroundColor to be an explicit nil

### UnsetBackgroundColor
`func (o *ModerationUserBadge) UnsetBackgroundColor()`

UnsetBackgroundColor ensures that no value is present for BackgroundColor, not even an explicit nil
### GetDisplaySrc

`func (o *ModerationUserBadge) GetDisplaySrc() string`

GetDisplaySrc returns the DisplaySrc field if non-nil, zero value otherwise.

### GetDisplaySrcOk

`func (o *ModerationUserBadge) GetDisplaySrcOk() (*string, bool)`

GetDisplaySrcOk returns a tuple with the DisplaySrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplaySrc

`func (o *ModerationUserBadge) SetDisplaySrc(v string)`

SetDisplaySrc sets DisplaySrc field to given value.

### HasDisplaySrc

`func (o *ModerationUserBadge) HasDisplaySrc() bool`

HasDisplaySrc returns a boolean if a field has been set.

### SetDisplaySrcNil

`func (o *ModerationUserBadge) SetDisplaySrcNil(b bool)`

 SetDisplaySrcNil sets the value for DisplaySrc to be an explicit nil

### UnsetDisplaySrc
`func (o *ModerationUserBadge) UnsetDisplaySrc()`

UnsetDisplaySrc ensures that no value is present for DisplaySrc, not even an explicit nil
### GetDisplayLabel

`func (o *ModerationUserBadge) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *ModerationUserBadge) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *ModerationUserBadge) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.


### GetDescription

`func (o *ModerationUserBadge) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ModerationUserBadge) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ModerationUserBadge) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ModerationUserBadge) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *ModerationUserBadge) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ModerationUserBadge) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetVeteranUserThresholdMillis

`func (o *ModerationUserBadge) GetVeteranUserThresholdMillis() int64`

GetVeteranUserThresholdMillis returns the VeteranUserThresholdMillis field if non-nil, zero value otherwise.

### GetVeteranUserThresholdMillisOk

`func (o *ModerationUserBadge) GetVeteranUserThresholdMillisOk() (*int64, bool)`

GetVeteranUserThresholdMillisOk returns a tuple with the VeteranUserThresholdMillis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVeteranUserThresholdMillis

`func (o *ModerationUserBadge) SetVeteranUserThresholdMillis(v int64)`

SetVeteranUserThresholdMillis sets VeteranUserThresholdMillis field to given value.

### HasVeteranUserThresholdMillis

`func (o *ModerationUserBadge) HasVeteranUserThresholdMillis() bool`

HasVeteranUserThresholdMillis returns a boolean if a field has been set.

### SetVeteranUserThresholdMillisNil

`func (o *ModerationUserBadge) SetVeteranUserThresholdMillisNil(b bool)`

 SetVeteranUserThresholdMillisNil sets the value for VeteranUserThresholdMillis to be an explicit nil

### UnsetVeteranUserThresholdMillis
`func (o *ModerationUserBadge) UnsetVeteranUserThresholdMillis()`

UnsetVeteranUserThresholdMillis ensures that no value is present for VeteranUserThresholdMillis, not even an explicit nil
### GetThreshold

`func (o *ModerationUserBadge) GetThreshold() int64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *ModerationUserBadge) GetThresholdOk() (*int64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *ModerationUserBadge) SetThreshold(v int64)`

SetThreshold sets Threshold field to given value.

### HasThreshold

`func (o *ModerationUserBadge) HasThreshold() bool`

HasThreshold returns a boolean if a field has been set.

### SetThresholdNil

`func (o *ModerationUserBadge) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *ModerationUserBadge) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil
### GetReceivedAt

`func (o *ModerationUserBadge) GetReceivedAt() time.Time`

GetReceivedAt returns the ReceivedAt field if non-nil, zero value otherwise.

### GetReceivedAtOk

`func (o *ModerationUserBadge) GetReceivedAtOk() (*time.Time, bool)`

GetReceivedAtOk returns a tuple with the ReceivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceivedAt

`func (o *ModerationUserBadge) SetReceivedAt(v time.Time)`

SetReceivedAt sets ReceivedAt field to given value.

### HasReceivedAt

`func (o *ModerationUserBadge) HasReceivedAt() bool`

HasReceivedAt returns a boolean if a field has been set.

### SetReceivedAtNil

`func (o *ModerationUserBadge) SetReceivedAtNil(b bool)`

 SetReceivedAtNil sets the value for ReceivedAt to be an explicit nil

### UnsetReceivedAt
`func (o *ModerationUserBadge) UnsetReceivedAt()`

UnsetReceivedAt ensures that no value is present for ReceivedAt, not even an explicit nil
### GetCreatedAt

`func (o *ModerationUserBadge) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ModerationUserBadge) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ModerationUserBadge) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ModerationUserBadge) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *ModerationUserBadge) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *ModerationUserBadge) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetType

`func (o *ModerationUserBadge) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ModerationUserBadge) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ModerationUserBadge) SetType(v int32)`

SetType sets Type field to given value.


### GetFromTenantId

`func (o *ModerationUserBadge) GetFromTenantId() string`

GetFromTenantId returns the FromTenantId field if non-nil, zero value otherwise.

### GetFromTenantIdOk

`func (o *ModerationUserBadge) GetFromTenantIdOk() (*string, bool)`

GetFromTenantIdOk returns a tuple with the FromTenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromTenantId

`func (o *ModerationUserBadge) SetFromTenantId(v string)`

SetFromTenantId sets FromTenantId field to given value.


### GetBadgeId

`func (o *ModerationUserBadge) GetBadgeId() string`

GetBadgeId returns the BadgeId field if non-nil, zero value otherwise.

### GetBadgeIdOk

`func (o *ModerationUserBadge) GetBadgeIdOk() (*string, bool)`

GetBadgeIdOk returns a tuple with the BadgeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadgeId

`func (o *ModerationUserBadge) SetBadgeId(v string)`

SetBadgeId sets BadgeId field to given value.


### GetUserId

`func (o *ModerationUserBadge) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *ModerationUserBadge) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *ModerationUserBadge) SetUserId(v string)`

SetUserId sets UserId field to given value.


### GetId

`func (o *ModerationUserBadge) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ModerationUserBadge) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ModerationUserBadge) SetId(v string)`

SetId sets Id field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


