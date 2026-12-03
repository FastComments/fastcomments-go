# ModerationTenantBadge

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReplacesBadgeId** | Pointer to **NullableString** |  | [optional] 
**IsAwaitingDeletion** | Pointer to **NullableBool** |  | [optional] 
**IsAwaitingReprocess** | Pointer to **NullableBool** |  | [optional] 
**VeteranUserThresholdMillis** | Pointer to **NullableInt64** |  | [optional] 
**CssClass** | Pointer to **NullableString** |  | [optional] 
**TextColor** | Pointer to **NullableString** |  | [optional] 
**BorderColor** | Pointer to **NullableString** |  | [optional] 
**BackgroundColor** | Pointer to **NullableString** |  | [optional] 
**DisplaySrc** | Pointer to **NullableString** |  | [optional] 
**DisplayLabel** | **string** |  | 
**Description** | Pointer to **NullableString** |  | [optional] 
**Name** | Pointer to **NullableString** |  | [optional] 
**Uses** | Pointer to **NullableFloat64** |  | [optional] 
**Threshold** | Pointer to **NullableFloat64** |  | [optional] 
**Type** | **float64** |  | 
**UrlId** | Pointer to **NullableString** |  | [optional] 
**Enabled** | Pointer to **NullableBool** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**CreatedByUserId** | Pointer to **NullableString** |  | [optional] 
**TenantId** | **string** |  | 
**Id** | **string** |  | 

## Methods

### NewModerationTenantBadge

`func NewModerationTenantBadge(displayLabel string, type_ float64, tenantId string, id string, ) *ModerationTenantBadge`

NewModerationTenantBadge instantiates a new ModerationTenantBadge object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModerationTenantBadgeWithDefaults

`func NewModerationTenantBadgeWithDefaults() *ModerationTenantBadge`

NewModerationTenantBadgeWithDefaults instantiates a new ModerationTenantBadge object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReplacesBadgeId

`func (o *ModerationTenantBadge) GetReplacesBadgeId() string`

GetReplacesBadgeId returns the ReplacesBadgeId field if non-nil, zero value otherwise.

### GetReplacesBadgeIdOk

`func (o *ModerationTenantBadge) GetReplacesBadgeIdOk() (*string, bool)`

GetReplacesBadgeIdOk returns a tuple with the ReplacesBadgeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacesBadgeId

`func (o *ModerationTenantBadge) SetReplacesBadgeId(v string)`

SetReplacesBadgeId sets ReplacesBadgeId field to given value.

### HasReplacesBadgeId

`func (o *ModerationTenantBadge) HasReplacesBadgeId() bool`

HasReplacesBadgeId returns a boolean if a field has been set.

### SetReplacesBadgeIdNil

`func (o *ModerationTenantBadge) SetReplacesBadgeIdNil(b bool)`

 SetReplacesBadgeIdNil sets the value for ReplacesBadgeId to be an explicit nil

### UnsetReplacesBadgeId
`func (o *ModerationTenantBadge) UnsetReplacesBadgeId()`

UnsetReplacesBadgeId ensures that no value is present for ReplacesBadgeId, not even an explicit nil
### GetIsAwaitingDeletion

`func (o *ModerationTenantBadge) GetIsAwaitingDeletion() bool`

GetIsAwaitingDeletion returns the IsAwaitingDeletion field if non-nil, zero value otherwise.

### GetIsAwaitingDeletionOk

`func (o *ModerationTenantBadge) GetIsAwaitingDeletionOk() (*bool, bool)`

GetIsAwaitingDeletionOk returns a tuple with the IsAwaitingDeletion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAwaitingDeletion

`func (o *ModerationTenantBadge) SetIsAwaitingDeletion(v bool)`

SetIsAwaitingDeletion sets IsAwaitingDeletion field to given value.

### HasIsAwaitingDeletion

`func (o *ModerationTenantBadge) HasIsAwaitingDeletion() bool`

HasIsAwaitingDeletion returns a boolean if a field has been set.

### SetIsAwaitingDeletionNil

`func (o *ModerationTenantBadge) SetIsAwaitingDeletionNil(b bool)`

 SetIsAwaitingDeletionNil sets the value for IsAwaitingDeletion to be an explicit nil

### UnsetIsAwaitingDeletion
`func (o *ModerationTenantBadge) UnsetIsAwaitingDeletion()`

UnsetIsAwaitingDeletion ensures that no value is present for IsAwaitingDeletion, not even an explicit nil
### GetIsAwaitingReprocess

