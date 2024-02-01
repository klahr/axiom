#include "lexer.h"
#include "file.h"
#include "module.h"
#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <unistd.h>
#include <sys/utsname.h>

void help() {
	printf("OVERVIEW: axiom compiler\n\n");
	printf("USAGE: axiom [options] file...\n\n");
	printf("OPTIONS:\n");
	printf("  --stack-depth <value>\n");
	printf("                          Override the default stack depth of 16384.\n");
	printf("  --verbose               Use verbose output.\n");
}

int main(int argc, char** argv) {
	int stack_depth = 16384;
	int source_files_start = 0;
	int verbose = 0;
	for (int i = 1; i < argc; ++i) {
		if (strcmp(argv[i], "--stack-depth") == 0) {
			if (i < argc - 1) {
				stack_depth = atoi(argv[++i]);
				if (stack_depth <= 0) {
					printf("axiom: \x1b[1;31merror:\x1b[0;1m invalid stack depth: '%s'\x1b[0;0m\n", argv[i]);
					return 1;
				}
			} else {
				printf("axiom: \x1b[1;31merror:\x1b[0;1m missing stack depth\x1b[0;0m\n");
				return 1;
			}
		} else if (strcmp(argv[i], "--version") == 0) {
			printf("axiom version 0.0.1\n");
			char buffer[4096] = { 0 };
			ssize_t len = readlink("/proc/self/exe", buffer, sizeof(buffer) - 1);
			struct utsname system_info;
			if (uname(&system_info) == 0) {
				printf("Target: %s-%s\n", system_info.machine, system_info.sysname);
			}
			if (len != -1) {
				printf("InstalledDir: %s\n", buffer);
			}
			return 0;
		} else if (strcmp(argv[i], "--help") == 0) {
			help();
			return 0;
		} else if (strcmp(argv[i], "--verbose") == 0) {
			verbose = 1;
		} else if (strncmp(argv[i], "-", 1) == 0) {
			printf("axiom: \x1b[1;31merror:\x1b[0;1m unknown argument: '%s'\x1b[0;0m\n", argv[i]);
			return 1;
		} else {
			source_files_start = i;
			break;
		}
	}

	if (source_files_start == 0) {
		printf("axiom: \x1b[1;31merror:\x1b[0;1m no input files\x1b[0;0m\n");
		return 1;
	}

	for (int i = source_files_start; i < argc; ++i) {
		if (!File_Exists(argv[i])) {
			printf("axiom: \x1b[1;31merror:\x1b[0;1m no such file or directory '%s'\x1b[0;0m\n", argv[i]);
			return 1;
		}
		if (verbose) {
			printf("file: %s\n", argv[i]);
		}
	}

	for (int i = source_files_start; i < argc; ++i) {
		file_t f;
		File_Open(&f, argv[1]);

		printf("'%s'", f.buffer);

		lexer_t l;
		Lexer_Init(&l, f.buffer);

		char module_path[4096] = { 0 };

		while (1) {
			token_t t;
			Lexer_GetNextToken(&l, &t);
			if (t.type == Eof) {
				break;
			}
			switch (t.type) {
			case Module:
				if (Module_Resolve(argv[i], t.name, module_path, sizeof(module_path))) {
					printf("module found: %s\n", module_path);
				} else {
					printf("module not found: %s\n", t.name);
				}
				break;
			default:
				//printf("axiom: warning: unhandled type\n");
				break;
			}
			//printf("type: %d, name: %s number: %f\n", t.type, t.name, t.number);
		}
		fflush(stdout);

		File_Close(&f);
	}

	return 0;
}
