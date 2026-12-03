# SubQuestionCondition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Operator** | [**QuestionConditionOperator**](QuestionConditionOperator.md) |  | 
**Value** | **float64** |  | 
**SubQuestionId** | **string** |  | 

## Methods

### NewSubQuestionCondition

`func NewSubQuestionCondition(operator QuestionConditionOperator, value float64, subQuestionId string, ) *SubQuestionCondition`

NewSubQuestionCondition instantiates a new SubQuestionCondition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubQuestionConditionWithDefaults

`func NewSubQuestionConditionWithDefaults() *SubQuestionCondition`

NewSubQuestionConditionWithDefaults instantiates a new SubQuestionCondition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOperator

`func (o *SubQuestionCondition) GetOperator() QuestionConditionOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *SubQuestionCondition) GetOperatorOk() (*QuestionConditionOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *SubQuestionCondition) SetOperator(v QuestionConditionOperator)`

SetOperator sets Operator field to given value.


### GetValue

`func (o *SubQuestionCondition) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *SubQuestionCondition) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *SubQuestionCondition) SetValue(v float64)`

SetValue sets Value field to given value.


### GetSubQuestionId

`func (o *SubQuestionCondition) GetSubQuestionId() string`

GetSubQuestionId returns the SubQuestionId field if non-nil, zero value otherwise.

### GetSubQuestionIdOk

`func (o *SubQuestionCondition) GetSubQuestionIdOk() (*string, bool)`

GetSubQuestionIdOk returns a tuple with the SubQuestionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubQuestionId

`func (o *SubQuestionCondition) SetSubQuestionId(v string)`

SetSubQuestionId sets SubQuestionId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


