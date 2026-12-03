# APIQuestionConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**TenantId** | **string** |  | 
**Name** | **string** |  | 
**Question** | **string** |  | 
**HelpText** | Pointer to **NullableString** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**CreatedBy** | Pointer to **NullableString** |  | [optional] 
**UsedCount** | Pointer to **NullableFloat64** |  | [optional] 
**LastUsed** | Pointer to **NullableTime** |  | [optional] 
**Type** | **string** | One of nps, slider, star, thumbs, choice, multi, emoji, scale. Answers: nps 0-10, slider min-max, star 1-numStars, thumbs 1 (up) or 0 (down), choice &#x3D; option index, multi &#x3D; option indexes (values), emoji/scale &#x3D; option index + 1. | 
**NumStars** | Pointer to **NullableFloat64** |  | [optional] 
**Min** | Pointer to **NullableFloat64** |  | [optional] 
**Max** | Pointer to **NullableFloat64** |  | [optional] 
**DefaultValue** | Pointer to **NullableFloat64** |  | [optional] 
**LabelNegative** | Pointer to **NullableString** |  | [optional] 
**LabelPositive** | Pointer to **NullableString** |  | [optional] 
**CustomOptions** | Pointer to [**[]APIQuestionConfigOption**](APIQuestionConfigOption.md) | Option labels for choice, multi, emoji and scale questions. | [optional] 
**SubQuestionIds** | Pointer to **[]string** |  | [optional] 
**AlwaysShowSubQuestions** | Pointer to **NullableBool** |  | [optional] 
**SubQuestionConditions** | Pointer to [**[]SubQuestionCondition**](SubQuestionCondition.md) | Sub-questions listed here only show when this question&#39;s answer matches. Others always show. | [optional] 
**CommentBoxCondition** | Pointer to [**NullableQuestionCondition**](QuestionCondition.md) | When set, the comment box only shows when this question&#39;s answer matches. | [optional] 
**CommentBoxPrompt** | Pointer to **NullableString** | Placeholder for the comment box when commentBoxCondition reveals it. | [optional] 
**ReportingOrder** | Pointer to **NullableFloat64** |  | [optional] 

## Methods

### NewAPIQuestionConfig

`func NewAPIQuestionConfig(id string, tenantId string, name string, question string, type_ string, ) *APIQuestionConfig`

NewAPIQuestionConfig instantiates a new APIQuestionConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIQuestionConfigWithDefaults

`func NewAPIQuestionConfigWithDefaults() *APIQuestionConfig`

NewAPIQuestionConfigWithDefaults instantiates a new APIQuestionConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIQuestionConfig) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIQuestionConfig) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIQuestionConfig) SetId(v string)`

SetId sets Id field to given value.


### GetTenantId

`func (o *APIQuestionConfig) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIQuestionConfig) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIQuestionConfig) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetName

`func (o *APIQuestionConfig) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *APIQuestionConfig) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *APIQuestionConfig) SetName(v string)`

SetName sets Name field to given value.


### GetQuestion

`func (o *APIQuestionConfig) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *APIQuestionConfig) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *APIQuestionConfig) SetQuestion(v string)`

SetQuestion sets Question field to given value.


### GetHelpText

`func (o *APIQuestionConfig) GetHelpText() string`

GetHelpText returns the HelpText field if non-nil, zero value otherwise.

### GetHelpTextOk

`func (o *APIQuestionConfig) GetHelpTextOk() (*string, bool)`

GetHelpTextOk returns a tuple with the HelpText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHelpText

`func (o *APIQuestionConfig) SetHelpText(v string)`

SetHelpText sets HelpText field to given value.

### HasHelpText

`func (o *APIQuestionConfig) HasHelpText() bool`

HasHelpText returns a boolean if a field has been set.

### SetHelpTextNil

`func (o *APIQuestionConfig) SetHelpTextNil(b bool)`

 SetHelpTextNil sets the value for HelpText to be an explicit nil

### UnsetHelpText
`func (o *APIQuestionConfig) UnsetHelpText()`

UnsetHelpText ensures that no value is present for HelpText, not even an explicit nil
### GetCreatedAt

