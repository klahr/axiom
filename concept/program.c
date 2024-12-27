long double ax_st[128] = { 0.0 };
int ax_ptr = 0;

extern void std_push(long double x);
extern void std_pop();
extern void std_print_st();

extern void math_sqrt();

int main(void) {
	std_push(9.0L);
	math_sqrt();
	std_print_st();

	return 0;
}

