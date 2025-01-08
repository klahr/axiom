#include <stdio.h>
#include <stdarg.h>

#define AX_STACK_COUNT 4
#define AX_STACK_SIZE 128

double ax_stacks[AX_STACK_COUNT][AX_STACK_SIZE] = {0};
int ax_stack_ptrs[AX_STACK_COUNT] = {0};

double* ax_stack = ax_stacks[0];
int* ax_stack_ptr = ax_stack_ptrs;

void ax_set_a(int n) {
	ax_stack = ax_stacks[0];
	ax_stack_ptr = ax_stack_ptrs;
}

void ax_set_b(int n) {
	ax_stack = ax_stacks[1];
	ax_stack_ptr = ax_stack_ptrs + 1;
}

void ax_set_c(int n) {
	ax_stack = ax_stacks[2];
	ax_stack_ptr = ax_stack_ptrs + 2;
}

void ax_set_d(int n) {
	ax_stack = ax_stacks[3];
	ax_stack_ptr = ax_stack_ptrs + 3;
}

void ax_push(int n, ...) {
	va_list args;
	va_start(args, n);  
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args, double);
		*ax_stack_ptr += 1;
	}
	va_end(args);
}

void ax_push_with_va_list(int n, va_list args) {
	va_list args_copy;
	va_copy(args_copy, args);  // Copy the va_list for safe usage
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args_copy, double);
		*ax_stack_ptr += 1;
	}
	va_end(args_copy);  // Clean up the copied va_list
}

void ax_push_a(int n, ...) {
	va_list args;
	va_start(args, n);
	ax_set_a(0);
	ax_push_with_va_list(n, args);
	va_end(args);
}

void ax_push_b(int n, ...) {
	va_list args;
	va_start(args, n);
	ax_set_b(0);
	ax_push_with_va_list(n, args);
	va_end(args);
}

void ax_push_c(int n, ...) {
	va_list args;
	va_start(args, n);
	ax_set_c(0);
	ax_push_with_va_list(n, args);
	va_end(args);
}

void ax_push_d(int n, ...) {
	va_list args;
	va_start(args, n);
	ax_set_d(0);
	ax_push_with_va_list(n, args);
	va_end(args);
}

void ax_pop(int n) {
	*ax_stack_ptr -= 1;
}

void sys_print(const char *str) {
	while (*str) {
		__asm__(
			"movq $1, %%rax\n"
			"movq $1, %%rdi\n"
			"movq %0, %%rsi\n"
			"movq $1, %%rdx\n"
			"syscall"
			:
			: "r"(str)
			: "rax", "rdi", "rsi", "rdx"
		);
		str++;
	}
}

void ax_print(int n) {
	for (int i = 0; i < AX_STACK_COUNT; i++) {
		for (int j = 0; j < ax_stack_ptrs[i]; j++) {
			printf("%f ", ax_stacks[i][j]);
		}
		if (ax_stack_ptr[i] > 0) {
			printf("\n");
		}
	}
}

void ax_mul(int n) {
	double a = ax_stack[*ax_stack_ptr - 2];
	double b = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 2] = a * b;
	ax_pop(0);
}

void ax_add(int n) {
	double a = ax_stack[*ax_stack_ptr - 2];
	double b = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 2] = a + b;
	ax_pop(0);
}

void ax_sub(int n) {
	double a = ax_stack[*ax_stack_ptr - 2];
	double b = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 2] = a - b;
	ax_pop(0);
}

void ax_div(int n) {
	double a = ax_stack[*ax_stack_ptr - 2];
	double b = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 2] = a / b;
	ax_pop(0);
}

void ax_chs(int n) {
	ax_stack[*ax_stack_ptr - 1] = -ax_stack[*ax_stack_ptr - 1];
}

void ax_dup(int n) {
	ax_stack[*ax_stack_ptr] = ax_stack[*ax_stack_ptr - 1];
	*ax_stack_ptr += 1;
}

void ax_clear(int n) {
	*ax_stack_ptr = 0;
}

void ax_inv(int n) {
	ax_stack[*ax_stack_ptr - 1] = 1 / ax_stack[*ax_stack_ptr - 1];
}

void ax_swap(int n) {
	double temp = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 1] = ax_stack[*ax_stack_ptr - 2];
	ax_stack[*ax_stack_ptr - 2] = temp;
}

double sys_sqrt(double x) {
	double result;
	__asm__("fldl %1; fsqrt; fstpl %0" : "=m"(result) : "m"(x));
	return result;
}

void ax_sqrt(int n) {
	double result = sys_sqrt(ax_stack[*ax_stack_ptr - 1]);
	ax_stack[*ax_stack_ptr - 1] = result;
}
