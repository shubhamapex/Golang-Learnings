
// Constants in Go

Constants are named values that cannot be modified after declaration. 
In Go, constants are declared using the const keyword, and their values must be known at compile time.

- Constants can be declared at the package or function level.
- Constant expressions can contain literals, other constants and permitted compile-time operations.

package main

import "fmt"

const Pi = 3.14

func main() {
    const name = "Shubham kumar"
    const isActive = true

    fmt.Println(name)
    fmt.Println(Pi)
    fmt.Println(isActive)
}

The constant Pi is declared at the package level, while name and isActive are declared inside the main() function. 
Their values cannot be reassigned.

Syntax
const constantName dataType = value

Specifying the data type is optional. Unlike variables, constants cannot be declared using the short declaration operator (:=).

Typed and Untyped Constants

Go supports two forms of constant declarations based on whether a data type is explicitly associated with the constant.

    Typed Constants                                                     Untyped Constants

Have a specific data type.                                  Do not have a specific data type.

Follow the compatibility rules of their type.           Can be used with compatible types if the value is representable.

May require explicit type conversion.                   Acquire a type based on the context in which they are used.

const a int = 10                                                const a = 10

Example: Using typed and untyped constants.

package main

import "fmt"

func main() {
    const a int = 100
    const b = 200

    // Using a typed constant
    var x int = a

    // Using an untyped constant with different types
    var y int = b
    var z float64 = b

    fmt.Printf("%d, %T\n", x, x)
    fmt.Printf("%d, %T\n", y, y)
    fmt.Printf("%.2f, %T\n", z, z)
}

Output
100, int
200, int
200.00, float64

Explanation: The typed constant a has the type int. 
The untyped constant b can be assigned to both int and float64 variables because its value is representable in both types.

// Types of Constants

Constants in Go are classified according to the kind of value they represent.

1. Numeric Constants

Numeric constants represent integer, floating-point and complex values.
They support high-precision arithmetic and are subject to representability rules when converted to specific data types.

-> Integer Constants
Integer constants represent whole numbers. They can be expressed using different number systems.

-> Floating-Point Constants
Floating-point constants represent numeric values in floating-point form. 
Decimal floating-point literals use a decimal point, an exponent or both.

-> Complex Constants
Complex constants represent numbers with real and imaginary components. The imaginary component is represented using the suffix i.

const number = 3 + 4i

Here, 3 is the real component and 4 is the imaginary component.

Example: Declaring different numeric constants.

package main

import "fmt"

func main() {
    const integer = 100
    const floating = 3.14
    const complexNum = 3 + 4i

    fmt.Println("Integer:", integer)
    fmt.Println("Floating-point:", floating)
    fmt.Println("Complex:", complexNum)
}

2. String Constants

String constants represent fixed sequences of bytes. Go supports two forms of string literals:

Interpreted string literals are enclosed in double quotes and support escape sequences.
Raw string literals are enclosed in backticks and treat backslashes as ordinary characters.

Example: Using interpreted and raw string literals.

package main

import "fmt"

func main() {
    const str1 = "Hello\nGo"
    const str2 = `Hello\nGo`

    fmt.Println(str1)
    fmt.Println(str2)
}

Output
Hello
Go
Hello\nGo

Explanation: The interpreted string processes \n as a newline character, 
while the raw string preserves it as literal text.

3. Boolean Constants

Boolean constants represent logical values using the predefined constants true and false. 
They are commonly used in conditional expressions and logical operations.

Example: Using Boolean constants in a conditional statement.

package main

import "fmt"

func main() {
    const isActive = true

    if isActive {
        fmt.Println("Account is active")
    }
}

Output
Account is active

Explanation: The condition evaluates to true, so the statement inside the if block is executed.

4. Rune Constants

Rune constants represent integer values commonly used to represent Unicode code points. Rune literals are enclosed in single quotes. 
An untyped rune constant has rune (int32) as its default type.

Example: Accessing the character and Unicode value of a rune constant.

package main

import "fmt"

func main() {
    const letter = 'A'

    fmt.Printf("Character: %c\n", letter)
    fmt.Printf("Unicode value: %d\n", letter)
}

Output
Character: A
Unicode value: 65

Explanation: The %c format specifier displays the character, while %d displays its numeric Unicode code point.

// Declaring Multiple Constants

Multiple constants can be grouped within a single const declaration using parentheses.
This helps organize related constant values.

Syntax:

const (
    constant1 = value1
    constant2 = value2
)

Example: Declaring multiple constants in a block.

package main

import "fmt"

const (
    AppName = "Shubham"
    Version = 1.5
    IsActive = true
)

func main() {
    fmt.Println(AppName)
    fmt.Println(Version)
    fmt.Println(IsActive)
}

Output
Shubham
1.5
true

// iota

The iota is a predefined identifier that generates successive integer values within a constant declaration.

Its value starts at 0 for each const declaration.
It increases by one for each subsequent constant specification.

Example: Generating sequential constants using iota.

package main

import "fmt"

const (
    Pending = iota
    Processing
    Completed
)

func main() {
    fmt.Println("Pending:", Pending)
    fmt.Println("Processing:", Processing)
    fmt.Println("Completed:", Completed)
}

Output
Pending: 0
Processing: 1
Completed: 2

The omitted expressions implicitly repeat the preceding constant expression, iota.
Each constant specification receives the next successive integer value.






