#include <stdio.h>

extern long double ax_st[128];
extern int ax_ptr;

void std_print_st() {
	for (int i = 0; i < ax_ptr; ++i) {
		printf("%Lf\n", ax_st[i]);
	}
}

