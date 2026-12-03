# SaveCustomEmailTemplateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Id** | Pointer to **string** | Set when a template was created. | [optional] 

## Methods

### NewSaveCustomEmailTemplateResponse

`func NewSaveCustomEmailTemplateResponse(status APIStatus, ) *SaveCustomEmailTemplateResponse`

NewSaveCustomEmailTemplateResponse instantiates a new SaveCustomEmailTemplateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSaveCustomEmailTemplateResponseWithDefaults

`func NewSaveCustomEmailTemplateResponseWithDefaults() *SaveCustomEmailTemplateResponse`

NewSaveCustomEmailTemplateResponseWithDefaults instantiates a new SaveCustomEmailTemplateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *SaveCustomEmailTemplateResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SaveCustomEmailTemplateResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SaveCustomEmailTemplateResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetId

`func (o *SaveCustomEmailTemplateResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SaveCustomEmailTemplateResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SaveCustomEmailTemplateResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SaveCustomEmailTemplateResponse) HasId() bool`

HasId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


