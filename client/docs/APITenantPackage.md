# APITenantPackage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Name** | **string** |  | 
**TenantId** | **string** |  | 
**MonthlyCostUSD** | Pointer to **NullableFloat64** |  | [optional] 
**YearlyCostUSD** | Pointer to **NullableFloat64** |  | [optional] 
**MaxMonthlyPageLoads** | Pointer to **NullableFloat64** |  | [optional] 
**MaxMonthlyAPICredits** | Pointer to **NullableFloat64** |  | [optional] 
**MaxMonthlyComments** | Pointer to **NullableFloat64** |  | [optional] 
**MaxConcurrentUsers** | Pointer to **NullableFloat64** |  | [optional] 
**MaxTenantUsers** | Pointer to **NullableFloat64** |  | [optional] 
**MaxSSOUsers** | Pointer to **NullableFloat64** |  | [optional] 
**MaxModerators** | Pointer to **NullableFloat64** |  | [optional] 
**MaxDomains** | Pointer to **NullableFloat64** |  | [optional] 
**HasDebranding** | Pointer to **NullableBool** |  | [optional] 
**HasWhiteLabeling** | Pointer to **NullableBool** |  | [optional] 
**ForWhoText** | Pointer to **NullableString** |  | [optional] 
**FeatureTaglines** | Pointer to **[]string** |  | [optional] 
**HasFlexPricing** | Pointer to **NullableBool** |  | [optional] 
**FlexPageLoadCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexPageLoadUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexCommentCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexCommentUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexSSOUserCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexSSOUserUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexAPICreditCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexAPICreditUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexModeratorCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexModeratorUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexAdminCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexAdminUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexDomainCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**FlexDomainUnit** | Pointer to **NullableFloat64** |  | [optional] 
**FlexMinimumCostCents** | Pointer to **NullableFloat64** |  | [optional] 
**CreatedAt** | Pointer to **NullableTime** |  | [optional] 

## Methods

### NewAPITenantPackage

`func NewAPITenantPackage(id string, name string, tenantId string, ) *APITenantPackage`

NewAPITenantPackage instantiates a new APITenantPackage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPITenantPackageWithDefaults

`func NewAPITenantPackageWithDefaults() *APITenantPackage`

NewAPITenantPackageWithDefaults instantiates a new APITenantPackage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *APITenantPackage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *APITenantPackage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *APITenantPackage) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *APITenantPackage) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *APITenantPackage) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *APITenantPackage) SetName(v string)`

SetName sets Name field to given value.


### GetTenantId

`func (o *APITenantPackage) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *APITenantPackage) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *APITenantPackage) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetMonthlyCostUSD

`func (o *APITenantPackage) GetMonthlyCostUSD() float64`

GetMonthlyCostUSD returns the MonthlyCostUSD field if non-nil, zero value otherwise.

### GetMonthlyCostUSDOk

`func (o *APITenantPackage) GetMonthlyCostUSDOk() (*float64, bool)`

GetMonthlyCostUSDOk returns a tuple with the MonthlyCostUSD field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyCostUSD

`func (o *APITenantPackage) SetMonthlyCostUSD(v float64)`

SetMonthlyCostUSD sets MonthlyCostUSD field to given value.

### HasMonthlyCostUSD

`func (o *APITenantPackage) HasMonthlyCostUSD() bool`

HasMonthlyCostUSD returns a boolean if a field has been set.

### SetMonthlyCostUSDNil

`func (o *APITenantPackage) SetMonthlyCostUSDNil(b bool)`

 SetMonthlyCostUSDNil sets the value for MonthlyCostUSD to be an explicit nil

### UnsetMonthlyCostUSD
`func (o *APITenantPackage) UnsetMonthlyCostUSD()`

UnsetMonthlyCostUSD ensures that no value is present for MonthlyCostUSD, not even an explicit nil
### GetYearlyCostUSD

`func (o *APITenantPackage) GetYearlyCostUSD() float64`

GetYearlyCostUSD returns the YearlyCostUSD field if non-nil, zero value otherwise.

### GetYearlyCostUSDOk

`func (o *APITenantPackage) GetYearlyCostUSDOk() (*float64, bool)`

GetYearlyCostUSDOk returns a tuple with the YearlyCostUSD field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYearlyCostUSD

`func (o *APITenantPackage) SetYearlyCostUSD(v float64)`

SetYearlyCostUSD sets YearlyCostUSD field to given value.

### HasYearlyCostUSD

`func (o *APITenantPackage) HasYearlyCostUSD() bool`

HasYearlyCostUSD returns a boolean if a field has been set.

### SetYearlyCostUSDNil

`func (o *APITenantPackage) SetYearlyCostUSDNil(b bool)`

 SetYearlyCostUSDNil sets the value for YearlyCostUSD to be an explicit nil

### UnsetYearlyCostUSD
`func (o *APITenantPackage) UnsetYearlyCostUSD()`

