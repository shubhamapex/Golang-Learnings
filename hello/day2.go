// Hello world in Go Lang

// Steps to Create a Program

Step 1: Create a Go File
Open a code editor and create a file named first.go.

Step 2: Write the Program

package main
import "fmt"

func main() {
  fmt.Println("Hello World")
}

Step 3: Run the Program
Open a terminal or command prompt, navigate to the folder containing the file and run:

go run first.go

Output

Hello, World!


// Understanding the Program

package main: Identifies the package as an executable program rather than a reusable library package.

import "fmt": Imports the standard library package that provides formatted input and output functions.

func main(): Defines the program's entry point, which is invoked after package initialization.

fmt.Println(): Prints the specified message to standard output and appends a newline.


// Identifiers in Go Language

Identifiers are names given to program elements such as variables, functions, constants, packages and types.
They allow developers to reference different elements within a Go program.

-> Identifiers follow specific naming rules and are case-sensitive.
-> The scope of an identifier determines where it can be referenced within a program.

package main

import "fmt"

func main() {
    var name = "Shubham"
    fmt.Println(name)
}

Explanation:

- main is the package name and also the function name in their respective contexts.
- name is a variable identifier.
- fmt is the imported package name.

Rules for Naming Identifiers
A valid Go identifier must follow these rules:

-> It must begin with a Unicode letter or an underscore (_).
-> Subsequent characters can include Unicode letters, decimal digits and underscores.
-> Identifiers are case-sensitive. For example, age and Age are different identifiers.
-> Reserved keywords cannot be used as identifiers.


// Blank Identifier
  
The underscore (_) is known as the blank identifier. It acts as a placeholder for values that are not needed,
without creating a variable to store them.


package main

import "fmt"

func main() {
    _, b := 10, 20
    fmt.Println(b)
}

Output
20
Explanation: The value 10 is discarded using _, while 20 is stored in b.

// Exported and Unexported Identifiers
  
Go uses identifier naming and declaration rules to control accessibility across packages.

-> Exported identifiers begin with a Unicode uppercase letter and are declared at package level or are field or method names. 
They can be accessed from other packages where applicable.
  
-> Unexported identifiers do not satisfy the export conditions and cannot be accessed directly from other packages.

package mathutil

// Exported identifier
var TotalMarks = 500

// Unexported identifier
var totalMarks = 400
  
Explanation:

TotalMarks can be accessed from other packages that import mathutil.
totalMarks can only be accessed within the mathutil package.
  
Note: A local variable beginning with an uppercase letter is not exported because it is declared inside a function rather than at package level.







