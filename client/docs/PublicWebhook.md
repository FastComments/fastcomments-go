# PublicWebhook

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Url** | **string** |  | 
**Event** | [**WebhookEventName**](WebhookEventName.md) |  | 
**Domain** | **string** |  | 
**Method** | [**WebhookHTTPMethod**](WebhookHTTPMethod.md) |  | 
**Source** | [**WebhookSource**](WebhookSource.md) |  | 
**Enabled** | **bool** |  | 
**CreatedAt** | **time.Time** |  | 
**LastSuccessAt** | Pointer to **time.Time** |  | [optional] 
**LastFailureAt** | Pointer to **time.Time** |  | [optional] 
**FailingSince** | Pointer to **time.Time** |  | [optional] 
**DisabledAt** | Pointer to **time.Time** |  | [optional] 
**DisabledReason** | Pointer to **string** |  | [optional] 

## Methods

### NewPublicWebhook

`func NewPublicWebhook(id string, url string, event WebhookEventName, domain string, method WebhookHTTPMethod, source WebhookSource, enabled bool, createdAt time.Time, ) *PublicWebhook`

NewPublicWebhook instantiates a new PublicWebhook object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPublicWebhookWithDefaults

`func NewPublicWebhookWithDefaults() *PublicWebhook`

NewPublicWebhookWithDefaults instantiates a new PublicWebhook object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PublicWebhook) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PublicWebhook) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PublicWebhook) SetId(v string)`

SetId sets Id field to given value.


### GetUrl

`func (o *PublicWebhook) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *PublicWebhook) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *PublicWebhook) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetEvent

`func (o *PublicWebhook) GetEvent() WebhookEventName`

GetEvent returns the Event field if non-nil, zero value otherwise.

### GetEventOk

`func (o *PublicWebhook) GetEventOk() (*WebhookEventName, bool)`

GetEventOk returns a tuple with the Event field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvent

`func (o *PublicWebhook) SetEvent(v WebhookEventName)`

SetEvent sets Event field to given value.


### GetDomain

`func (o *PublicWebhook) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *PublicWebhook) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *PublicWebhook) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetMethod

`func (o *PublicWebhook) GetMethod() WebhookHTTPMethod`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *PublicWebhook) GetMethodOk() (*WebhookHTTPMethod, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *PublicWebhook) SetMethod(v WebhookHTTPMethod)`

SetMethod sets Method field to given value.


### GetSource

`func (o *PublicWebhook) GetSource() WebhookSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *PublicWebhook) GetSourceOk() (*WebhookSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *PublicWebhook) SetSource(v WebhookSource)`

SetSource sets Source field to given value.


### GetEnabled

`func (o *PublicWebhook) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *PublicWebhook) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *PublicWebhook) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetCreatedAt

`func (o *PublicWebhook) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PublicWebhook) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PublicWebhook) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetLastSuccessAt

`func (o *PublicWebhook) GetLastSuccessAt() time.Time`

GetLastSuccessAt returns the LastSuccessAt field if non-nil, zero value otherwise.

### GetLastSuccessAtOk

`func (o *PublicWebhook) GetLastSuccessAtOk() (*time.Time, bool)`

GetLastSuccessAtOk returns a tuple with the LastSuccessAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSuccessAt

`func (o *PublicWebhook) SetLastSuccessAt(v time.Time)`

SetLastSuccessAt sets LastSuccessAt field to given value.

### HasLastSuccessAt

`func (o *PublicWebhook) HasLastSuccessAt() bool`

HasLastSuccessAt returns a boolean if a field has been set.

### GetLastFailureAt

`func (o *PublicWebhook) GetLastFailureAt() time.Time`

GetLastFailureAt returns the LastFailureAt field if non-nil, zero value otherwise.

### GetLastFailureAtOk

`func (o *PublicWebhook) GetLastFailureAtOk() (*time.Time, bool)`

GetLastFailureAtOk returns a tuple with the LastFailureAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastFailureAt

`func (o *PublicWebhook) SetLastFailureAt(v time.Time)`

SetLastFailureAt sets LastFailureAt field to given value.

### HasLastFailureAt

`func (o *PublicWebhook) HasLastFailureAt() bool`

HasLastFailureAt returns a boolean if a field has been set.

### GetFailingSince

`func (o *PublicWebhook) GetFailingSince() time.Time`

GetFailingSince returns the FailingSince field if non-nil, zero value otherwise.

### GetFailingSinceOk

`func (o *PublicWebhook) GetFailingSinceOk() (*time.Time, bool)`

GetFailingSinceOk returns a tuple with the FailingSince field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailingSince

`func (o *PublicWebhook) SetFailingSince(v time.Time)`

SetFailingSince sets FailingSince field to given value.

### HasFailingSince

`func (o *PublicWebhook) HasFailingSince() bool`

HasFailingSince returns a boolean if a field has been set.

### GetDisabledAt

`func (o *PublicWebhook) GetDisabledAt() time.Time`

GetDisabledAt returns the DisabledAt field if non-nil, zero value otherwise.

### GetDisabledAtOk

`func (o *PublicWebhook) GetDisabledAtOk() (*time.Time, bool)`

GetDisabledAtOk returns a tuple with the DisabledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledAt

`func (o *PublicWebhook) SetDisabledAt(v time.Time)`

SetDisabledAt sets DisabledAt field to given value.

### HasDisabledAt

`func (o *PublicWebhook) HasDisabledAt() bool`

HasDisabledAt returns a boolean if a field has been set.

### GetDisabledReason

`func (o *PublicWebhook) GetDisabledReason() string`

GetDisabledReason returns the DisabledReason field if non-nil, zero value otherwise.

### GetDisabledReasonOk

`func (o *PublicWebhook) GetDisabledReasonOk() (*string, bool)`

GetDisabledReasonOk returns a tuple with the DisabledReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledReason

`func (o *PublicWebhook) SetDisabledReason(v string)`

SetDisabledReason sets DisabledReason field to given value.

### HasDisabledReason

`func (o *PublicWebhook) HasDisabledReason() bool`

HasDisabledReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


