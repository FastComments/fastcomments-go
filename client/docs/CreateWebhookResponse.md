# CreateWebhookResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Webhook** | [**PublicWebhook**](PublicWebhook.md) |  | 

## Methods

### NewCreateWebhookResponse

`func NewCreateWebhookResponse(status APIStatus, webhook PublicWebhook, ) *CreateWebhookResponse`

NewCreateWebhookResponse instantiates a new CreateWebhookResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateWebhookResponseWithDefaults

`func NewCreateWebhookResponseWithDefaults() *CreateWebhookResponse`

NewCreateWebhookResponseWithDefaults instantiates a new CreateWebhookResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *CreateWebhookResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreateWebhookResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreateWebhookResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetWebhook

`func (o *CreateWebhookResponse) GetWebhook() PublicWebhook`

GetWebhook returns the Webhook field if non-nil, zero value otherwise.

### GetWebhookOk

`func (o *CreateWebhookResponse) GetWebhookOk() (*PublicWebhook, bool)`

GetWebhookOk returns a tuple with the Webhook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhook

`func (o *CreateWebhookResponse) SetWebhook(v PublicWebhook)`

SetWebhook sets Webhook field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


