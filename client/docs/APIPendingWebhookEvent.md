# APIPendingWebhookEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**CommentId** | **string** |  | 
**Comment** | Pointer to [**NullableAPIPendingWebhookEventComment**](APIPendingWebhookEventComment.md) | The comment as it was when the event was created. | [optional] 
**ExternalId** | Pointer to **NullableString** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 
**TenantId** | **string** |  | 
**AttemptCount** | **float64** |  | 
**NextAttemptAt** | Pointer to **NullableTime** |  | [optional] 
**EventType** | **float64** |  | 
**Type** | **float64** |  | 
**Domain** | Pointer to **NullableString** |  | [optional] 
**LastError** | Pointer to **map[string]interface{}** |  | [optional] 
**WebhookId** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewAPIPendingWebhookEvent

`func NewAPIPendingWebhookEvent(id string, commentId string, tenantId string, attemptCount float64, eventType float64, type_ float64, ) *APIPendingWebhookEvent`

NewAPIPendingWebhookEvent instantiates a new APIPendingWebhookEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIPendingWebhookEventWithDefaults

`func NewAPIPendingWebhookEventWithDefaults() *APIPendingWebhookEvent`

NewAPIPendingWebhookEventWithDefaults instantiates a new APIPendingWebhookEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APIPendingWebhookEvent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APIPendingWebhookEvent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APIPendingWebhookEvent) SetId(v string)`

SetId sets Id field to given value.


### GetCommentId

`func (o *APIPendingWebhookEvent) GetCommentId() string`

GetCommentId returns the CommentId field if non-nil, zero value otherwise.

### GetCommentIdOk

`func (o *APIPendingWebhookEvent) GetCommentIdOk() (*string, bool)`

GetCommentIdOk returns a tuple with the CommentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommentId

`func (o *APIPendingWebhookEvent) SetCommentId(v string)`

SetCommentId sets CommentId field to given value.


### GetComment

`func (o *APIPendingWebhookEvent) GetComment() APIPendingWebhookEventComment`

GetComment returns the Comment field if non-nil, zero value otherwise.

### GetCommentOk

`func (o *APIPendingWebhookEvent) GetCommentOk() (*APIPendingWebhookEventComment, bool)`

GetCommentOk returns a tuple with the Comment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComment

`func (o *APIPendingWebhookEvent) SetComment(v APIPendingWebhookEventComment)`

SetComment sets Comment field to given value.

### HasComment

`func (o *APIPendingWebhookEvent) HasComment() bool`

HasComment returns a boolean if a field has been set.

### SetCommentNil

`func (o *APIPendingWebhookEvent) SetCommentNil(b bool)`

 SetCommentNil sets the value for Comment to be an explicit nil

### UnsetComment
`func (o *APIPendingWebhookEvent) UnsetComment()`

UnsetComment ensures that no value is present for Comment, not even an explicit nil
### GetExternalId

`func (o *APIPendingWebhookEvent) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *APIPendingWebhookEvent) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *APIPendingWebhookEvent) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *APIPendingWebhookEvent) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### SetExternalIdNil

`func (o *APIPendingWebhookEvent) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *APIPendingWebhookEvent) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
### GetCreatedAt

`func (o *APIPendingWebhookEvent) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APIPendingWebhookEvent) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APIPendingWebhookEvent) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APIPendingWebhookEvent) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APIPendingWebhookEvent) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APIPendingWebhookEvent) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetTenantId

