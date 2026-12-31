


// Constant in GO

-> Agar variable ki value fixed ho or use change na kiya jaye.
-> Constant ko define krne ke liye const keyword ka use karte hai.

Syntax
const CONSTNAME type = value

Note: The value of a constant must be assigned when you declare it.

package main
import "fmt"

const PI = 3.14

func main() {
    fmt.Println(PI)
}


# Constants can be declared both inside and outside of a function

# There are two types of constants:

Typed constants

Typed constants are declared with a defined type

package main
import "fmt"

const A int = 1

func main() {
  fmt.Println(A)
}


Untyped constants

Untyped constants are declared without a type

package main
import "fmt"

const A = 1

func main() {
  fmt.Println(A)
}

Note: In this case, the type of the constant is inferred from the value.


# Multiple Constants Declaration

Multiple constants can be grouped together into a block for readability:

package main
import "fmt"

const (
  A int = 1
  B = 3.14
  C = "Hi!"
)

func main() {
  fmt.Println(A)
  fmt.Println(B)
  fmt.Println(C)
}











