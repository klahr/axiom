#include "lexer.h"
#include "file.h"
#include "module.h"
#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <unistd.h>
#include <libgen.h>
#include <sys/utsname.h>

int verbose;

void help() {
	printf("OVERVIEW: axiom compiler\n\n");
	printf("USAGE: axiom [options] file...\n\n");
	printf("OPTIONS:\n");
	printf("  --stack-depth <value>\n");
	printf("                          Override the default stack depth of 16384.\n");
	printf("  --verbose               Use verbose output.\n");
}

int on_module_token(lexer_t* l, const char* filename) {
	token_t t;
	Lexer_GetNextToken(l, &t);
	printf("debug: resolving module: %s\n", t.name);
	char module_path[4096] = { 0 };
	if (Module_Resolve(filename, t.name, module_path, sizeof(module_path))) {
		return 1;
	} else {
		printf("axiom: \x1b[1;31mfatal error:\x1b[0;1m '%s' module not found\x1b[0;0m\n", t.name);
		return 0;
	}
}

int on_push_on_stack(lexer_t* l, token_t* t, const char* filename) {
	char fname[256];
	strcpy(fname, filename);
	while (1) {
		Lexer_GetNextToken(l, t);
		switch (t->type) {
			case RightParen:
				Lexer_GetNextToken(l, t);
				if (t->type == EndOfLine) {
					return 1;
				} else {
					printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m expexted ';' after expression\x1b[0;0m\n", basename(fname), t->row, t->column);
					return 0;
				}
			case Number:
				printf("debug: push: %f\n", t->number);
			break;
			case Comma:
			break;
			default:
				printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m use of undeclared identifier '%s'\x1b[0;0m\n", basename(fname), t->row, t->column, t->name);
				return 0;
		}
	}
	return 1;
}

int on_push(lexer_t* l, token_t* t, const char* filename) {
	char fname[256];
	strcpy(fname, filename);
	Lexer_GetNextToken(l, t);
	switch (t->type) {
		case LeftParen:
			return on_push_on_stack(l, t, filename);
		break;
		case EndOfLine:
			// TODO: Do push.
			return 1;
		default:
		break;
	}
	printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m expected expression\x1b[0;0m\n", basename(fname), t->row, t->column);
	return 0;
}

int on_write(lexer_t* l, token_t* t, const char* filename) {
	char fname[256];
	strcpy(fname, filename);
	printf("debug: todo: write\n");
	// TODO: Write stack to stdout.
	Lexer_GetNextToken(l, t);
	if (t->type == EndOfLine) {
		return 1;
	} else {
		printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m expexted ';' after expression\x1b[0;0m\n", basename(fname), t->row, t->column);
		return 0;
	}
}

int on_keyword(lexer_t* l, token_t* t, const char* filename) {
	char fname[256];
	strcpy(fname, filename);
	if (strcmp(t->name, "push") == 0) {
		return on_push(l, t, filename);
	} else if (strcmp(t->name, "write") == 0) {
		return on_write(l, t, filename);
	} else {
		printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m use of undeclared identifier '%s'\x1b[0;0m\n", basename(fname), t->row, t->column, t->name);
		return 0;
	}
	return 1;
}

int on_function(lexer_t* l, const char* filename) {
	char fname[256];
	strcpy(fname, filename);
	token_t t;
	Lexer_GetNextToken(l, &t);
	if (t.type != Identifier) {
		printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m expected identifier\x1b[0;0m\n", basename(fname), t.row, t.column);
		return 0;
	}
	if (verbose) {
		printf("debug: on_function: %s\n", t.name);
	}

	Lexer_GetNextToken(l, &t);
	if (t.type != LeftBrace) {
		printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m expected '{'\x1b[0;0m\n", basename(fname), t.row, t.column);
		return 0;
	}

	while (1) {
		Lexer_GetNextToken(l, &t);
		switch (t.type) {
			case RightBrace:
				return 1;
			case Keyword:
				if (!on_keyword(l, &t, filename)) {
					return 0;
				}
				break;
			default:
				printf("got: %d %s\n", t.type, t.name);
				printf("%s:%d:%d \x1b[1;31merror:\x1b[0;1m expected '}'\x1b[0;0m\n", basename(fname), t.row, t.column);
				return 0;
		}
	};
	
	return 1;
}

int main(int argc, char** argv) {
	int stack_depth = 16384;
	int source_files_start = 0;
	verbose = 0;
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
			printf("debug: file: %s\n", argv[i]);
		}
	}

	for (int i = source_files_start; i < argc; ++i) {
		file_t f;
		File_Open(&f, argv[i]);

		//printf("'%s'", f.buffer);

		lexer_t l;
		Lexer_Init(&l, f.buffer);

		while (1) {
			token_t t;
			Lexer_GetNextToken(&l, &t);
			if (t.type == Eof) {
				break;
			}
			switch (t.type) {
			case Module:
				if (!on_module_token(&l, argv[i])) {
					return 1;
				}
				break;
			case Function:
				if (!on_function(&l, argv[i])) {
					return 1;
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
