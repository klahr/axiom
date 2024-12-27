extern long double ax_st[128];
extern int ax_ptr;

void std_push(long double x) {
	ax_st[ax_ptr++] = x;
}

void std_pop() {
	--ax_ptr;
}

