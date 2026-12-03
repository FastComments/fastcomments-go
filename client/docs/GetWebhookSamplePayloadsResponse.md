# GetWebhookSamplePayloadsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**APIStatus**](APIStatus.md) |  | 
**Payloads** | [**[]WebhookComment**](WebhookComment.md) |  | 

## Methods

### NewGetWebhookSamplePayloadsResponse

`func NewGetWebhookSamplePayloadsResponse(status APIStatus, payloads []WebhookComment, ) *GetWebhookSamplePayloadsResponse`

NewGetWebhookSamplePayloadsResponse instantiates a new GetWebhookSamplePayloadsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetWebhookSamplePayloadsResponseWithDefaults

`func NewGetWebhookSamplePayloadsResponseWithDefaults() *GetWebhookSamplePayloadsResponse`

NewGetWebhookSamplePayloadsResponseWithDefaults instantiates a new GetWebhookSamplePayloadsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *GetWebhookSamplePayloadsResponse) GetStatus() APIStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetWebhookSamplePayloadsResponse) GetStatusOk() (*APIStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetWebhookSamplePayloadsResponse) SetStatus(v APIStatus)`

SetStatus sets Status field to given value.


### GetPayloads

`func (o *GetWebhookSamplePayloadsResponse) GetPayloads() []WebhookComment`

GetPayloads returns the Payloads field if non-nil, zero value otherwise.

### GetPayloadsOk

`func (o *GetWebhookSamplePayloadsResponse) GetPayloadsOk() (*[]WebhookComment, bool)`

GetPayloadsOk returns a tuple with the Payloads field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayloads

`func (o *GetWebhookSamplePayloadsResponse) SetPayloads(v []WebhookComment)`

SetPayloads sets Payloads field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


