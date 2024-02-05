# Axiom Programming Language

> _**Notice:**_ Axiom is currently under development, and a compiler is not yet available.

## Table of Contents
- [Description](#description)
- [Introduction](#introduction)
- [Maintainers](#maintainers)
- [Contributing](#contributing)

## Description
Axiom is a native x86_64 stack-based programming language designed for solving mathematical problems.

### Hello Tau
```axiom
use std

// Write "6.28" (3.14 + 3.14) to stdout.
fn main {
	push (std::pi, std::pi)
	add
	write
}
```
### Hello World!
```
use std

fn main {
    std::print "hello, world!\n"
}
```

## Introduction
Axiom exclusively employs a singular data type—64-bit float. Additionally, it features a stack that supports fundamental operations such as `push`, `pop`, and others. Notably, the language has no stack allocated variables, return values, or any other states beyond the stack.

### Compile And Run
```
$ axiom -o hello-tau main.ax
$ ./hello-tau
6.28
```
### Breaking Down Hello Tau
```
use std
```
This statement imports the modules that are necessary for our use. In this instance, we utilize the `std` module.

```
fn main
```
This serves as the entry point for our program and must exist in all executables.

```
push (std::pi, std::pi)
```
Values enclosed within parentheses are pushed onto the stack, resulting in an increase in its depth to two in this case.

```
add
```
Performs addition on the two topmost values that have been pushed onto the stack. The result will be placed at the top of the stack. Prior to the operation, the stack contains (3.14, 3.14), and following the addition operation, it will contain (6.28).

```
write
```
This writes the `top` value of the stack to `stdout`.

### Funtion Calls
```
fn duplicate_top {
	push (top[0])
}

fn main {
	push (1)      // (1)
	duplicate_top // (1, 1)
}
```
This code initiates a function call that takes the top value from the stack and pushes it.

### Comments
Comments in the code are denoted by `//`. It's important to note that multi-line comments are not supported.
```
fn main {
	push (1, 2, 3) // Pushes 1, 2 and 3 onto the stack.
}
```

### Modules
Modules are searched for in the `root` folder of the project as well as in the `/usr/lib/axiom` directory.
```
.
├── hello
│   └── seven.ax
└── main.ax
```
```
// hello/seven.ax
pub const seven = 7
```
```
// main.ax
use hello

fn main {
	push (hello::seven)
	write
}
```
```
$ axiom -o seven -lhello main.ax
$ ./seven
7
```

### Conditionals
```
fn main {
	push (1)     // (1)
	if top[0] == 1 {
		push (2) // (1, 2)
	} else {
		push (3) // (1, 3)
	}
}
```

### Loops
This section is pretty much a placeholder.
```
fn main {
	for i = range 0..9 {
		push (i)
	} // (0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
}
```

### Simple examples
Perform the addition of two numbers and output the result to the standard output (`stdout`). The contents of the stack are presented within parentheses. Each `main` function executes the same addition operation but employs distinct approaches.
```
// #1
fn main {
	push (1) // (1)
	push (2) // (1, 2)
	add      // (3)
	write    // ()
}

// #2
fn main {
	eval 1 2 + // (3)
	write      // ()
}

// #3
fn add_two {
	add
}

// #3.1
fn main {
	push (1, 2) // (1, 2)
	add_two     // (3)
	write       // ()
}

// #3.2
fn main {
	add_two (1, 2) // (3)
	write          // ()
}
```

#### Multiply element 0 and 2 of the stack
```
fn main {
	push (1, 2, 3) // (1, 2, 3)
	rot            // (2, 3, 1)
	mul            // (2, 3)
	write          // (2)
}
```

#### Get length of 2D vector
```
use os

fn get_length {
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

fn main {
	get_length (1, 2, 3, 4) // (2.83)
	if depth != 1 {
		os::exit (1)
	}
}
```

### Keywords
The initial stack consists of the values (1, 2, 3, 4), with 4 being the top element. If applicable, the result after the operation of a keyword will be displayed.

#### add
Sum the two elements currently at the top of the stack and store the result at the top.
```
fn main {
	push (1, 2) // (1, 2)
	add         // (3)
}
```

#### asm
Inline assembly code.
```
fn main {
	asm {
		movsd xmm0, qword 1.0
	}
}
```

#### chs
Change sign of the topmost element.
```
fn main {
	push (1, 2) // (1, 2)
	chs         // (1, -2)
}
```

#### clear
Clears the stack
```
fn main {
	push (1, 2, 3) // (1, 2, 3)
	clear          // ()
}
```

#### const
The `const` keyword is employed for declaring constants.
```
const foo = 2

fn main {
	push (foo) // (2)
}
```

#### depth
Retrieves the depth of the stack.
```
fn main {
	push (1, 1, 1) // (1, 1, 1)
	push (depth)   // (1, 1, 1, 3)
}
```

#### div
Divides the two elements currently at the top of the stack and stores the result at the top.
```
fn main {
	push (8, 4) // (8, 4)
	div         // (2)
}
```

#### dup
Duplicates the topmost element of the stack.
```
fn main {
	push (1) // (1)
	dup      // (1, 1)
}
```

#### eval
This is used to evaluate one-line expressions.
```
fn main {
	eval 2 3 5 + + // (10)
}
```

#### fn
Function declaration.
```
fn main {}
```

#### if, else
Conditional.
```
fn main() {
	push (1, 2)
	if top[0] == 2 {
		// Do something.
	} else {
		// Do something else.
	}
}
```

#### inv
Inverse the top value.
```
fn main {
	push (4) // (4)
	inv      // (0.25)
}
```

#### mul
Multiplies the two elements currently at the top of the stack and stores the result at the top.
```
fn main {
	push (8, 4) // (8, 4)
	mul         // (32)
}
```

#### pop
Removes the element at the top of the stack.
```
fn main {
	push (1, 2) // (1, 2)
	pop         // (1)
	pop         // ()
}
```

#### pow
Calculates the power of `top[0]^top[1]`.
```
fn main {
	push (4, 3) // (4, 3)
	pow         // (64)
}
```

#### pub
This is used to declare a function or constant as public within a module. When marked as public, it becomes accessible to other modules.
```
// hello/constants.ax
pub const pi = 3.14
```
```
// main.ax
use hello

fn main {
	push (hello::pi) // (3.14)
}
```

#### push
Appends one or more values to the stack.
```
fn main {
	push (1)    // (1)
	push (2, 3) // (1, 2, 3)
}
```

#### read
Read a value from standard input (`stdin`).
```
$ echo "100 200" | ./hello
```
```
fn main {
	read // (100, 200)
}
```

#### rot
Rotates the three elements currently at the top of the stack.
```
fn main {
	push (1, 2, 3, 4) // (1, 2, 3, 4)
	rot               // (1, 3, 4, 2)
}
```
#### rot2
Rotates the six elements currently at the top of the stack.
```
fn main {
	push (1, 2, 3, 4, 5, 6, 7) // (1, 2, 3, 4, 5, 6, 7)
	rot2                       // (1, 3, 4, 5, 6, 7, 2)
}
```

#### sqrt
Square root of the topmost element.
```
fn main {
	push (9) // (9)
	sqrt     // (3)
}
```

#### sub
Subtracts the two elements currently at the top of the stack and stores the result at the top.
```
fn main {
	push (8, 5) // (8, 5)
	sub         // (3)
}
```

#### swap
Exchange the positions of the two elements currently at the top of the stack.
```
fn main {
	push (1, 2, 3) // (1, 2, 3)
	swap           // (1, 3, 2)
}
```

#### top
A reference to the top of the stack.
```
fn main {
	push (1, 2, 3) // (1, 2, 3)
	push (top[0])  // (1, 2, 3, 3)
	push (top[2])  // (1, 2, 3, 3, 2)
}
```

#### use
Use this to import a module.
```
use std

fn main {
	push (std::pi)
}
```

#### write
Writes the topmost element of the stack to standard output (`stdout`) and pops the stack.
```
fn main {
	push (3) // (3)
	write    // ()
}
```

### Operators
```
+
-
/
*
{}
[]
::
==
```

### Standard Library
Axiom includes a standard library containing useful functions and constants.


#### fn std::ln
The natural logarithm.
```
use std

fn main {
	push (1) // (1)
	std::ln  // (0)
}
```

#### fn std::log
The base-10 logarithm.
```
use std

fn main {
	push (100) // (100)
	std::log   // (2)
}
```

#### More functions
```
std::abs
std::acos
std::asin
std::atan
std::ceil
std::cos
std::exp
std::floor
std::sin
std::tan
```

#### constants
```
std::e
std::pi
std::tau
```

## Maintainers
[~klahr](https://sr.ht/~klahr)

## Contributing
We enthusiastically encourage and welcome contributions.
