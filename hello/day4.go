
// Variables in Go

Variables in Go are named storage locations used to store values during program execution.
Each variable has a data type that determines the values it can hold and the operations that can be performed on it.

Variables can be declared using the var keyword or the short declaration operator (:=).
Variables declared without an initial value automatically receive the zero value of their data type.

Example: Declaring, accessing, and updating variables in Go.

package main

import "fmt"

func main(){
    
    // Declare and initialize variables
    age := 25
    name := "Shubham Kumar"
    salary := 50000.50

    // Access variable values
    fmt.Println("Age:", age)
    fmt.Println("Name:", name)
    fmt.Println("Salary:", salary)

    // Update an existing variable
    age = 26
    fmt.Println("Updated Age:", age)
}

// Variable Declaration

A variable declaration introduces a variable with a name and a data type. 
Go supports declaration using the var keyword and short variable declaration using :=.

1. Declaration Using var

-> The var keyword declares variables inside functions or at the package level. 
-> The type can be specified explicitly or inferred from the initial value.

Syntax:

var variableName dataType = value

2. Declaration Using :=

-> The short variable declaration operator (:=) declares and initializes a variable using type inference.
It can only be used inside functions.

Syntax:

variableName := value

Note: The := operator declares and initializes variables, while = assigns new values to existing variables.

Variable Initialization

Initialization assigns an initial value to a variable. 
Variables declared using var can be initialized during declaration or assigned a value later.

Syntax:

var variableName dataType = value

var age int = 20

For example, var age int = 20 declares the variable age and initializes it with the value 20.

A variable can also be declared first and assigned a value later:

var age int
age = 25
fmt.Println(age)

Here, age initially receives the zero value 0, which is later updated to 25.

// Rules for Naming Variables

Variable names follow the rules for Identifiers in Go.

- Names can contain Unicode letters, Unicode digits, and underscores (_).
- Names cannot begin with a digit.
- Reserved keywords such as var, func, and if cannot be used.
- Variable names are case-sensitive, so age and Age are different.
- Names cannot contain spaces or special characters such as @ and #.
- The underscore (_) is a blank identifier and cannot be used as an ordinary variable name.

// Declaring Multiple Variables

Go allows multiple variables of the same or different data types to be declared in a single statement.

Syntax:

// Variables of the same type
var a, b int = 10, 20

// Variables of different types
var name, price = "Geeks", 49.50

// Short variable declaration
x, y := 30, "Go"


Example: Declaring multiple variables using var and := .


package main

import "fmt"

func main() {
    // Variables of the same type
    var a, b int = 10, 20

    // Variables of different types
    var name, price = "Book", 49.50

    // Using short variable declaration
    x, y := 30, "Go"

    fmt.Println(a, b)
    fmt.Printf("%s %.2f\n", name, price)
    fmt.Println(x, y)
}

Variables a and b share the same explicit type, while the remaining 
variables have their types inferred from their initial values.







