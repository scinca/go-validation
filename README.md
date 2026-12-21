# go-validation
A FluentValidation inspired library for Go


## Central Components

### 1. Validator[T]
The validator is the central component of the validation pipeline.

## 2. RuleBuilder[T, P]
The rulebuilder represents a property rule, where T is the type of object and P is the type of the property.

## 3. Rule[P]
A rule is an individual validation operation such as `NotEmpty`. (Note that some Rules may internally use other rules).


ValidationResult
ValidationContext[T]
