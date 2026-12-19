// GO Keywords

Keywords are reserved words that have predefined meanings in Go. 
They are used to declare program elements and control program execution.

- Go has 25 reserved keywords that cannot be used as identifiers.
- Keywords are case-sensitive and written in lowercase.

List of Go Keywords

The following are all 25 reserved keywords in Go:

break
case
chan
const
continue
default
defer
else
fallthrough
for
func
go
goto
if
import
interface
map
package
range
return
select
struct
switch
type
var

// Keywords Vs Identifiers

Keywords                                                Identifiers

Reserved words with predefined meanings.        Names used to identify program elements.

Defined by the language specification.          User-defined or predeclared by Go.

Cannot be used as identifiers.                  Must follow identifier naming rules.

Examples: if, for, func.                        Examples: name, age, int, len.


// Data Types in Go

Data types define the kind of values a variable can store and the operations that can be performed on those values. 
Go is a statically typed language, meaning variable types are determined at compile time.

Variable types can be declared explicitly or inferred from their initial values.
Go supports built-in data types and allows programmers to define their own named types.

Syntax

var variableName dataType = value

Example:

var age int = 25
var name string = "Geeks"

Here, age is declared as an integer, while name is declared as a string. 
Go also supports type inference using := inside functions.


// Classification of Data Types

Go data types can be conceptually grouped into four categories based on the values they represent.

Category                        Data Types                          Description

Basic types                 Integer, floating-point, 
                            complex, boolean and string        Represent individual values.

Aggregate types             Array and struct                Group multiple values into a single value.

Reference types            Pointer, slice, map, 
                           function and channel             Refer to data, callable code
                                                             or communication channels.

Interface types                 Interface                  Define sets of types, commonly 
                                                            through method requirements.

# 1. Basic Data Type 

Integer Types

Integer types represent whole numbers without fractional parts. 
Signed integers store negative, zero and positive values, while unsigned integers store only non-negative values
Go uses int as the default type when inferring a variable's type from an integer constant.

Floating-Point Types

Floating-point types represent real numbers with finite precision, including values with fractional parts. 
Go provides two floating-point types based on the IEEE 754 standard.
Go uses float64 as the default type when inferring a variable's type from a floating-point constant.

Complex Types

Complex types represent numbers containing real and imaginary components. 
For example, in 3 + 4i, the real component is 3 and the imaginary component is 4.
The built-in complex() function combines real and imaginary components. 
The real() and imag() functions retrieve the individual components.

Boolean Type

The bool data type represents two logical values, true and false. 
It is commonly used in comparisons, conditional statements and logical operations.


String Type

A string is an immutable sequence of bytes commonly used to represent UTF-8 text. 
Strings can also contain arbitrary bytes. The len() function returns the number of bytes, 
while utf8.RuneCountInString() counts Unicode code points in valid UTF-8 text.

# 2. Aggregate Types

Aggregate types combine multiple values into a single value.
Go provides arrays for fixed-length sequences and structs for grouping related fields.

Array

Fixed-length sequence of elements of the same type.

[3]int{80, 90, 85}

Struct

Collection of named fields that can have different types.

struct { Name string; Age int }


# 3. Reference Types

Reference types contain values that refer to underlying data, callable functions or communication channels. 
Depending on the type, multiple values can refer to the same underlying data.

-> Pointer

Stores the memory address of a variable or is nil.

*int

-> Slice

Describes a sequence of elements in an underlying array.

[]int

-> Map

Stores values associated with unique keys.

map[string]int

-> Function

Represents a callable value with a parameter and result signature.

func(int) bool

-> Channel

Enables sending and receiving values of a specified type.

chan int

# 4. Interface Types

An interface defines a set of types, commonly through a collection of required methods.
A type automatically satisfies an ordinary method-based interface when it implements all its required methods with matching signatures.


Zero Values in Go

In Go, variables declared without initialization automatically receive a zero value based on their data type.

- Numeric types receive 0, Boolean receives false, and string receives "".
- Arrays and structs have zero-valued elements or fields, while pointers, slices, maps, functions, channels, and interfaces receive nil.

Go automatically assigns 0 to numeric variables, false to Boolean variables, 
an empty string to name, and nil to the slice numbers.