UnsetYearlyCostUSD ensures that no value is present for YearlyCostUSD, not even an explicit nil
### GetMaxMonthlyPageLoads

`func (o *APITenantPackage) GetMaxMonthlyPageLoads() float64`

GetMaxMonthlyPageLoads returns the MaxMonthlyPageLoads field if non-nil, zero value otherwise.

### GetMaxMonthlyPageLoadsOk

`func (o *APITenantPackage) GetMaxMonthlyPageLoadsOk() (*float64, bool)`

GetMaxMonthlyPageLoadsOk returns a tuple with the MaxMonthlyPageLoads field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMonthlyPageLoads

`func (o *APITenantPackage) SetMaxMonthlyPageLoads(v float64)`

SetMaxMonthlyPageLoads sets MaxMonthlyPageLoads field to given value.

### HasMaxMonthlyPageLoads

`func (o *APITenantPackage) HasMaxMonthlyPageLoads() bool`

HasMaxMonthlyPageLoads returns a boolean if a field has been set.

### SetMaxMonthlyPageLoadsNil

`func (o *APITenantPackage) SetMaxMonthlyPageLoadsNil(b bool)`

 SetMaxMonthlyPageLoadsNil sets the value for MaxMonthlyPageLoads to be an explicit nil

### UnsetMaxMonthlyPageLoads
`func (o *APITenantPackage) UnsetMaxMonthlyPageLoads()`

UnsetMaxMonthlyPageLoads ensures that no value is present for MaxMonthlyPageLoads, not even an explicit nil
### GetMaxMonthlyAPICredits

`func (o *APITenantPackage) GetMaxMonthlyAPICredits() float64`

GetMaxMonthlyAPICredits returns the MaxMonthlyAPICredits field if non-nil, zero value otherwise.

### GetMaxMonthlyAPICreditsOk

`func (o *APITenantPackage) GetMaxMonthlyAPICreditsOk() (*float64, bool)`

GetMaxMonthlyAPICreditsOk returns a tuple with the MaxMonthlyAPICredits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMonthlyAPICredits

`func (o *APITenantPackage) SetMaxMonthlyAPICredits(v float64)`

SetMaxMonthlyAPICredits sets MaxMonthlyAPICredits field to given value.

### HasMaxMonthlyAPICredits

`func (o *APITenantPackage) HasMaxMonthlyAPICredits() bool`

HasMaxMonthlyAPICredits returns a boolean if a field has been set.

### SetMaxMonthlyAPICreditsNil

`func (o *APITenantPackage) SetMaxMonthlyAPICreditsNil(b bool)`

 SetMaxMonthlyAPICreditsNil sets the value for MaxMonthlyAPICredits to be an explicit nil

### UnsetMaxMonthlyAPICredits
`func (o *APITenantPackage) UnsetMaxMonthlyAPICredits()`

UnsetMaxMonthlyAPICredits ensures that no value is present for MaxMonthlyAPICredits, not even an explicit nil
### GetMaxMonthlyComments

`func (o *APITenantPackage) GetMaxMonthlyComments() float64`

GetMaxMonthlyComments returns the MaxMonthlyComments field if non-nil, zero value otherwise.

### GetMaxMonthlyCommentsOk

`func (o *APITenantPackage) GetMaxMonthlyCommentsOk() (*float64, bool)`

GetMaxMonthlyCommentsOk returns a tuple with the MaxMonthlyComments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMonthlyComments

`func (o *APITenantPackage) SetMaxMonthlyComments(v float64)`

SetMaxMonthlyComments sets MaxMonthlyComments field to given value.

### HasMaxMonthlyComments

`func (o *APITenantPackage) HasMaxMonthlyComments() bool`

HasMaxMonthlyComments returns a boolean if a field has been set.

### SetMaxMonthlyCommentsNil

`func (o *APITenantPackage) SetMaxMonthlyCommentsNil(b bool)`

 SetMaxMonthlyCommentsNil sets the value for MaxMonthlyComments to be an explicit nil

### UnsetMaxMonthlyComments
`func (o *APITenantPackage) UnsetMaxMonthlyComments()`

UnsetMaxMonthlyComments ensures that no value is present for MaxMonthlyComments, not even an explicit nil
### GetMaxConcurrentUsers

`func (o *APITenantPackage) GetMaxConcurrentUsers() float64`

GetMaxConcurrentUsers returns the MaxConcurrentUsers field if non-nil, zero value otherwise.

### GetMaxConcurrentUsersOk

`func (o *APITenantPackage) GetMaxConcurrentUsersOk() (*float64, bool)`

GetMaxConcurrentUsersOk returns a tuple with the MaxConcurrentUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxConcurrentUsers

`func (o *APITenantPackage) SetMaxConcurrentUsers(v float64)`

SetMaxConcurrentUsers sets MaxConcurrentUsers field to given value.

### HasMaxConcurrentUsers

`func (o *APITenantPackage) HasMaxConcurrentUsers() bool`

