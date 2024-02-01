#ifndef AXIOM_GENERATOR_H
#define AXIOM_GENERATOR_H

#include "lexer.h"

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
}generator_t;

int Generator_Parse(generator_t* g, lexer_t* l);

#ifdef __cplusplus
}
#endif

#endif

