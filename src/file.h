#ifndef AXIOM_FILE_H
#define AXIOM_FILE_H

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
	char* buffer;
	long size;
}file_t;

int File_Open(file_t* f, const char* filename);
void File_Close(file_t* f);
int File_Exists(const char* filename);

#ifdef __cplusplus
}
#endif

#endif

