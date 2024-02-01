#ifndef AXIOM_MODULE_H
#define AXIOM_MODULE_H

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

int Module_Resolve(const char* filename, const char* module_name, char* path, size_t max_length);

#ifdef __cplusplus
}
#endif

#endif