`func (o *ModerationTenantBadge) GetIsAwaitingReprocess() bool`

GetIsAwaitingReprocess returns the IsAwaitingReprocess field if non-nil, zero value otherwise.

### GetIsAwaitingReprocessOk

`func (o *ModerationTenantBadge) GetIsAwaitingReprocessOk() (*bool, bool)`

GetIsAwaitingReprocessOk returns a tuple with the IsAwaitingReprocess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAwaitingReprocess

`func (o *ModerationTenantBadge) SetIsAwaitingReprocess(v bool)`

SetIsAwaitingReprocess sets IsAwaitingReprocess field to given value.

### HasIsAwaitingReprocess

`func (o *ModerationTenantBadge) HasIsAwaitingReprocess() bool`

HasIsAwaitingReprocess returns a boolean if a field has been set.

### SetIsAwaitingReprocessNil

`func (o *ModerationTenantBadge) SetIsAwaitingReprocessNil(b bool)`

 SetIsAwaitingReprocessNil sets the value for IsAwaitingReprocess to be an explicit nil

### UnsetIsAwaitingReprocess
`func (o *ModerationTenantBadge) UnsetIsAwaitingReprocess()`

UnsetIsAwaitingReprocess ensures that no value is present for IsAwaitingReprocess, not even an explicit nil
### GetVeteranUserThresholdMillis

`func (o *ModerationTenantBadge) GetVeteranUserThresholdMillis() int64`

GetVeteranUserThresholdMillis returns the VeteranUserThresholdMillis field if non-nil, zero value otherwise.

### GetVeteranUserThresholdMillisOk

`func (o *ModerationTenantBadge) GetVeteranUserThresholdMillisOk() (*int64, bool)`

GetVeteranUserThresholdMillisOk returns a tuple with the VeteranUserThresholdMillis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVeteranUserThresholdMillis

`func (o *ModerationTenantBadge) SetVeteranUserThresholdMillis(v int64)`

SetVeteranUserThresholdMillis sets VeteranUserThresholdMillis field to given value.

### HasVeteranUserThresholdMillis

`func (o *ModerationTenantBadge) HasVeteranUserThresholdMillis() bool`

HasVeteranUserThresholdMillis returns a boolean if a field has been set.

### SetVeteranUserThresholdMillisNil

`func (o *ModerationTenantBadge) SetVeteranUserThresholdMillisNil(b bool)`

 SetVeteranUserThresholdMillisNil sets the value for VeteranUserThresholdMillis to be an explicit nil

### UnsetVeteranUserThresholdMillis
`func (o *ModerationTenantBadge) UnsetVeteranUserThresholdMillis()`

UnsetVeteranUserThresholdMillis ensures that no value is present for VeteranUserThresholdMillis, not even an explicit nil
### GetCssClass

`func (o *ModerationTenantBadge) GetCssClass() string`

GetCssClass returns the CssClass field if non-nil, zero value otherwise.

### GetCssClassOk

`func (o *ModerationTenantBadge) GetCssClassOk() (*string, bool)`

GetCssClassOk returns a tuple with the CssClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCssClass

`func (o *ModerationTenantBadge) SetCssClass(v string)`

SetCssClass sets CssClass field to given value.

### HasCssClass

`func (o *ModerationTenantBadge) HasCssClass() bool`

HasCssClass returns a boolean if a field has been set.

### SetCssClassNil

`func (o *ModerationTenantBadge) SetCssClassNil(b bool)`

 SetCssClassNil sets the value for CssClass to be an explicit nil

### UnsetCssClass
`func (o *ModerationTenantBadge) UnsetCssClass()`

UnsetCssClass ensures that no value is present for CssClass, not even an explicit nil
### GetTextColor

`func (o *ModerationTenantBadge) GetTextColor() string`

GetTextColor returns the TextColor field if non-nil, zero value otherwise.

### GetTextColorOk

`func (o *ModerationTenantBadge) GetTextColorOk() (*string, bool)`

GetTextColorOk returns a tuple with the TextColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTextColor

`func (o *ModerationTenantBadge) SetTextColor(v string)`

SetTextColor sets TextColor field to given value.

### HasTextColor

`func (o *ModerationTenantBadge) HasTextColor() bool`

HasTextColor returns a boolean if a field has been set.

### SetTextColorNil

`func (o *ModerationTenantBadge) SetTextColorNil(b bool)`

 SetTextColorNil sets the value for TextColor to be an explicit nil

