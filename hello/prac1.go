// Day-1 Of Practice GO

package main  -- package declaration
import "fmt"  -- import package

func main() {
 fmt.Println("Hello World") -- this is statement
}

Go language me sabhi program, package ke part hote hai or ise hum package keyword se define karte hai. 
whitespaces ko GO ignore karta hai and func main() {} is a function. 
Any code inside its curly brackets {} will be executed.

Note: In Go, any executable code belongs to the main package.

// Variables

In Go, there are two ways to declare a variable:

1. Using var keyword 

var variablename type = value


package main
import "fmt"

func main() {
    var user string = "Shubham Tiwari"
    var x int = 24
    var y float32 = 35.54
    var z bool = true
    fmt.Println(user)
    fmt.Println(x)
    fmt.Println(y)
    fmt.Println(z)
}


2. Using := sign 

variablename := value


package main
import "fmt"

func main(){
    user := "Shubham Tiwari" // apne aap := ye sign variable ke value ke basis par decide krta hai data type ko
    age := 25
    state := "Bihar"
    married := false
    fmt.Println(user)
    fmt.Println(age)
    fmt.Println(state)
    fmt.Println(married)
}



Note: In this case, the type of the variable is inferred from the value (means that the compiler decides the type of the variable, based on the value).

Note: It is not possible to declare a variable using :=, without assigning a value to it.

Variable Declaration With Initial Value


package main
import "fmt"

func main() {
    var student1 string = "Shivam"
    var student2 = "Shubham"
    x := 25

    fmt.Println(student1)
    fmt.Println(student2)
    fmt.Println(x)
}


# Variable Declaration Without Initial Value


package main
import "fmt"

func main() {
    var a string
    var b int
    var c bool

    fmt.Println(a)
    fmt.Println(b)
    fmt.Println(c)
}


These variables are declared but they have not been assigned initial values.

# Value Assignment After Declaration


package main
import "fmt"

func main() {
    var name string
    name = "shubham"

    fmt.Println(name)
}


// Note: It is not possible to declare a variable using ":=" without assigning a value to it.

// Difference Between var and :=

// var = var ka use hum function ke inside or outside dono kar sakte hai. variable declaration and value assignment dono alag alag kar sakte hai isme.
// :=  = ise sirf hum function ke andar hi use kar sakte hai 

// example of var 


package main
import "fmt"

var a int
var b = 24
var c = 28

func main() {
    var a = 25
    fmt.Println(a)
    fmt.Println(b)
    fmt.Println(c)
}


// example using :=


package main
import "fmt"

a := 1

func main() {
  fmt.Println(a)
}


// it shows syntax error: non-declaration statement outside function body

// Go Multiple Variable Declaration

// In Go, it is possible to declare multiple variables on the same line.


package main
import "fmt"

func main() {
  var a, b, c, d int = 1, 3, 5, 7

  fmt.Println(a)
  fmt.Println(b)
  fmt.Println(c)
  fmt.Println(d)
}


// Note: If you use the type keyword, it is only possible to declare one type of variable per line.


package main
import "fmt"

func main() {
  var a, b = 6, "Hello"
  c, d := 7, "World!"

  fmt.Println(a)
  fmt.Println(b)
  fmt.Println(c)
  fmt.Println(d)
}


// Go Variable Declaration in a Block

// Multiple variable declarations can also be grouped together into a block for greater readability:

package main
import "fmt"

func main() {
   var (
     a int
     b int = 1
     c string = "hello"
   )

  fmt.Println(a)
  fmt.Println(b)
  fmt.Println(c)
}