`func (o *APIQuestionConfig) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIQuestionConfig) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIQuestionConfig) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APIQuestionConfig) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APIQuestionConfig) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APIQuestionConfig) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetCreatedBy

`func (o *APIQuestionConfig) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *APIQuestionConfig) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *APIQuestionConfig) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *APIQuestionConfig) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### SetCreatedByNil

`func (o *APIQuestionConfig) SetCreatedByNil(b bool)`

 SetCreatedByNil sets the value for CreatedBy to be an explicit nil

### UnsetCreatedBy
`func (o *APIQuestionConfig) UnsetCreatedBy()`

UnsetCreatedBy ensures that no value is present for CreatedBy, not even an explicit nil
### GetUsedCount

`func (o *APIQuestionConfig) GetUsedCount() float64`

GetUsedCount returns the UsedCount field if non-nil, zero value otherwise.

### GetUsedCountOk

`func (o *APIQuestionConfig) GetUsedCountOk() (*float64, bool)`

GetUsedCountOk returns a tuple with the UsedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedCount

`func (o *APIQuestionConfig) SetUsedCount(v float64)`

SetUsedCount sets UsedCount field to given value.

### HasUsedCount

`func (o *APIQuestionConfig) HasUsedCount() bool`

HasUsedCount returns a boolean if a field has been set.

### SetUsedCountNil

`func (o *APIQuestionConfig) SetUsedCountNil(b bool)`

 SetUsedCountNil sets the value for UsedCount to be an explicit nil

### UnsetUsedCount
`func (o *APIQuestionConfig) UnsetUsedCount()`

UnsetUsedCount ensures that no value is present for UsedCount, not even an explicit nil
### GetLastUsed

`func (o *APIQuestionConfig) GetLastUsed() time.Time`

GetLastUsed returns the LastUsed field if non-nil, zero value otherwise.

### GetLastUsedOk

`func (o *APIQuestionConfig) GetLastUsedOk() (*time.Time, bool)`

GetLastUsedOk returns a tuple with the LastUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUsed

`func (o *APIQuestionConfig) SetLastUsed(v time.Time)`

SetLastUsed sets LastUsed field to given value.

### HasLastUsed

`func (o *APIQuestionConfig) HasLastUsed() bool`

HasLastUsed returns a boolean if a field has been set.

### SetLastUsedNil

`func (o *APIQuestionConfig) SetLastUsedNil(b bool)`

 SetLastUsedNil sets the value for LastUsed to be an explicit nil

### UnsetLastUsed
`func (o *APIQuestionConfig) UnsetLastUsed()`

UnsetLastUsed ensures that no value is present for LastUsed, not even an explicit nil
### GetType

`func (o *APIQuestionConfig) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIQuestionConfig) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIQuestionConfig) SetType(v string)`

SetType sets Type field to given value.


### GetNumStars

`func (o *APIQuestionConfig) GetNumStars() float64`

GetNumStars returns the NumStars field if non-nil, zero value otherwise.

### GetNumStarsOk

`func (o *APIQuestionConfig) GetNumStarsOk() (*float64, bool)`

GetNumStarsOk returns a tuple with the NumStars field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumStars

`func (o *APIQuestionConfig) SetNumStars(v float64)`

SetNumStars sets NumStars field to given value.

### HasNumStars

`func (o *APIQuestionConfig) HasNumStars() bool`

HasNumStars returns a boolean if a field has been set.

### SetNumStarsNil

`func (o *APIQuestionConfig) SetNumStarsNil(b bool)`

 SetNumStarsNil sets the value for NumStars to be an explicit nil

### UnsetNumStars
`func (o *APIQuestionConfig) UnsetNumStars()`

UnsetNumStars ensures that no value is present for NumStars, not even an explicit nil
### GetMin

`func (o *APIQuestionConfig) GetMin() float64`

GetMin returns the Min field if non-nil, zero value otherwise.

### GetMinOk

`func (o *APIQuestionConfig) GetMinOk() (*float64, bool)`

GetMinOk returns a tuple with the Min field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMin

`func (o *APIQuestionConfig) SetMin(v float64)`

SetMin sets Min field to given value.

### HasMin

`func (o *APIQuestionConfig) HasMin() bool`