HasMaxConcurrentUsers returns a boolean if a field has been set.

### SetMaxConcurrentUsersNil

`func (o *APITenantPackage) SetMaxConcurrentUsersNil(b bool)`

 SetMaxConcurrentUsersNil sets the value for MaxConcurrentUsers to be an explicit nil

### UnsetMaxConcurrentUsers
`func (o *APITenantPackage) UnsetMaxConcurrentUsers()`

UnsetMaxConcurrentUsers ensures that no value is present for MaxConcurrentUsers, not even an explicit nil
### GetMaxTenantUsers

`func (o *APITenantPackage) GetMaxTenantUsers() float64`

GetMaxTenantUsers returns the MaxTenantUsers field if non-nil, zero value otherwise.

### GetMaxTenantUsersOk

`func (o *APITenantPackage) GetMaxTenantUsersOk() (*float64, bool)`

GetMaxTenantUsersOk returns a tuple with the MaxTenantUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxTenantUsers

`func (o *APITenantPackage) SetMaxTenantUsers(v float64)`

SetMaxTenantUsers sets MaxTenantUsers field to given value.

### HasMaxTenantUsers

`func (o *APITenantPackage) HasMaxTenantUsers() bool`

HasMaxTenantUsers returns a boolean if a field has been set.

### SetMaxTenantUsersNil

`func (o *APITenantPackage) SetMaxTenantUsersNil(b bool)`

 SetMaxTenantUsersNil sets the value for MaxTenantUsers to be an explicit nil

### UnsetMaxTenantUsers
`func (o *APITenantPackage) UnsetMaxTenantUsers()`

UnsetMaxTenantUsers ensures that no value is present for MaxTenantUsers, not even an explicit nil
### GetMaxSSOUsers

`func (o *APITenantPackage) GetMaxSSOUsers() float64`

GetMaxSSOUsers returns the MaxSSOUsers field if non-nil, zero value otherwise.

### GetMaxSSOUsersOk

`func (o *APITenantPackage) GetMaxSSOUsersOk() (*float64, bool)`

GetMaxSSOUsersOk returns a tuple with the MaxSSOUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSSOUsers

`func (o *APITenantPackage) SetMaxSSOUsers(v float64)`

SetMaxSSOUsers sets MaxSSOUsers field to given value.

### HasMaxSSOUsers

`func (o *APITenantPackage) HasMaxSSOUsers() bool`

HasMaxSSOUsers returns a boolean if a field has been set.

### SetMaxSSOUsersNil

`func (o *APITenantPackage) SetMaxSSOUsersNil(b bool)`

 SetMaxSSOUsersNil sets the value for MaxSSOUsers to be an explicit nil

### UnsetMaxSSOUsers
`func (o *APITenantPackage) UnsetMaxSSOUsers()`

UnsetMaxSSOUsers ensures that no value is present for MaxSSOUsers, not even an explicit nil
### GetMaxModerators

`func (o *APITenantPackage) GetMaxModerators() float64`

GetMaxModerators returns the MaxModerators field if non-nil, zero value otherwise.

### GetMaxModeratorsOk

`func (o *APITenantPackage) GetMaxModeratorsOk() (*float64, bool)`

GetMaxModeratorsOk returns a tuple with the MaxModerators field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxModerators

`func (o *APITenantPackage) SetMaxModerators(v float64)`

SetMaxModerators sets MaxModerators field to given value.

### HasMaxModerators

`func (o *APITenantPackage) HasMaxModerators() bool`

HasMaxModerators returns a boolean if a field has been set.

### SetMaxModeratorsNil

`func (o *APITenantPackage) SetMaxModeratorsNil(b bool)`

 SetMaxModeratorsNil sets the value for MaxModerators to be an explicit nil

### UnsetMaxModerators
`func (o *APITenantPackage) UnsetMaxModerators()`

UnsetMaxModerators ensures that no value is present for MaxModerators, not even an explicit nil
### GetMaxDomains

`func (o *APITenantPackage) GetMaxDomains() float64`

GetMaxDomains returns the MaxDomains field if non-nil, zero value otherwise.

### GetMaxDomainsOk

`func (o *APITenantPackage) GetMaxDomainsOk() (*float64, bool)`

GetMaxDomainsOk returns a tuple with the MaxDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxDomains

`func (o *APITenantPackage) SetMaxDomains(v float64)`

SetMaxDomains sets MaxDomains field to given value.

### HasMaxDomains

`func (o *APITenantPackage) HasMaxDomains() bool`

HasMaxDomains returns a boolean if a field has been set.

### SetMaxDomainsNil

`func (o *APITenantPackage) SetMaxDomainsNil(b bool)`

 SetMaxDomainsNil sets the value for MaxDomains to be an explicit nil

### UnsetMaxDomains
`func (o *APITenantPackage) UnsetMaxDomains()`

UnsetMaxDomains ensures that no value is present for MaxDomains, not even an explicit nil
### GetHasDebranding

