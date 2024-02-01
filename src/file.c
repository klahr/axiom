#include "file.h"
#include <stdlib.h>
#include <stdio.h>
#include <unistd.h>

int File_Open(file_t* f, const char* filename) {
	f->buffer = NULL;
	f->size = 0;

	FILE* file = fopen(filename, "rb");
	if (file == NULL) {
		return -1;
	}

	fseek(file, 0, SEEK_END);
	f->size = ftell(file);
	rewind(file);

	f->buffer = (char*)malloc(f->size + 1);

	size_t read = fread(f->buffer, 1, f->size, file);
	if (read != f->size) {
		fclose(file);
		free(f->buffer);
		return -2;
	}

	f->buffer[f->size] = '\0';

	fclose(file);

	return 1;
}

void File_Close(file_t* f) {
	free(f->buffer);
}

int File_Exists(const char* filename) {
	return access(filename, F_OK) != -1;
}