HasMin returns a boolean if a field has been set.

### SetMinNil

`func (o *APIQuestionConfig) SetMinNil(b bool)`

 SetMinNil sets the value for Min to be an explicit nil

### UnsetMin
`func (o *APIQuestionConfig) UnsetMin()`

UnsetMin ensures that no value is present for Min, not even an explicit nil
### GetMax

`func (o *APIQuestionConfig) GetMax() float64`

GetMax returns the Max field if non-nil, zero value otherwise.

### GetMaxOk

`func (o *APIQuestionConfig) GetMaxOk() (*float64, bool)`

GetMaxOk returns a tuple with the Max field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMax

`func (o *APIQuestionConfig) SetMax(v float64)`

SetMax sets Max field to given value.

### HasMax

`func (o *APIQuestionConfig) HasMax() bool`

HasMax returns a boolean if a field has been set.

### SetMaxNil

`func (o *APIQuestionConfig) SetMaxNil(b bool)`

 SetMaxNil sets the value for Max to be an explicit nil

### UnsetMax
`func (o *APIQuestionConfig) UnsetMax()`

UnsetMax ensures that no value is present for Max, not even an explicit nil
### GetDefaultValue

`func (o *APIQuestionConfig) GetDefaultValue() float64`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *APIQuestionConfig) GetDefaultValueOk() (*float64, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *APIQuestionConfig) SetDefaultValue(v float64)`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *APIQuestionConfig) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.

### SetDefaultValueNil

`func (o *APIQuestionConfig) SetDefaultValueNil(b bool)`

 SetDefaultValueNil sets the value for DefaultValue to be an explicit nil

### UnsetDefaultValue
`func (o *APIQuestionConfig) UnsetDefaultValue()`

UnsetDefaultValue ensures that no value is present for DefaultValue, not even an explicit nil
### GetLabelNegative

`func (o *APIQuestionConfig) GetLabelNegative() string`

GetLabelNegative returns the LabelNegative field if non-nil, zero value otherwise.

### GetLabelNegativeOk

`func (o *APIQuestionConfig) GetLabelNegativeOk() (*string, bool)`

GetLabelNegativeOk returns a tuple with the LabelNegative field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabelNegative

`func (o *APIQuestionConfig) SetLabelNegative(v string)`

SetLabelNegative sets LabelNegative field to given value.

### HasLabelNegative

`func (o *APIQuestionConfig) HasLabelNegative() bool`

HasLabelNegative returns a boolean if a field has been set.

### SetLabelNegativeNil

`func (o *APIQuestionConfig) SetLabelNegativeNil(b bool)`

 SetLabelNegativeNil sets the value for LabelNegative to be an explicit nil

### UnsetLabelNegative
`func (o *APIQuestionConfig) UnsetLabelNegative()`

UnsetLabelNegative ensures that no value is present for LabelNegative, not even an explicit nil
### GetLabelPositive

`func (o *APIQuestionConfig) GetLabelPositive() string`

GetLabelPositive returns the LabelPositive field if non-nil, zero value otherwise.

### GetLabelPositiveOk

`func (o *APIQuestionConfig) GetLabelPositiveOk() (*string, bool)`

GetLabelPositiveOk returns a tuple with the LabelPositive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabelPositive

`func (o *APIQuestionConfig) SetLabelPositive(v string)`

SetLabelPositive sets LabelPositive field to given value.

### HasLabelPositive

`func (o *APIQuestionConfig) HasLabelPositive() bool`

HasLabelPositive returns a boolean if a field has been set.

### SetLabelPositiveNil

`func (o *APIQuestionConfig) SetLabelPositiveNil(b bool)`

 SetLabelPositiveNil sets the value for LabelPositive to be an explicit nil

### UnsetLabelPositive
`func (o *APIQuestionConfig) UnsetLabelPositive()`

UnsetLabelPositive ensures that no value is present for LabelPositive, not even an explicit nil
### GetCustomOptions

`func (o *APIQuestionConfig) GetCustomOptions() []APIQuestionConfigOption`

GetCustomOptions returns the CustomOptions field if non-nil, zero value otherwise.

### GetCustomOptionsOk

`func (o *APIQuestionConfig) GetCustomOptionsOk() (*[]APIQuestionConfigOption, bool)`

GetCustomOptionsOk returns a tuple with the CustomOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomOptions

`func (o *APIQuestionConfig) SetCustomOptions(v []APIQuestionConfigOption)`

SetCustomOptions sets CustomOptions field to given value.

### HasCustomOptions

`func (o *APIQuestionConfig) HasCustomOptions() bool`

HasCustomOptions returns a boolean if a field has been set.

### SetCustomOptionsNil

`func (o *APIQuestionConfig) SetCustomOptionsNil(b bool)`

 SetCustomOptionsNil sets the value for CustomOptions to be an explicit nil

### UnsetCustomOptions
`func (o *APIQuestionConfig) UnsetCustomOptions()`

UnsetCustomOptions ensures that no value is present for CustomOptions, not even an explicit nil
### GetSubQuestionIds

`func (o *APIQuestionConfig) GetSubQuestionIds() []string`

GetSubQuestionIds returns the SubQuestionIds field if non-nil, zero value otherwise.

### GetSubQuestionIdsOk

`func (o *APIQuestionConfig) GetSubQuestionIdsOk() (*[]string, bool)`

GetSubQuestionIdsOk returns a tuple with the SubQuestionIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubQuestionIds

`func (o *APIQuestionConfig) SetSubQuestionIds(v []string)`

SetSubQuestionIds sets SubQuestionIds field to given value.

### HasSubQuestionIds

`func (o *APIQuestionConfig) HasSubQuestionIds() bool`

HasSubQuestionIds returns a boolean if a field has been set.

### SetSubQuestionIdsNil

`func (o *APIQuestionConfig) SetSubQuestionIdsNil(b bool)`

 SetSubQuestionIdsNil sets the value for SubQuestionIds to be an explicit nil

### UnsetSubQuestionIds
`func (o *APIQuestionConfig) UnsetSubQuestionIds()`

UnsetSubQuestionIds ensures that no value is present for SubQuestionIds, not even an explicit nil
### GetAlwaysShowSubQuestions

`func (o *APIQuestionConfig) GetAlwaysShowSubQuestions() bool`

GetAlwaysShowSubQuestions returns the AlwaysShowSubQuestions field if non-nil, zero value otherwise.

### GetAlwaysShowSubQuestionsOk

`func (o *APIQuestionConfig) GetAlwaysShowSubQuestionsOk() (*bool, bool)`

GetAlwaysShowSubQuestionsOk returns a tuple with the AlwaysShowSubQuestions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlwaysShowSubQuestions

`func (o *APIQuestionConfig) SetAlwaysShowSubQuestions(v bool)`

SetAlwaysShowSubQuestions sets AlwaysShowSubQuestions field to given value.

### HasAlwaysShowSubQuestions

`func (o *APIQuestionConfig) HasAlwaysShowSubQuestions() bool`

HasAlwaysShowSubQuestions returns a boolean if a field has been set.

### SetAlwaysShowSubQuestionsNil

`func (o *APIQuestionConfig) SetAlwaysShowSubQuestionsNil(b bool)`

 SetAlwaysShowSubQuestionsNil sets the value for AlwaysShowSubQuestions to be an explicit nil

### UnsetAlwaysShowSubQuestions
`func (o *APIQuestionConfig) UnsetAlwaysShowSubQuestions()`

UnsetAlwaysShowSubQuestions ensures that no value is present for AlwaysShowSubQuestions, not even an explicit nil
### GetSubQuestionConditions

`func (o *APIQuestionConfig) GetSubQuestionConditions() []SubQuestionCondition`

GetSubQuestionConditions returns the SubQuestionConditions field if non-nil, zero value otherwise.

### GetSubQuestionConditionsOk

`func (o *APIQuestionConfig) GetSubQuestionConditionsOk() (*[]SubQuestionCondition, bool)`

GetSubQuestionConditionsOk returns a tuple with the SubQuestionConditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubQuestionConditions

`func (o *APIQuestionConfig) SetSubQuestionConditions(v []SubQuestionCondition)`

SetSubQuestionConditions sets SubQuestionConditions field to given value.

### HasSubQuestionConditions

`func (o *APIQuestionConfig) HasSubQuestionConditions() bool`

HasSubQuestionConditions returns a boolean if a field has been set.

### SetSubQuestionConditionsNil

`func (o *APIQuestionConfig) SetSubQuestionConditionsNil(b bool)`

 SetSubQuestionConditionsNil sets the value for SubQuestionConditions to be an explicit nil

### UnsetSubQuestionConditions
`func (o *APIQuestionConfig) UnsetSubQuestionConditions()`

UnsetSubQuestionConditions ensures that no value is present for SubQuestionConditions, not even an explicit nil
### GetCommentBoxCondition

`func (o *APIQuestionConfig) GetCommentBoxCondition() QuestionCondition`

GetCommentBoxCondition returns the CommentBoxCondition field if non-nil, zero value otherwise.

### GetCommentBoxConditionOk

`func (o *APIQuestionConfig) GetCommentBoxConditionOk() (*QuestionCondition, bool)`

GetCommentBoxConditionOk returns a tuple with the CommentBoxCondition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentBoxCondition

`func (o *APIQuestionConfig) SetCommentBoxCondition(v QuestionCondition)`

SetCommentBoxCondition sets CommentBoxCondition field to given value.

### HasCommentBoxCondition

`func (o *APIQuestionConfig) HasCommentBoxCondition() bool`

HasCommentBoxCondition returns a boolean if a field has been set.

### SetCommentBoxConditionNil

`func (o *APIQuestionConfig) SetCommentBoxConditionNil(b bool)`

 SetCommentBoxConditionNil sets the value for CommentBoxCondition to be an explicit nil

### UnsetCommentBoxCondition
`func (o *APIQuestionConfig) UnsetCommentBoxCondition()`

UnsetCommentBoxCondition ensures that no value is present for CommentBoxCondition, not even an explicit nil
### GetCommentBoxPrompt

`func (o *APIQuestionConfig) GetCommentBoxPrompt() string`

GetCommentBoxPrompt returns the CommentBoxPrompt field if non-nil, zero value otherwise.

### GetCommentBoxPromptOk

`func (o *APIQuestionConfig) GetCommentBoxPromptOk() (*string, bool)`

GetCommentBoxPromptOk returns a tuple with the CommentBoxPrompt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentBoxPrompt

`func (o *APIQuestionConfig) SetCommentBoxPrompt(v string)`

SetCommentBoxPrompt sets CommentBoxPrompt field to given value.

### HasCommentBoxPrompt

`func (o *APIQuestionConfig) HasCommentBoxPrompt() bool`

HasCommentBoxPrompt returns a boolean if a field has been set.

### SetCommentBoxPromptNil

`func (o *APIQuestionConfig) SetCommentBoxPromptNil(b bool)`

 SetCommentBoxPromptNil sets the value for CommentBoxPrompt to be an explicit nil

### UnsetCommentBoxPrompt
`func (o *APIQuestionConfig) UnsetCommentBoxPrompt()`

UnsetCommentBoxPrompt ensures that no value is present for CommentBoxPrompt, not even an explicit nil
### GetReportingOrder

`func (o *APIQuestionConfig) GetReportingOrder() float64`

GetReportingOrder returns the ReportingOrder field if non-nil, zero value otherwise.

### GetReportingOrderOk

`func (o *APIQuestionConfig) GetReportingOrderOk() (*float64, bool)`

GetReportingOrderOk returns a tuple with the ReportingOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportingOrder

`func (o *APIQuestionConfig) SetReportingOrder(v float64)`

SetReportingOrder sets ReportingOrder field to given value.

### HasReportingOrder

`func (o *APIQuestionConfig) HasReportingOrder() bool`

HasReportingOrder returns a boolean if a field has been set.

### SetReportingOrderNil

`func (o *APIQuestionConfig) SetReportingOrderNil(b bool)`

 SetReportingOrderNil sets the value for ReportingOrder to be an explicit nil

### UnsetReportingOrder
`func (o *APIQuestionConfig) UnsetReportingOrder()`

UnsetReportingOrder ensures that no value is present for ReportingOrder, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