### UnsetTextColor
`func (o *ModerationTenantBadge) UnsetTextColor()`

UnsetTextColor ensures that no value is present for TextColor, not even an explicit nil
### GetBorderColor

`func (o *ModerationTenantBadge) GetBorderColor() string`

GetBorderColor returns the BorderColor field if non-nil, zero value otherwise.

### GetBorderColorOk

`func (o *ModerationTenantBadge) GetBorderColorOk() (*string, bool)`

GetBorderColorOk returns a tuple with the BorderColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBorderColor

`func (o *ModerationTenantBadge) SetBorderColor(v string)`

SetBorderColor sets BorderColor field to given value.

### HasBorderColor

`func (o *ModerationTenantBadge) HasBorderColor() bool`

HasBorderColor returns a boolean if a field has been set.

### SetBorderColorNil

`func (o *ModerationTenantBadge) SetBorderColorNil(b bool)`

 SetBorderColorNil sets the value for BorderColor to be an explicit nil

### UnsetBorderColor
`func (o *ModerationTenantBadge) UnsetBorderColor()`

UnsetBorderColor ensures that no value is present for BorderColor, not even an explicit nil
### GetBackgroundColor

`func (o *ModerationTenantBadge) GetBackgroundColor() string`

GetBackgroundColor returns the BackgroundColor field if non-nil, zero value otherwise.

### GetBackgroundColorOk

`func (o *ModerationTenantBadge) GetBackgroundColorOk() (*string, bool)`

GetBackgroundColorOk returns a tuple with the BackgroundColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackgroundColor

`func (o *ModerationTenantBadge) SetBackgroundColor(v string)`

SetBackgroundColor sets BackgroundColor field to given value.

### HasBackgroundColor

`func (o *ModerationTenantBadge) HasBackgroundColor() bool`

HasBackgroundColor returns a boolean if a field has been set.

### SetBackgroundColorNil

`func (o *ModerationTenantBadge) SetBackgroundColorNil(b bool)`

 SetBackgroundColorNil sets the value for BackgroundColor to be an explicit nil

### UnsetBackgroundColor
`func (o *ModerationTenantBadge) UnsetBackgroundColor()`

UnsetBackgroundColor ensures that no value is present for BackgroundColor, not even an explicit nil
### GetDisplaySrc

`func (o *ModerationTenantBadge) GetDisplaySrc() string`

GetDisplaySrc returns the DisplaySrc field if non-nil, zero value otherwise.

### GetDisplaySrcOk

`func (o *ModerationTenantBadge) GetDisplaySrcOk() (*string, bool)`

GetDisplaySrcOk returns a tuple with the DisplaySrc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplaySrc

`func (o *ModerationTenantBadge) SetDisplaySrc(v string)`

SetDisplaySrc sets DisplaySrc field to given value.

### HasDisplaySrc

`func (o *ModerationTenantBadge) HasDisplaySrc() bool`

HasDisplaySrc returns a boolean if a field has been set.

### SetDisplaySrcNil

`func (o *ModerationTenantBadge) SetDisplaySrcNil(b bool)`

 SetDisplaySrcNil sets the value for DisplaySrc to be an explicit nil

### UnsetDisplaySrc
`func (o *ModerationTenantBadge) UnsetDisplaySrc()`

UnsetDisplaySrc ensures that no value is present for DisplaySrc, not even an explicit nil
### GetDisplayLabel

`func (o *ModerationTenantBadge) GetDisplayLabel() string`

GetDisplayLabel returns the DisplayLabel field if non-nil, zero value otherwise.

### GetDisplayLabelOk

`func (o *ModerationTenantBadge) GetDisplayLabelOk() (*string, bool)`

GetDisplayLabelOk returns a tuple with the DisplayLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayLabel

`func (o *ModerationTenantBadge) SetDisplayLabel(v string)`

SetDisplayLabel sets DisplayLabel field to given value.


### GetDescription

`func (o *ModerationTenantBadge) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ModerationTenantBadge) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ModerationTenantBadge) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ModerationTenantBadge) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *ModerationTenantBadge) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ModerationTenantBadge) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetName

`func (o *ModerationTenantBadge) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ModerationTenantBadge) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ModerationTenantBadge) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ModerationTenantBadge) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *ModerationTenantBadge) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *ModerationTenantBadge) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetUses

`func (o *ModerationTenantBadge) GetUses() float64`

