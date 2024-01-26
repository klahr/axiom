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
```
add
asm
const
cos
depth
div
else
eval
fn
if
inv
log
mul
pop
pub
push
read
rot
sin
sqrt
sub
swap
top
use
write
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
	push 1
	push 2
	add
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
	push [1, 2]
	add_two []
	write
}

// #3.2
fn main {
	add_two [1, 2]
	write
}
```

#### Sum element 0 and 2 of the stack
```
fn main {
	push [1, 2, 3]
	push top+2
	mul
	write
}
```

#### Modules
```
// std/constants.ax
const pi = 3.14;

// main.ax
use std;

fn main {
	push 2[std.pi]
	mul
	write
}
```

## Maintainers
[~klahr](https://sr.ht/~klahr)

## Contributing
We enthusiastically encourage and welcome contributions.