`func (o *APITenantPackage) GetHasDebranding() bool`

GetHasDebranding returns the HasDebranding field if non-nil, zero value otherwise.

### GetHasDebrandingOk

`func (o *APITenantPackage) GetHasDebrandingOk() (*bool, bool)`

GetHasDebrandingOk returns a tuple with the HasDebranding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasDebranding

`func (o *APITenantPackage) SetHasDebranding(v bool)`

SetHasDebranding sets HasDebranding field to given value.

### HasHasDebranding

`func (o *APITenantPackage) HasHasDebranding() bool`

HasHasDebranding returns a boolean if a field has been set.

### SetHasDebrandingNil

`func (o *APITenantPackage) SetHasDebrandingNil(b bool)`

 SetHasDebrandingNil sets the value for HasDebranding to be an explicit nil

### UnsetHasDebranding
`func (o *APITenantPackage) UnsetHasDebranding()`

UnsetHasDebranding ensures that no value is present for HasDebranding, not even an explicit nil
### GetHasWhiteLabeling

`func (o *APITenantPackage) GetHasWhiteLabeling() bool`

GetHasWhiteLabeling returns the HasWhiteLabeling field if non-nil, zero value otherwise.

### GetHasWhiteLabelingOk

`func (o *APITenantPackage) GetHasWhiteLabelingOk() (*bool, bool)`

GetHasWhiteLabelingOk returns a tuple with the HasWhiteLabeling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasWhiteLabeling

`func (o *APITenantPackage) SetHasWhiteLabeling(v bool)`

SetHasWhiteLabeling sets HasWhiteLabeling field to given value.

### HasHasWhiteLabeling

`func (o *APITenantPackage) HasHasWhiteLabeling() bool`

HasHasWhiteLabeling returns a boolean if a field has been set.

### SetHasWhiteLabelingNil

`func (o *APITenantPackage) SetHasWhiteLabelingNil(b bool)`

 SetHasWhiteLabelingNil sets the value for HasWhiteLabeling to be an explicit nil

### UnsetHasWhiteLabeling
`func (o *APITenantPackage) UnsetHasWhiteLabeling()`

UnsetHasWhiteLabeling ensures that no value is present for HasWhiteLabeling, not even an explicit nil
### GetForWhoText

`func (o *APITenantPackage) GetForWhoText() string`

GetForWhoText returns the ForWhoText field if non-nil, zero value otherwise.

### GetForWhoTextOk

`func (o *APITenantPackage) GetForWhoTextOk() (*string, bool)`

GetForWhoTextOk returns a tuple with the ForWhoText field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForWhoText

`func (o *APITenantPackage) SetForWhoText(v string)`

SetForWhoText sets ForWhoText field to given value.

### HasForWhoText

`func (o *APITenantPackage) HasForWhoText() bool`

HasForWhoText returns a boolean if a field has been set.

### SetForWhoTextNil

`func (o *APITenantPackage) SetForWhoTextNil(b bool)`

 SetForWhoTextNil sets the value for ForWhoText to be an explicit nil

### UnsetForWhoText
`func (o *APITenantPackage) UnsetForWhoText()`

UnsetForWhoText ensures that no value is present for ForWhoText, not even an explicit nil
### GetFeatureTaglines

`func (o *APITenantPackage) GetFeatureTaglines() []string`

GetFeatureTaglines returns the FeatureTaglines field if non-nil, zero value otherwise.

### GetFeatureTaglinesOk

`func (o *APITenantPackage) GetFeatureTaglinesOk() (*[]string, bool)`

GetFeatureTaglinesOk returns a tuple with the FeatureTaglines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatureTaglines

`func (o *APITenantPackage) SetFeatureTaglines(v []string)`

SetFeatureTaglines sets FeatureTaglines field to given value.

### HasFeatureTaglines

`func (o *APITenantPackage) HasFeatureTaglines() bool`

HasFeatureTaglines returns a boolean if a field has been set.

### SetFeatureTaglinesNil

`func (o *APITenantPackage) SetFeatureTaglinesNil(b bool)`

 SetFeatureTaglinesNil sets the value for FeatureTaglines to be an explicit nil

### UnsetFeatureTaglines
`func (o *APITenantPackage) UnsetFeatureTaglines()`

UnsetFeatureTaglines ensures that no value is present for FeatureTaglines, not even an explicit nil
### GetHasFlexPricing

`func (o *APITenantPackage) GetHasFlexPricing() bool`

GetHasFlexPricing returns the HasFlexPricing field if non-nil, zero value otherwise.

### GetHasFlexPricingOk

`func (o *APITenantPackage) GetHasFlexPricingOk() (*bool, bool)`

GetHasFlexPricingOk returns a tuple with the HasFlexPricing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasFlexPricing

`func (o *APITenantPackage) SetHasFlexPricing(v bool)`

SetHasFlexPricing sets HasFlexPricing field to given value.

### HasHasFlexPricing

