// OPERATORS IN GO

Operators are symbols used to perform operations on values and variables. 
Go supports operators for mathematical calculations, comparisons, logical operations and bit manipulation.

The values on which an operator acts are called operands.
The operations supported by an operator depend on the data types of its operands.

// Types of Operators in Go

Go operators can be classified into six common categories based on their functionality.

1. Arithmetic Operators

Arithmetic operators perform mathematical calculations on numeric values. 
The + operator also supports string concatenation.

package main

import "fmt"

func main() {
    a, b := 10, 3

    fmt.Println("Addition:", a+b)
    fmt.Println("Subtraction:", a-b)
    fmt.Println("Multiplication:", a*b)
    fmt.Println("Division:", a/b)
    fmt.Println("Remainder:", a%b)
}

2. Relational Operators

Relational operators compare two operands and return either true or false.

3. Logical Operators

Logical operators work with Boolean operands and are commonly used to combine or negate conditions.

Logical AND (&&): Returns true when both operands are true.
Logical OR (||): Returns true when at least one operand is true.
Logical NOT (!): Reverses the Boolean value of an operand.

Note: Go does not treat non-zero values as true or zero as false. 
The && and || operators use short-circuit evaluation, evaluating the second operand only when necessary.

4. Bitwise Operators

Bitwise operators perform operations on the individual bits of integer values.

Bitwise AND (&): Sets a bit to 1 when both corresponding bits are 1.
Bitwise OR (|): Sets a bit to 1 when at least one corresponding bit is 1.
Bitwise XOR (^): Sets a bit to 1 when the corresponding bits are different.
Left Shift (<<): Shifts bits to the left by a specified number of positions.
Right Shift (>>): Shifts bits to the right by a specified number of positions.
Bit Clear (&^): Clears bits in the first operand wherever the corresponding bits in the second operand are 1.
Bitwise Complement (unary ^): Inverts the bits of an integer.

package main

import "fmt"

func main() {
    a, b := 5, 3

    fmt.Println("Bitwise AND:", a & b)
    fmt.Println("Bitwise OR:", a | b)
    fmt.Println("Bitwise XOR:", a ^ b)
    fmt.Println("Left Shift:", a << 1)
    fmt.Println("Right Shift:", a >> 1)
    fmt.Println("Bit Clear:", a &^ b)
    fmt.Println("Bitwise Complement:", ^a)
}


Output
Bitwise AND: 1
Bitwise OR: 7
Bitwise XOR: 6
Left Shift: 10
Right Shift: 2
Bit Clear: 4
Bitwise Complement: -6

5. Assignment Operators

Assignment operators assign or update the value of a variable. 
The assigned value must be compatible with the variables type.

6. Miscellaneous Operators

Go provides additional operators for working with memory addresses, pointers and channels.

Address-of (&): Returns the memory address of an addressable operand.
Dereference (*): Accesses the value pointed to by a pointer.
Receive (<-): Receives a value from a channel.

package main

import "fmt"

func main() {
    a := 10

    // Store the address of a
    p := &a

    // Access the value through the pointer
    fmt.Println("Original Value:", *p)

    // Modify the original variable
    *p = 20
    fmt.Println("Updated Value:", a)

    // Create a buffered channel
    ch := make(chan int, 1)

    // Send and receive a value
    ch <- 30
    fmt.Println("Received Value:", <-ch)
}

Output

Original Value: 10
Updated Value: 20
Received Value: 30

// Unary and Binary Operators

Operators are classified into two types based on the number of operands they require.

Unary Operators: Work on a single operand, such as -a, !flag, &a and ^a.
Binary Operators: Work on two operands, such as a + b, a > b and a & b.


// Increment and Decrement Statements

Go supports increment and decrement statements to increase or decrease a numeric value by one.

Increment (++): a++ increases the value by one, equivalent to a += 1.
Decrement (--): a-- decreases the value by one, equivalent to a -= 1.

// Operator Precedence

Operator precedence determines how operators are grouped when an expression contains multiple operations.

Unary Operators (highest): +, -, !, ^, *, &, <-
Precedence 5: *, /, %, <<, >>, &, &^
Precedence 4: +, -, |, ^
Precedence 3: ==, !=, <, <=, >, >=
Precedence 2: &&
Precedence 1 (lowest): ||

package main

import "fmt"

func main() {
    fmt.Println(10 + 5 * 2)
    fmt.Println((10 + 5) * 2)
    fmt.Println(20 / 2 * 3)
    fmt.Println(true || false && false)
}

Output
20
30
30
true

Explanation: Multiplication has higher precedence than addition, while parentheses override the default grouping.
Binary operators with equal precedence associate from left to right, and logical AND has higher precedence than logical OR.



