# CreateWebhookParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Where events are delivered. Must be http(s). | 
**Event** | [**WebhookEventName**](WebhookEventName.md) |  | 
**Domain** | Pointer to **string** | A domain from your account configuration, or &#39;*&#39; (the default) for every domain. | [optional] 
**Method** | Pointer to [**WebhookHTTPMethod**](WebhookHTTPMethod.md) |  | [optional] 

## Methods

### NewCreateWebhookParams

`func NewCreateWebhookParams(url string, event WebhookEventName, ) *CreateWebhookParams`

NewCreateWebhookParams instantiates a new CreateWebhookParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateWebhookParamsWithDefaults

`func NewCreateWebhookParamsWithDefaults() *CreateWebhookParams`

NewCreateWebhookParamsWithDefaults instantiates a new CreateWebhookParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *CreateWebhookParams) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CreateWebhookParams) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CreateWebhookParams) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetEvent

`func (o *CreateWebhookParams) GetEvent() WebhookEventName`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *CreateWebhookParams) GetEventOk() (*WebhookEventName, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *CreateWebhookParams) SetEvent(v WebhookEventName)`

SetEvent sets Event field to given value.


### GetDomain

`func (o *CreateWebhookParams) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *CreateWebhookParams) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *CreateWebhookParams) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *CreateWebhookParams) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetMethod

`func (o *CreateWebhookParams) GetMethod() WebhookHTTPMethod`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *CreateWebhookParams) GetMethodOk() (*WebhookHTTPMethod, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *CreateWebhookParams) SetMethod(v WebhookHTTPMethod)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *CreateWebhookParams) HasMethod() bool`

HasMethod returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