`func (o *APITenantPackage) HasHasFlexPricing() bool`

HasHasFlexPricing returns a boolean if a field has been set.

### SetHasFlexPricingNil

`func (o *APITenantPackage) SetHasFlexPricingNil(b bool)`

 SetHasFlexPricingNil sets the value for HasFlexPricing to be an explicit nil

### UnsetHasFlexPricing
`func (o *APITenantPackage) UnsetHasFlexPricing()`

UnsetHasFlexPricing ensures that no value is present for HasFlexPricing, not even an explicit nil
### GetFlexPageLoadCostCents

`func (o *APITenantPackage) GetFlexPageLoadCostCents() float64`

GetFlexPageLoadCostCents returns the FlexPageLoadCostCents field if non-nil, zero value otherwise.

### GetFlexPageLoadCostCentsOk

`func (o *APITenantPackage) GetFlexPageLoadCostCentsOk() (*float64, bool)`

GetFlexPageLoadCostCentsOk returns a tuple with the FlexPageLoadCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexPageLoadCostCents

`func (o *APITenantPackage) SetFlexPageLoadCostCents(v float64)`

SetFlexPageLoadCostCents sets FlexPageLoadCostCents field to given value.

### HasFlexPageLoadCostCents

`func (o *APITenantPackage) HasFlexPageLoadCostCents() bool`

HasFlexPageLoadCostCents returns a boolean if a field has been set.

### SetFlexPageLoadCostCentsNil

`func (o *APITenantPackage) SetFlexPageLoadCostCentsNil(b bool)`

 SetFlexPageLoadCostCentsNil sets the value for FlexPageLoadCostCents to be an explicit nil

### UnsetFlexPageLoadCostCents
`func (o *APITenantPackage) UnsetFlexPageLoadCostCents()`

UnsetFlexPageLoadCostCents ensures that no value is present for FlexPageLoadCostCents, not even an explicit nil
### GetFlexPageLoadUnit

`func (o *APITenantPackage) GetFlexPageLoadUnit() float64`

GetFlexPageLoadUnit returns the FlexPageLoadUnit field if non-nil, zero value otherwise.

### GetFlexPageLoadUnitOk

`func (o *APITenantPackage) GetFlexPageLoadUnitOk() (*float64, bool)`

GetFlexPageLoadUnitOk returns a tuple with the FlexPageLoadUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexPageLoadUnit

`func (o *APITenantPackage) SetFlexPageLoadUnit(v float64)`

SetFlexPageLoadUnit sets FlexPageLoadUnit field to given value.

### HasFlexPageLoadUnit

`func (o *APITenantPackage) HasFlexPageLoadUnit() bool`

HasFlexPageLoadUnit returns a boolean if a field has been set.

### SetFlexPageLoadUnitNil

`func (o *APITenantPackage) SetFlexPageLoadUnitNil(b bool)`

 SetFlexPageLoadUnitNil sets the value for FlexPageLoadUnit to be an explicit nil

### UnsetFlexPageLoadUnit
`func (o *APITenantPackage) UnsetFlexPageLoadUnit()`

UnsetFlexPageLoadUnit ensures that no value is present for FlexPageLoadUnit, not even an explicit nil
### GetFlexCommentCostCents

`func (o *APITenantPackage) GetFlexCommentCostCents() float64`

GetFlexCommentCostCents returns the FlexCommentCostCents field if non-nil, zero value otherwise.

### GetFlexCommentCostCentsOk

`func (o *APITenantPackage) GetFlexCommentCostCentsOk() (*float64, bool)`

GetFlexCommentCostCentsOk returns a tuple with the FlexCommentCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexCommentCostCents

`func (o *APITenantPackage) SetFlexCommentCostCents(v float64)`

SetFlexCommentCostCents sets FlexCommentCostCents field to given value.

### HasFlexCommentCostCents

`func (o *APITenantPackage) HasFlexCommentCostCents() bool`

HasFlexCommentCostCents returns a boolean if a field has been set.

### SetFlexCommentCostCentsNil

`func (o *APITenantPackage) SetFlexCommentCostCentsNil(b bool)`

 SetFlexCommentCostCentsNil sets the value for FlexCommentCostCents to be an explicit nil

### UnsetFlexCommentCostCents
`func (o *APITenantPackage) UnsetFlexCommentCostCents()`

UnsetFlexCommentCostCents ensures that no value is present for FlexCommentCostCents, not even an explicit nil
### GetFlexCommentUnit

`func (o *APITenantPackage) GetFlexCommentUnit() float64`

GetFlexCommentUnit returns the FlexCommentUnit field if non-nil, zero value otherwise.

### GetFlexCommentUnitOk

`func (o *APITenantPackage) GetFlexCommentUnitOk() (*float64, bool)`

GetFlexCommentUnitOk returns a tuple with the FlexCommentUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexCommentUnit

`func (o *APITenantPackage) SetFlexCommentUnit(v float64)`