GetUses returns the Uses field if non-nil, zero value otherwise.

### GetUsesOk

`func (o *ModerationTenantBadge) GetUsesOk() (*float64, bool)`

GetUsesOk returns a tuple with the Uses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUses

`func (o *ModerationTenantBadge) SetUses(v float64)`

SetUses sets Uses field to given value.

### HasUses

`func (o *ModerationTenantBadge) HasUses() bool`

HasUses returns a boolean if a field has been set.

### SetUsesNil

`func (o *ModerationTenantBadge) SetUsesNil(b bool)`

 SetUsesNil sets the value for Uses to be an explicit nil

### UnsetUses
`func (o *ModerationTenantBadge) UnsetUses()`

UnsetUses ensures that no value is present for Uses, not even an explicit nil
### GetThreshold

`func (o *ModerationTenantBadge) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *ModerationTenantBadge) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *ModerationTenantBadge) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.

### HasThreshold

`func (o *ModerationTenantBadge) HasThreshold() bool`

HasThreshold returns a boolean if a field has been set.

### SetThresholdNil

`func (o *ModerationTenantBadge) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *ModerationTenantBadge) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil
### GetType

`func (o *ModerationTenantBadge) GetType() float64`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ModerationTenantBadge) GetTypeOk() (*float64, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ModerationTenantBadge) SetType(v float64)`

SetType sets Type field to given value.


### GetUrlId

`func (o *ModerationTenantBadge) GetUrlId() string`

GetUrlId returns the UrlId field if non-nil, zero value otherwise.

### GetUrlIdOk

`func (o *ModerationTenantBadge) GetUrlIdOk() (*string, bool)`

GetUrlIdOk returns a tuple with the UrlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlId

`func (o *ModerationTenantBadge) SetUrlId(v string)`

SetUrlId sets UrlId field to given value.

### HasUrlId

`func (o *ModerationTenantBadge) HasUrlId() bool`

HasUrlId returns a boolean if a field has been set.

### SetUrlIdNil

`func (o *ModerationTenantBadge) SetUrlIdNil(b bool)`

 SetUrlIdNil sets the value for UrlId to be an explicit nil

### UnsetUrlId
`func (o *ModerationTenantBadge) UnsetUrlId()`

UnsetUrlId ensures that no value is present for UrlId, not even an explicit nil
### GetEnabled

`func (o *ModerationTenantBadge) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ModerationTenantBadge) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ModerationTenantBadge) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ModerationTenantBadge) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### SetEnabledNil

`func (o *ModerationTenantBadge) SetEnabledNil(b bool)`

 SetEnabledNil sets the value for Enabled to be an explicit nil

### UnsetEnabled
`func (o *ModerationTenantBadge) UnsetEnabled()`

UnsetEnabled ensures that no value is present for Enabled, not even an explicit nil
### GetCreatedAt

`func (o *ModerationTenantBadge) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ModerationTenantBadge) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ModerationTenantBadge) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ModerationTenantBadge) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *ModerationTenantBadge) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *ModerationTenantBadge) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetCreatedByUserId

`func (o *ModerationTenantBadge) GetCreatedByUserId() string`

GetCreatedByUserId returns the CreatedByUserId field if non-nil, zero value otherwise.

### GetCreatedByUserIdOk

`func (o *ModerationTenantBadge) GetCreatedByUserIdOk() (*string, bool)`

GetCreatedByUserIdOk returns a tuple with the CreatedByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByUserId

`func (o *ModerationTenantBadge) SetCreatedByUserId(v string)`

SetCreatedByUserId sets CreatedByUserId field to given value.

### HasCreatedByUserId

`func (o *ModerationTenantBadge) HasCreatedByUserId() bool`

HasCreatedByUserId returns a boolean if a field has been set.

### SetCreatedByUserIdNil

`func (o *ModerationTenantBadge) SetCreatedByUserIdNil(b bool)`

 SetCreatedByUserIdNil sets the value for CreatedByUserId to be an explicit nil

### UnsetCreatedByUserId
`func (o *ModerationTenantBadge) UnsetCreatedByUserId()`

UnsetCreatedByUserId ensures that no value is present for CreatedByUserId, not even an explicit nil
### GetTenantId

`func (o *ModerationTenantBadge) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *ModerationTenantBadge) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *ModerationTenantBadge) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetId

`func (o *ModerationTenantBadge) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ModerationTenantBadge) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ModerationTenantBadge) SetId(v string)`

SetId sets Id field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


