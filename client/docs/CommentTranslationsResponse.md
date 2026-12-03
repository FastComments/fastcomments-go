# CommentTranslationsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Locale** | **string** |  | 
**Translations** | [**map[string]CommentTranslationPublic**](CommentTranslationPublic.md) | Construct a type with a set of properties K of type T | 
**Failed** | **[]string** | Comment ids that failed transiently and may be retried. | 

## Methods

### NewCommentTranslationsResponse

`func NewCommentTranslationsResponse(status APIStatus, locale string, translations map[string]CommentTranslationPublic, failed []string, ) *CommentTranslationsResponse`

NewCommentTranslationsResponse instantiates a new CommentTranslationsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCommentTranslationsResponseWithDefaults

`func NewCommentTranslationsResponseWithDefaults() *CommentTranslationsResponse`

NewCommentTranslationsResponseWithDefaults instantiates a new CommentTranslationsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *CommentTranslationsResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CommentTranslationsResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CommentTranslationsResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetLocale

`func (o *CommentTranslationsResponse) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *CommentTranslationsResponse) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *CommentTranslationsResponse) SetLocale(v string)`

SetLocale sets Locale field to given value.


### GetTranslations

`func (o *CommentTranslationsResponse) GetTranslations() map[string]CommentTranslationPublic`

GetTranslations returns the Translations field if non-nil, zero value otherwise.

### GetTranslationsOk

`func (o *CommentTranslationsResponse) GetTranslationsOk() (*map[string]CommentTranslationPublic, bool)`

GetTranslationsOk returns a tuple with the Translations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslations

`func (o *CommentTranslationsResponse) SetTranslations(v map[string]CommentTranslationPublic)`

SetTranslations sets Translations field to given value.


### GetFailed

`func (o *CommentTranslationsResponse) GetFailed() []string`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *CommentTranslationsResponse) GetFailedOk() (*[]string, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *CommentTranslationsResponse) SetFailed(v []string)`

SetFailed sets Failed field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