SetFlexCommentUnit sets FlexCommentUnit field to given value.

### HasFlexCommentUnit

`func (o *APITenantPackage) HasFlexCommentUnit() bool`

HasFlexCommentUnit returns a boolean if a field has been set.

### SetFlexCommentUnitNil

`func (o *APITenantPackage) SetFlexCommentUnitNil(b bool)`

 SetFlexCommentUnitNil sets the value for FlexCommentUnit to be an explicit nil

### UnsetFlexCommentUnit
`func (o *APITenantPackage) UnsetFlexCommentUnit()`

UnsetFlexCommentUnit ensures that no value is present for FlexCommentUnit, not even an explicit nil
### GetFlexSSOUserCostCents

`func (o *APITenantPackage) GetFlexSSOUserCostCents() float64`

GetFlexSSOUserCostCents returns the FlexSSOUserCostCents field if non-nil, zero value otherwise.

### GetFlexSSOUserCostCentsOk

`func (o *APITenantPackage) GetFlexSSOUserCostCentsOk() (*float64, bool)`

GetFlexSSOUserCostCentsOk returns a tuple with the FlexSSOUserCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexSSOUserCostCents

`func (o *APITenantPackage) SetFlexSSOUserCostCents(v float64)`

SetFlexSSOUserCostCents sets FlexSSOUserCostCents field to given value.

### HasFlexSSOUserCostCents

`func (o *APITenantPackage) HasFlexSSOUserCostCents() bool`

HasFlexSSOUserCostCents returns a boolean if a field has been set.

### SetFlexSSOUserCostCentsNil

`func (o *APITenantPackage) SetFlexSSOUserCostCentsNil(b bool)`

 SetFlexSSOUserCostCentsNil sets the value for FlexSSOUserCostCents to be an explicit nil

### UnsetFlexSSOUserCostCents
`func (o *APITenantPackage) UnsetFlexSSOUserCostCents()`

UnsetFlexSSOUserCostCents ensures that no value is present for FlexSSOUserCostCents, not even an explicit nil
### GetFlexSSOUserUnit

`func (o *APITenantPackage) GetFlexSSOUserUnit() float64`

GetFlexSSOUserUnit returns the FlexSSOUserUnit field if non-nil, zero value otherwise.

### GetFlexSSOUserUnitOk

`func (o *APITenantPackage) GetFlexSSOUserUnitOk() (*float64, bool)`

GetFlexSSOUserUnitOk returns a tuple with the FlexSSOUserUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexSSOUserUnit

`func (o *APITenantPackage) SetFlexSSOUserUnit(v float64)`

SetFlexSSOUserUnit sets FlexSSOUserUnit field to given value.

### HasFlexSSOUserUnit

`func (o *APITenantPackage) HasFlexSSOUserUnit() bool`

HasFlexSSOUserUnit returns a boolean if a field has been set.

### SetFlexSSOUserUnitNil

`func (o *APITenantPackage) SetFlexSSOUserUnitNil(b bool)`

 SetFlexSSOUserUnitNil sets the value for FlexSSOUserUnit to be an explicit nil

### UnsetFlexSSOUserUnit
`func (o *APITenantPackage) UnsetFlexSSOUserUnit()`

UnsetFlexSSOUserUnit ensures that no value is present for FlexSSOUserUnit, not even an explicit nil
### GetFlexAPICreditCostCents

`func (o *APITenantPackage) GetFlexAPICreditCostCents() float64`

GetFlexAPICreditCostCents returns the FlexAPICreditCostCents field if non-nil, zero value otherwise.

### GetFlexAPICreditCostCentsOk

`func (o *APITenantPackage) GetFlexAPICreditCostCentsOk() (*float64, bool)`

GetFlexAPICreditCostCentsOk returns a tuple with the FlexAPICreditCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexAPICreditCostCents

`func (o *APITenantPackage) SetFlexAPICreditCostCents(v float64)`

SetFlexAPICreditCostCents sets FlexAPICreditCostCents field to given value.

### HasFlexAPICreditCostCents

`func (o *APITenantPackage) HasFlexAPICreditCostCents() bool`

HasFlexAPICreditCostCents returns a boolean if a field has been set.

### SetFlexAPICreditCostCentsNil

`func (o *APITenantPackage) SetFlexAPICreditCostCentsNil(b bool)`

 SetFlexAPICreditCostCentsNil sets the value for FlexAPICreditCostCents to be an explicit nil

### UnsetFlexAPICreditCostCents
`func (o *APITenantPackage) UnsetFlexAPICreditCostCents()`

UnsetFlexAPICreditCostCents ensures that no value is present for FlexAPICreditCostCents, not even an explicit nil
### GetFlexAPICreditUnit

`func (o *APITenantPackage) GetFlexAPICreditUnit() float64`

GetFlexAPICreditUnit returns the FlexAPICreditUnit field if non-nil, zero value otherwise.

### GetFlexAPICreditUnitOk

