#include <math.h>

extern long double ax_st[128];
extern int ax_ptr;

void math_sqrt() {
	ax_st[ax_ptr - 1] = sqrt(ax_st[ax_ptr - 1]);
}

