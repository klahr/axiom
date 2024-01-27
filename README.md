# Axiom Programming Language

## Table of Contents
- [Description](#description)
- [Introduction](#introduction)
- [Maintainers](#maintainers)
- [Contributing](#contributing)

## Description
Axiom is a stack based programming language in very early development.

## Introduction
#### Keywords
The initial stack is [1, 2, 3, 4] where 4 is top. If applicable, the result of a keyword will be displayed.
```
add:  [1, 2, 7]
asm: inline assembly
const
cos:  [1, 2, 3, -0.65...]
depth: == 4
div:  [ 1, 2, 3, 0.777...]
else
eval
fn: function
if
inv:  [1, 2, 3, 0.25]
log:  [1, 2, 3, 0.6]
mul:  [1, 2, 12]
pop:  [1, 2, 3]
pub
push: [1, 2, 3, 4, 4]
read: Read from stdin
rot:  [1, 3, 4, 2]
sin:  [1, 2, 3, -0.76...]
sqrt: [1, 2, 3, 2]
sub:  [1, 2, -1]
swap: [1, 2, 4, 3]
top: *top == 4
use
write: Write *top to /dev/stdout
```

#### Operators
```
&
+
-
/
*
{}
[]
;
```

### Simple example
Add two numbers and write to `stdout`.
```
// #1
fn main {
	push [1] // [1]
	push [2] // [1, 2]
	add      // [3]
	write
}

// #2
fn main {
	eval 1 2 +
	write
}

// #3
fn add_two {
	add
}

// #3.1
fn main {
	push [1, 2] // [1, 2]
	add_two []  // [2]
	write
}

// #3.2
fn main {
	add_two [1, 2] // [2]
	write
}
```

#### Sum element 0 and 2 of the stack
```
fn main {
	push [1, 2, 3] // [1, 2, 3]
	rot            // [2, 3, 1]
	mul            // [2, 3]
	write
}
```

#### Get length of vector
```
use os

fn get_length {
	rot  // [1, 3, 4, 2]
	sub  // [1, 3, 2]
	push // [1, 3, 2, 2]
	mul  // [1, 3, 4]
	swap // [1, 4, 3]
	rot  // [4, 3, 1]
	sub  // [4, 2]
	push // [4, 2, 2]
	mul  // [4, 4]
	add  // [8]
	sqrt // [2.83]
}

fn main {
	get_length [1, 2, 3, 4]  // [2.83]
	if depth == 0 {
		os.exit [1]
	}
	while depth > 0 {
		write
	}
}
```

#### Modules
```
// std/constants.ax
pub const pi = 3.14;

// main.ax
use std

fn main {
	push 2[std.pi] // [3.14, 3.14]
	mul            // [9.86]
	write
}
```

## Maintainers
[~klahr](https://sr.ht/~klahr)

## Contributing
We enthusiastically encourage and welcome contributions.
