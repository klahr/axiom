" https://github.com/vim/vim/blob/master/runtime/syntax/cpp.vim#L115

syn keyword axModule    use
syn keyword axStructure fn
syn keyword axType      add asm chs clear const depth div dup eval if else inv mul pop pow pub push read rot rot2 sqrt sub swap top write

hi def link axModule    Include
hi def link axStructure Structure
hi def link axType      Type