`func (o *APITenantPackage) GetFlexAPICreditUnitOk() (*float64, bool)`

GetFlexAPICreditUnitOk returns a tuple with the FlexAPICreditUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexAPICreditUnit

`func (o *APITenantPackage) SetFlexAPICreditUnit(v float64)`

SetFlexAPICreditUnit sets FlexAPICreditUnit field to given value.

### HasFlexAPICreditUnit

`func (o *APITenantPackage) HasFlexAPICreditUnit() bool`

HasFlexAPICreditUnit returns a boolean if a field has been set.

### SetFlexAPICreditUnitNil

`func (o *APITenantPackage) SetFlexAPICreditUnitNil(b bool)`

 SetFlexAPICreditUnitNil sets the value for FlexAPICreditUnit to be an explicit nil

### UnsetFlexAPICreditUnit
`func (o *APITenantPackage) UnsetFlexAPICreditUnit()`

UnsetFlexAPICreditUnit ensures that no value is present for FlexAPICreditUnit, not even an explicit nil
### GetFlexModeratorCostCents

`func (o *APITenantPackage) GetFlexModeratorCostCents() float64`

GetFlexModeratorCostCents returns the FlexModeratorCostCents field if non-nil, zero value otherwise.

### GetFlexModeratorCostCentsOk

`func (o *APITenantPackage) GetFlexModeratorCostCentsOk() (*float64, bool)`

GetFlexModeratorCostCentsOk returns a tuple with the FlexModeratorCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexModeratorCostCents

`func (o *APITenantPackage) SetFlexModeratorCostCents(v float64)`

SetFlexModeratorCostCents sets FlexModeratorCostCents field to given value.

### HasFlexModeratorCostCents

`func (o *APITenantPackage) HasFlexModeratorCostCents() bool`

HasFlexModeratorCostCents returns a boolean if a field has been set.

### SetFlexModeratorCostCentsNil

`func (o *APITenantPackage) SetFlexModeratorCostCentsNil(b bool)`

 SetFlexModeratorCostCentsNil sets the value for FlexModeratorCostCents to be an explicit nil

### UnsetFlexModeratorCostCents
`func (o *APITenantPackage) UnsetFlexModeratorCostCents()`

UnsetFlexModeratorCostCents ensures that no value is present for FlexModeratorCostCents, not even an explicit nil
### GetFlexModeratorUnit

`func (o *APITenantPackage) GetFlexModeratorUnit() float64`

GetFlexModeratorUnit returns the FlexModeratorUnit field if non-nil, zero value otherwise.

### GetFlexModeratorUnitOk

`func (o *APITenantPackage) GetFlexModeratorUnitOk() (*float64, bool)`

GetFlexModeratorUnitOk returns a tuple with the FlexModeratorUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexModeratorUnit

`func (o *APITenantPackage) SetFlexModeratorUnit(v float64)`

SetFlexModeratorUnit sets FlexModeratorUnit field to given value.

### HasFlexModeratorUnit

`func (o *APITenantPackage) HasFlexModeratorUnit() bool`

HasFlexModeratorUnit returns a boolean if a field has been set.

### SetFlexModeratorUnitNil

`func (o *APITenantPackage) SetFlexModeratorUnitNil(b bool)`

 SetFlexModeratorUnitNil sets the value for FlexModeratorUnit to be an explicit nil

### UnsetFlexModeratorUnit
`func (o *APITenantPackage) UnsetFlexModeratorUnit()`

UnsetFlexModeratorUnit ensures that no value is present for FlexModeratorUnit, not even an explicit nil
### GetFlexAdminCostCents

`func (o *APITenantPackage) GetFlexAdminCostCents() float64`

GetFlexAdminCostCents returns the FlexAdminCostCents field if non-nil, zero value otherwise.

### GetFlexAdminCostCentsOk

`func (o *APITenantPackage) GetFlexAdminCostCentsOk() (*float64, bool)`

GetFlexAdminCostCentsOk returns a tuple with the FlexAdminCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexAdminCostCents

`func (o *APITenantPackage) SetFlexAdminCostCents(v float64)`

SetFlexAdminCostCents sets FlexAdminCostCents field to given value.

### HasFlexAdminCostCents

`func (o *APITenantPackage) HasFlexAdminCostCents() bool`

HasFlexAdminCostCents returns a boolean if a field has been set.

### SetFlexAdminCostCentsNil

`func (o *APITenantPackage) SetFlexAdminCostCentsNil(b bool)`

 SetFlexAdminCostCentsNil sets the value for FlexAdminCostCents to be an explicit nil

### UnsetFlexAdminCostCents
`func (o *APITenantPackage) UnsetFlexAdminCostCents()`

UnsetFlexAdminCostCents ensures that no value is present for FlexAdminCostCents, not even an explicit nil
### GetFlexAdminUnit

`func (o *APITenantPackage) GetFlexAdminUnit() float64`

