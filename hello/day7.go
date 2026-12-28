// CONTROL STATEMENTS

// Go Decision Making (if, if-else, Nested-if, if-else-if)

Decision-making statements in Go control the flow of program execution based on specified conditions. 
They allow different blocks of code to execute depending on whether a condition is true or false.

Conditions in Go must evaluate to a boolean value (true or false).
Go supports if, if-else, nested if, if-else-if and switch statements for decision-making.

// Types of Decision-Making Statements in Go

1. if Statement

The if statement executes a block of code only when the specified condition is true.
If the condition is false, the block is skipped.

Syntax:

if condition {
    // Executes when the condition is true
}

2. if-else Statement

The if-else statement executes one block when the condition is true and another block when the condition is false.

Syntax:

if condition {
    // Executes when the condition is true
} else {
    // Executes when the condition is false
}

3. Nested if Statement

A nested if statement is an if statement placed inside another if or else block. 
When placed inside an if block, the inner condition is evaluated only if the outer condition is true.

Syntax:

if condition1 {
    if condition2 {
        // Executes when both conditions are true
    }
}

4. if-else-if Ladder

The if-else-if ladder checks multiple conditions sequentially. 
The block associated with the first true condition is executed, and the remaining conditions are skipped.
If no condition is true, the final else block executes, if present.

Syntax:

if condition1 {
    // Executes when condition1 is true
} else if condition2 {
    // Executes when condition2 is true
} else {
    // Executes when all conditions are false
}

// Important Points

- Parentheses around conditions are optional.
- Curly braces are mandatory for conditional blocks.
- The else and else if must appear on the same line as the preceding closing brace.
- An if-else-if ladder can have multiple else-if blocks and at most one final else block.
- Go does not support the ternary operator (?:). An if-else statement can be used instead.






