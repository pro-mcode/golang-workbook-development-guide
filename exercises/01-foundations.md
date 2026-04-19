# Exercise Set 1: Foundations

## Exercise 1: Hello variations

Write a program that prints:

- your name
- the current study day number
- a short reason you want to learn Go

Success criteria:

- uses `fmt.Printf`
- uses at least one variable and one constant

## Exercise 2: Zero values

Declare variables of type:

- `int`
- `bool`
- `string`
- `[]int`
- `map[string]int`

Print each zero value and explain why it matters.

## Exercise 3: Quotient and remainder

Write a function that takes two integers and returns:

- quotient
- remainder
- an error when the divisor is zero

## Exercise 4: Score classifier

Write a function that converts a numeric score into:

- `A`
- `B`
- `C`
- `D`
- `F`

Use `switch`.

## Exercise 5: Variadic sum

Write `sum(nums ...int) int` and test it with:

- no values
- one value
- many values

## Exercise 6: Shadowing bug

Create a small program with an accidental `err :=` shadowing bug. Then fix it by reusing the correct variable.

## Exercise 7: Pointer reasoning

Write two functions:

- one that receives an `int` by value
- one that receives `*int` and mutates it

Explain the difference in behavior.

## Exercise 8: Reflection prompt

Write a short note answering:

- Why does Go force you to use declared variables?
- Why are explicit conversions helpful?
- What does Go gain by having only one looping keyword?
