# QuestionCondition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Operator** | [**QuestionConditionOperator**](QuestionConditionOperator.md) |  | 
**Value** | **float64** |  | 

## Methods

### NewQuestionCondition

`func NewQuestionCondition(operator QuestionConditionOperator, value float64, ) *QuestionCondition`

NewQuestionCondition instantiates a new QuestionCondition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuestionConditionWithDefaults

`func NewQuestionConditionWithDefaults() *QuestionCondition`

NewQuestionConditionWithDefaults instantiates a new QuestionCondition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOperator

`func (o *QuestionCondition) GetOperator() QuestionConditionOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *QuestionCondition) GetOperatorOk() (*QuestionConditionOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *QuestionCondition) SetOperator(v QuestionConditionOperator)`

SetOperator sets Operator field to given value.


### GetValue

`func (o *QuestionCondition) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *QuestionCondition) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *QuestionCondition) SetValue(v float64)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