GetFlexAdminUnit returns the FlexAdminUnit field if non-nil, zero value otherwise.

### GetFlexAdminUnitOk

`func (o *APITenantPackage) GetFlexAdminUnitOk() (*float64, bool)`

GetFlexAdminUnitOk returns a tuple with the FlexAdminUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexAdminUnit

`func (o *APITenantPackage) SetFlexAdminUnit(v float64)`

SetFlexAdminUnit sets FlexAdminUnit field to given value.

### HasFlexAdminUnit

`func (o *APITenantPackage) HasFlexAdminUnit() bool`

HasFlexAdminUnit returns a boolean if a field has been set.

### SetFlexAdminUnitNil

`func (o *APITenantPackage) SetFlexAdminUnitNil(b bool)`

 SetFlexAdminUnitNil sets the value for FlexAdminUnit to be an explicit nil

### UnsetFlexAdminUnit
`func (o *APITenantPackage) UnsetFlexAdminUnit()`

UnsetFlexAdminUnit ensures that no value is present for FlexAdminUnit, not even an explicit nil
### GetFlexDomainCostCents

`func (o *APITenantPackage) GetFlexDomainCostCents() float64`

GetFlexDomainCostCents returns the FlexDomainCostCents field if non-nil, zero value otherwise.

### GetFlexDomainCostCentsOk

`func (o *APITenantPackage) GetFlexDomainCostCentsOk() (*float64, bool)`

GetFlexDomainCostCentsOk returns a tuple with the FlexDomainCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexDomainCostCents

`func (o *APITenantPackage) SetFlexDomainCostCents(v float64)`

SetFlexDomainCostCents sets FlexDomainCostCents field to given value.

### HasFlexDomainCostCents

`func (o *APITenantPackage) HasFlexDomainCostCents() bool`

HasFlexDomainCostCents returns a boolean if a field has been set.

### SetFlexDomainCostCentsNil

`func (o *APITenantPackage) SetFlexDomainCostCentsNil(b bool)`

 SetFlexDomainCostCentsNil sets the value for FlexDomainCostCents to be an explicit nil

### UnsetFlexDomainCostCents
`func (o *APITenantPackage) UnsetFlexDomainCostCents()`

UnsetFlexDomainCostCents ensures that no value is present for FlexDomainCostCents, not even an explicit nil
### GetFlexDomainUnit

`func (o *APITenantPackage) GetFlexDomainUnit() float64`

GetFlexDomainUnit returns the FlexDomainUnit field if non-nil, zero value otherwise.

### GetFlexDomainUnitOk

`func (o *APITenantPackage) GetFlexDomainUnitOk() (*float64, bool)`

GetFlexDomainUnitOk returns a tuple with the FlexDomainUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexDomainUnit

`func (o *APITenantPackage) SetFlexDomainUnit(v float64)`

SetFlexDomainUnit sets FlexDomainUnit field to given value.

### HasFlexDomainUnit

`func (o *APITenantPackage) HasFlexDomainUnit() bool`

HasFlexDomainUnit returns a boolean if a field has been set.

### SetFlexDomainUnitNil

`func (o *APITenantPackage) SetFlexDomainUnitNil(b bool)`

 SetFlexDomainUnitNil sets the value for FlexDomainUnit to be an explicit nil

### UnsetFlexDomainUnit
`func (o *APITenantPackage) UnsetFlexDomainUnit()`

UnsetFlexDomainUnit ensures that no value is present for FlexDomainUnit, not even an explicit nil
### GetFlexMinimumCostCents

`func (o *APITenantPackage) GetFlexMinimumCostCents() float64`

GetFlexMinimumCostCents returns the FlexMinimumCostCents field if non-nil, zero value otherwise.

### GetFlexMinimumCostCentsOk

`func (o *APITenantPackage) GetFlexMinimumCostCentsOk() (*float64, bool)`

GetFlexMinimumCostCentsOk returns a tuple with the FlexMinimumCostCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlexMinimumCostCents

`func (o *APITenantPackage) SetFlexMinimumCostCents(v float64)`

SetFlexMinimumCostCents sets FlexMinimumCostCents field to given value.

### HasFlexMinimumCostCents

`func (o *APITenantPackage) HasFlexMinimumCostCents() bool`

HasFlexMinimumCostCents returns a boolean if a field has been set.

### SetFlexMinimumCostCentsNil

`func (o *APITenantPackage) SetFlexMinimumCostCentsNil(b bool)`

 SetFlexMinimumCostCentsNil sets the value for FlexMinimumCostCents to be an explicit nil

### UnsetFlexMinimumCostCents
`func (o *APITenantPackage) UnsetFlexMinimumCostCents()`

UnsetFlexMinimumCostCents ensures that no value is present for FlexMinimumCostCents, not even an explicit nil
### GetCreatedAt

`func (o *APITenantPackage) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *APITenantPackage) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *APITenantPackage) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *APITenantPackage) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *APITenantPackage) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *APITenantPackage) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


