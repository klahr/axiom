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
	push (1)         // (1)
	duplicate_top () // (1, 1)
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
Todo

### Loops
Todo

### Keywords
The initial stack consists of the values (1, 2, 3, 4), with 4 being the top element. If applicable, the result after the operation of a keyword will be displayed.
```
add:   (1, 2, 7)
asm:   inline assembly
const
cos:   (1, 2, 3, -0.65...)
depth: 4
div:   (1, 2, 3, 0.777...)
else
eval
fn:    function
if
inv:   (1, 2, 3, 0.25)
ln
log:   (1, 2, 3, 0.6)
mul:   (1, 2, 12)
pop:   (1, 2, 3)
pub
push:  (1, 2, 3, 4, 4)
read:  Read from stdin
rot:   (1, 3, 4, 2)
rot2
sin:   (1, 2, 3, -0.76...)
sqrt:  (1, 2, 3, 2)
sub:   (1, 2, -1)
swap:  (1, 2, 4, 3)
top:   top[0] == 4
use
write: Write top[0] to /dev/stdout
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

### Simple examples
Add two numbers and write to `stdout`. The contents of the stack are displayed within parentheses.
```
// #1
fn main {
	push (1) // (1)
	push (2) // (1, 2)
	add      // (3)
	write
}

// #2
fn main {
	eval 1 2 +
	write // (3)
}

// #3
fn add_two {
	add
}

// #3.1
fn main {
	push (1, 2) // (1, 2)
	add_two ()  // (3)
	write
}

// #3.2
fn main {
	add_two (1, 2) // (3)
	write
}
```

#### Multiply element 0 and 2 of the stack
```
fn main {
	push (1, 2, 3) // (1, 2, 3)
	rot            // (2, 3, 1)
	mul            // (2, 3)
	write
}
```

#### Get length of 2D vector
```
use os

fn get_length {
	rot  // (1, 3, 4, 2)
	sub  // (1, 3, 2)
	push // (1, 3, 2, 2)
	mul  // (1, 3, 4)
	swap // (1, 4, 3)
	rot  // (4, 3, 1)
	sub  // (4, 2)
	push // (4, 2, 2)
	mul  // (4, 4)
	add  // (8)
	sqrt // (2.83)
}

fn main {
	get_length (1, 2, 3, 4)  // (2.83)
	if depth == 0 {
		os::exit (1)
	}
	while depth > 0 {
		write
	}
}
```

## Maintainers
[~klahr](https://sr.ht/~klahr)

## Contributing
We enthusiastically encourage and welcome contributions.
