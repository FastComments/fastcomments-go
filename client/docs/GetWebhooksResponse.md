# GetWebhooksResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Webhooks** | [**[]PublicWebhook**](PublicWebhook.md) |  | 

## Methods

### NewGetWebhooksResponse

`func NewGetWebhooksResponse(status APIStatus, webhooks []PublicWebhook, ) *GetWebhooksResponse`

NewGetWebhooksResponse instantiates a new GetWebhooksResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetWebhooksResponseWithDefaults

`func NewGetWebhooksResponseWithDefaults() *GetWebhooksResponse`

NewGetWebhooksResponseWithDefaults instantiates a new GetWebhooksResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetWebhooksResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetWebhooksResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetWebhooksResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetWebhooks

`func (o *GetWebhooksResponse) GetWebhooks() []PublicWebhook`

GetWebhooks returns the Webhooks field if non-nil, zero value otherwise.

### GetWebhooksOk

`func (o *GetWebhooksResponse) GetWebhooksOk() (*[]PublicWebhook, bool)`

GetWebhooksOk returns a tuple with the Webhooks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhooks

`func (o *GetWebhooksResponse) SetWebhooks(v []PublicWebhook)`

SetWebhooks sets Webhooks field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


