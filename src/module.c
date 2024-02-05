#include "module.h"
#include <stdio.h>
#include <libgen.h>
#include <sys/types.h>
#include <sys/stat.h>
#include <unistd.h>
#include <string.h>

extern int verbose;

const char* search_paths[] = {
	NULL,
	"~/.local/lib",
	"/usr/local/lib",
	"/usr/lib"
};

int Module_Resolve(const char* filename, const char* module_name, char* path, size_t max_length) {
	char dir[256];
	strcpy(dir, filename);
	search_paths[0] = dirname(dir);
	char module_path[4096] = { 0 };
	struct stat info;
	
	for (int i = 0; i < sizeof(search_paths) / sizeof(const char*); ++i) {
		sprintf(module_path, "%s/%s", search_paths[i], module_name);
		if (verbose) {
			printf("debug: searching in: %s\n", module_path);
		}
		if (stat(module_path, &info) == 0 && S_ISDIR(info.st_mode)) {
			strcpy(path, module_path);
			return 1;
		}
	}

	return 0;
}

