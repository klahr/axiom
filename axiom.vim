if exists("b:current_syntax")
    finish
endif

syntax keyword axiomKeyword use fn const
syntax keyword axiomType abs add chs clear dec div dup inc inv je jg jge jl jle jmp jne jnz jz mul over pop print push read return rot set_a set_b set_c set_d sub swap write
syntax match axiomNumber /\<\d\+\>/
syntax match axiomString /".*"/
syntax match axiomComment /\/\/.*/
syntax match axiomLabel /^\w\+\:/
syntax match axiomFunction /\<fn\s\+\zs\w\+\>/
syntax match axiomUseName /\<use\s\+\zs\w\+\>/

highlight link axiomKeyword Keyword
highlight link axiomType Type
highlight link axiomNumber Number
highlight link axiomString String
highlight link axiomComment Comment
highlight link axiomLabel Label
highlight link axiomFunction Function
highlight link axiomUseName Identifier

let b:current_syntax = "axiom"
