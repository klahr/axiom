# Axiom Programming Language
![Alt text](animation.gif "Demo")
## Table of Contents
- [Description](#description)
- [Introduction](#introduction)
- [Install](#install)
- [Usage](#usage)
- [Maintainers](#maintainers)
- [Contributing](#contributing)

## Description
Axiom is a native x86_64 stack-based programming language designed for solving mathematical problems.

### First Program
```
$ mkdir hello
$ cd hello
$ touch hello.ax
```
Modify the `hello.ax` file to contain the following code:
```
fn main() {
	write "Hello, World!\n"
}
```
Compile and run the program:
```
$ axiom -run hello.ax
Hello, World!
```
You may also compile the program to an executable:
```
$ axiom -o hello hello.ax
$ ./hello
Hello, World!
```

## Introduction
Axiom employs a singular data type — 64-bit float. Additionally, it features four stacks (`a`, `b`, `c` and `d`) that supports fundamental operations such as `push`, `pop`, and many others.

## Install
The project is written i Go, so you need to have Go installed on your machine. You can download it [here](https://golang.org/dl/) or install it using your package manager.
```bash
$ git clone https://github.com/klahr/axiom
$ cd axiom
$ make
$ sudo make install
```

## Usage

### Compile And Run
```
$ axiom -run samples/hello-tau.ax
6.283185
```
### Breaking Down Hello Tau
This is available at `samples/hello-tau.ax`.
```
use std

fn main() {
	push std.PI std.PI
	add
	print
}
```
```
use std
```
This statement imports the modules that are necessary for our use. In this instance, we utilize the `std` module as it contains the constant `PI`.

```
fn main()
```
This serves as the entry point for our program and must exist in all executables.

```
push std.PI std.PI
```
Values are pushed onto the stack, resulting in an increase in its depth to two in this case.

```
add
```
Performs addition on the two topmost values that have been pushed onto the stack. The result will be placed at the top of the stack. Prior to the operation, the stack contains (3.14, 3.14), and following the addition operation, it will contain (6.28).

```
print
```
This prints the stacks to `stdout`.

### Funtion calls
```
fn greet() {
	write "Hello"
}

fn main() {
	greet
}
```
This code initiates a function call that prints "Hello" to `stdout`.

### Comments
Comments in the code are denoted by `//`. It's important to note that multi-line comments are not supported.
```
fn main() {
	push 1 2 3 // Pushes 1, 2 and 3 onto the stack.
}
```

### Modules
Modules are searched for in the `root` folder of the project as well as in the `/usr/lib/axiom` directory. You may also use an absolute or relative path to import a module.
```
.
├── hello
│   └── seven.ax
└── main.ax
```
```
// hello/seven.ax
const SEVEN = 7
```
```
// main.ax
use hello

fn main() {
	push hello.SEVEN
	print
}
```
```
$ axiom -run main.ax
7.0
```

### Simple examples

#### Multiply element 0 and 2 of the stack
```
fn main() {
	push 1 2 3 // (1, 2, 3)
	rot        // (2, 3, 1)
	mul        // (2, 3)
	print      // (2, 3)
}
```

#### Get length of 2D vector
In this example we calculate the length of a 2D vector between the points (1, 2) and (3, 4). Note that this is a simple example and the length can be calculated using the Pythagorean theorem by calling `hypot`.
```
use std

fn get_length() {
	rot  // (1, 3, 4, 2)
	sub  // (1, 3, 2)
	dup  // (1, 3, 2, 2)
	mul  // (1, 3, 4)
	swap // (1, 4, 3)
	rot  // (4, 3, 1)
	sub  // (4, 2)
	dup  // (4, 2, 2)
	mul  // (4, 4)
	add  // (8)
	sqrt // (2.83)
}

fn main() {
	push 1 2 3 4 // (1, 2, 3, 4)
	get_length   // (2.83)
	print
}
```

#### Matrix multiplication
In this example we multiply two 2x2 matrices.
```
[1, 2] * [2, 0] = [ 4,  6]
[3, 4]   [1, 3]   [10, 12]
```
```
use math

fn main() {
	// Matrix A
	push 1 2 3 4 // (1, 2, 3, 4)

	// Matrix B
	push 2 0 1 3 // (1, 2, 3, 4, 2, 0, 1, 3)

	math.mul2m2m // (4, 6, 10, 12)
}
```

#### Rotate a point
In this example we rotate a point (1, 0, 0, 1) by 90 degrees.
```
[0, -1, 0, 0]   [1]   [0]
[1,  0, 0, 0] * [0] = [1]
[0,  0, 1, 0]   [0]   [0]
[0,  0, 0, 1]   [1]   [1]
```
```
use math

fn main() {
	// Rotation matrix
	push 0 -1 0 0 // (0, -1, 0, 0)
	push 1  0 0 0 // (0, -1, 0, 0, 1, 0, 0, 0)
	push 0  0 1 0 // (0, -1, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0)
	push 0  0 0 1 // (0, -1, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1)

	// Point to rotate
	push 1 0 0 1 // (0, -1, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 1, 0, 0, 1)

	math.mul4m4v // (0, 1, 0, 1)
}
```

### Keywords

#### `const`
The `const` keyword is employed for declaring constants.
```
const FOO = 2

fn main() {
	push FOO // (2)
}
```

#### `fn`
Function declaration.
```
fn main() {}
```

#### `je, jg, jge, jgez, jl, jle, jlez, jmp, jnz, jz`
Jump instructions. Comparison is performed on the top two elements of the stack.
| Keyword | Description                      |
| ------- | -------------------------------- |
| `je`    | Jump if equal                    |
| `jg`    | Jump if greater                  |
| `jge`   | Jump if greater or equal         |
| `jgez`  | Jump if greater or equal to zero |
| `jl`    | Jump if less                     |
| `jle`   | Jump if less or equal            |
| `jlez`  | Jump if less or equal to zero    |
| `jmp`   | Jump                             |
| `jnz`   | Jump if not zero                 |
| `jz`    | Jump if zero                     |
```
use os

fn main() {
	push 1 1 // (1, 1)
	je ExitSuccess
	jmp ExitFail

ExitSuccess:
	os.exit 0

ExitFail:
	os.exit 1
}
```

#### `use`
Use this to import a module.
```
use std

fn main() {
	push std.PI
}
```

### Language Functions
The initial stack consists of the values (1, 2, 3, 4), with 4 being the top element. If applicable, the result after the operation of a keyword will be displayed.

#### `abs`
Absolute value of the topmost element.
```
fn main() {
	push -1 // (-1)
	abs     // (1)
}
```

#### `add`
Sum the two elements currently at the top of the stack and store the result at the top.
```
fn main() {
	push 1 2 // (1, 2)
	add      // (3)
}
```

#### `chs`
Change sign of the topmost element.
```
fn main() {
	push 1 2 // (1, 2)
	chs      // (1, -2)
}
```

#### `clear`
Clears the stack
```
fn main() {
	push 1 2 3 // (1, 2, 3)
	clear      // ()
}
```

#### `dec`
Decrement the top value.
```
fn main() {
	push 1 // (1)
	dec    // (0)
}
```

#### `depth (not yet supported)`
Retrieves the depth of the stack.
```
fn main() {
	push 1 1 1 // (1, 1, 1)
	push depth // (1, 1, 1, 3)
}
```

#### `div`
Divides the two elements currently at the top of the stack and stores the result at the top.
```
fn main() {
	push 8 4 // (8, 4)
	div      // (2)
}
```

#### `dup`
Duplicates the topmost element of the stack.
```
fn main() {
	push 1 // (1)
	dup    // (1, 1)
}
```

#### `eval`
This is used to evaluate one-line expressions.
| Command  | Description                |
| -------- | -------------------------- |
| `+`, `-` | Addition, subtraction      |
| `*`, `/` | Multiplication, division   |
| `%`      | Modulo (remainder)         |
| `^`      | Exponentiation             |
| `v`      | Square root                |
| `d`      | Duplicate top of the stack |
```
fn main() {
	eval "2 3 4 + + d * v" // (9)
}
```

#### `inc`
Increment the top value.
```
fn main() {
	push 1 // (1)
	inc    // (2)
}
```

#### `inv`
Inverse the top value.
```
fn main() {
	push 4 // (4)
	inv    // (0.25)
}
```

#### `mul`
Multiplies the two elements currently at the top of the stack and stores the result at the top.
```
fn main() {
	push 8 4 // (8, 4)
	mul      // (32)
}
```

#### `over`
Duplicates the second element from the top of the stack.
```
fn main() {
	push 1 2 3 // (1, 2, 3)
	over       // (1, 2, 3, 2)
}
```

#### `pop`
Removes the element at the top of the stack.
```
fn main() {
	push 1 2 // (1, 2)
	pop      // (1)
	pop      // ()
}
```

#### `push`
Appends one or more values to the stack.
```
fn main() {
	push 1   // (1)
	push 2 3 // (1, 2, 3)
}
```

#### `read`
Reads space separated values from `stdin` and pushes it onto the stack.
```
fn main() {
	read  // (1, 2, 3)
	print // (1, 2, 3)
}
```
```
$ axiom -o program main.ax
$ echo "1 2 3" | ./program
1.000000 2.000000 3.000000
```

#### `return`
Return from a function.
```
fn main() {
	push 1 2 3 // (1, 2, 3)
	return     // (1, 2, 3)
	print      // Unreachable code!
}
```
}

#### `rot`
Rotates the three elements currently at the top of the stack.
```
fn main() {
	push 1 2 3 4 // (1, 2, 3, 4)
	rot          // (1, 3, 4, 2)
}
```
#### `rot2`
Rotates the six elements currently at the top of the stack.
```
fn main() {
	push 1 2 3 4 5 6 7 // (1, 2, 3, 4, 5, 6, 7)
	rot2               // (1, 3, 4, 5, 6, 7, 2)
}
```

#### `set_<stack>`
Axiom supports four stacks. The default stack is `a`, but you can switch to `b`, `c`, or `d` using the `set_<stack>` keyword.
```
fn main() {
	push 1 2 3 // a = (1, 2, 3)
	set_b
	push 4 5 6 // a = (1, 2, 3), b = (4, 5, 6)
}
```

#### `sub`
Subtracts the two elements currently at the top of the stack and stores the result at the top.
```
fn main() {
	push 8 5 // (8, 5)
	sub      // (3)
}
```

#### `swap`
Exchange the positions of the two elements currently at the top of the stack.
```
fn main() {
	push 1 2 3 // (1, 2, 3)
	swap       // (1, 3, 2)
}
```

#### `print`
Prints all stacks to `stdout`.
```
fn main() {
	push 3 // (3)
	print  // (3)
}
```

#### `write`
It is possible to write to `stdout` using the `write` keyword.
```
fn main() {
	write "Hello, %s!\n" "John Doe"
}
```

#### `ln`
The natural logarithm.
```
fn main() {
	push 1 // (1)
	ln     // (0)
}
```

#### `log10`
The base-10 logarithm.
```
fn main() {
	push 100 // (100)
	log10    // (2)
}
```

#### `pow`
Calculates the power of.
```
fn main() {
	push 2 10 // (2, 10)
	pow       // (1024)
}
```

#### `sq`
Square the topmost element.
```
fn main() {
	push 9 // (9)
	sq     // (81)
}
```

#### `sqrt`
Square root of the topmost element.
```
fn main() {
	push 9 // (9)
	sqrt   // (3)
}
```

#### More functions
```
acos
asin
atan
cbrt
ceil
cos
exp
exp2
floor
hypot
round
sin
tan
```

#### constants
```
std.E
std.PI
std.TAU
```

### Math library

### `math.degrees`
Converts radians to degrees.
```
use math
use std

fn main() {
    push std.PI  // (3.14)
    math.degrees // (180)
}
```

#### `math.radians`
Converts degrees to radians.
```
use math

fn main() {
	push 180     // (180)
	math.radians // (3.14)
}
```

### Inline C
Axiom supports inline C code. This example demonstrates how to push a double value onto the default (`a`) stack using inline C, and then push the same values in Axiom to the `b` stack.
```
fn main() {
<<C
	double x = 1.0;
	double y = 2.0;
	double z = 3.0;
	ax_push(3, x, y, z);
C>>

	set_b // Activate the b stack
	push 1.0 2.0 3.0

	print
}
```

## Maintainers
[~klahr](https://github.com/klahr)

## Contributing
We enthusiastically encourage and welcome contributions.