`func (o *APIPendingWebhookEvent) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APIPendingWebhookEvent) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APIPendingWebhookEvent) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetAttemptCount

`func (o *APIPendingWebhookEvent) GetAttemptCount() float64`

GetAttemptCount returns the AttemptCount field if non-nil, zero value otherwise.

### GetAttemptCountOk

`func (o *APIPendingWebhookEvent) GetAttemptCountOk() (*float64, bool)`

GetAttemptCountOk returns a tuple with the AttemptCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttemptCount

`func (o *APIPendingWebhookEvent) SetAttemptCount(v float64)`

SetAttemptCount sets AttemptCount field to given value.


### GetNextAttemptAt

`func (o *APIPendingWebhookEvent) GetNextAttemptAt() time.Time`

GetNextAttemptAt returns the NextAttemptAt field if non-nil, zero value otherwise.

### GetNextAttemptAtOk

`func (o *APIPendingWebhookEvent) GetNextAttemptAtOk() (*time.Time, bool)`

GetNextAttemptAtOk returns a tuple with the NextAttemptAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextAttemptAt

`func (o *APIPendingWebhookEvent) SetNextAttemptAt(v time.Time)`

SetNextAttemptAt sets NextAttemptAt field to given value.

### HasNextAttemptAt

`func (o *APIPendingWebhookEvent) HasNextAttemptAt() bool`

HasNextAttemptAt returns a boolean if a field has been set.

### SetNextAttemptAtNil

`func (o *APIPendingWebhookEvent) SetNextAttemptAtNil(b bool)`

 SetNextAttemptAtNil sets the value for NextAttemptAt to be an explicit nil

### UnsetNextAttemptAt
`func (o *APIPendingWebhookEvent) UnsetNextAttemptAt()`

UnsetNextAttemptAt ensures that no value is present for NextAttemptAt, not even an explicit nil
### GetEventType

`func (o *APIPendingWebhookEvent) GetEventType() float64`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *APIPendingWebhookEvent) GetEventTypeOk() (*float64, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *APIPendingWebhookEvent) SetEventType(v float64)`

SetEventType sets EventType field to given value.


### GetType

`func (o *APIPendingWebhookEvent) GetType() float64`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *APIPendingWebhookEvent) GetTypeOk() (*float64, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *APIPendingWebhookEvent) SetType(v float64)`

SetType sets Type field to given value.


### GetDomain

`func (o *APIPendingWebhookEvent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *APIPendingWebhookEvent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *APIPendingWebhookEvent) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *APIPendingWebhookEvent) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### SetDomainNil

`func (o *APIPendingWebhookEvent) SetDomainNil(b bool)`

 SetDomainNil sets the value for Domain to be an explicit nil

### UnsetDomain
`func (o *APIPendingWebhookEvent) UnsetDomain()`

UnsetDomain ensures that no value is present for Domain, not even an explicit nil
### GetLastError

`func (o *APIPendingWebhookEvent) GetLastError() map[string]interface{}`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *APIPendingWebhookEvent) GetLastErrorOk() (*map[string]interface{}, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *APIPendingWebhookEvent) SetLastError(v map[string]interface{})`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *APIPendingWebhookEvent) HasLastError() bool`

HasLastError returns a boolean if a field has been set.

### SetLastErrorNil

`func (o *APIPendingWebhookEvent) SetLastErrorNil(b bool)`

 SetLastErrorNil sets the value for LastError to be an explicit nil

### UnsetLastError
`func (o *APIPendingWebhookEvent) UnsetLastError()`

UnsetLastError ensures that no value is present for LastError, not even an explicit nil
### GetWebhookId

`func (o *APIPendingWebhookEvent) GetWebhookId() string`

GetWebhookId returns the WebhookId field if non-nil, zero value otherwise.

### GetWebhookIdOk

`func (o *APIPendingWebhookEvent) GetWebhookIdOk() (*string, bool)`

GetWebhookIdOk returns a tuple with the WebhookId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookId

`func (o *APIPendingWebhookEvent) SetWebhookId(v string)`

SetWebhookId sets WebhookId field to given value.

### HasWebhookId

`func (o *APIPendingWebhookEvent) HasWebhookId() bool`

HasWebhookId returns a boolean if a field has been set.

### SetWebhookIdNil

`func (o *APIPendingWebhookEvent) SetWebhookIdNil(b bool)`

 SetWebhookIdNil sets the value for WebhookId to be an explicit nil

### UnsetWebhookId
`func (o *APIPendingWebhookEvent) UnsetWebhookId()`

UnsetWebhookId ensures that no value is present for WebhookId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


