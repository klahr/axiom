#include "module.h"
#include <stdio.h>
#include <libgen.h>
#include <sys/types.h>
#include <sys/stat.h>
#include <unistd.h>
#include <string.h>

const char* search_paths[] = {
	NULL,
	"~/.local/lib",
	"/usr/local/lib",
	"/usr/lib"
};

int Module_Resolve(const char* filename, const char* module_name, char* path, size_t max_length) {
	search_paths[0] = dirname(filename);
	char module_path[4096] = { 0 };
	struct stat info;
	
	for (int i = 0; i < sizeof(search_paths) / sizeof(const char*); ++i) {
		sprintf(module_path, "%s/%s", search_paths[i], module_name);
		printf("searching in: %s\n", module_path);
		if (stat(path, &info) == 0 && S_ISDIR(info.st_mode)) {
			strcpy(module_path, path);
			return 1;
		}
	}

	return 0;
}

