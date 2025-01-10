#include <stdio.h>
#include <stdarg.h>
#include <string.h>
#include <stdlib.h>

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

void ax_rot(int n) {
	double a = ax_stack[*ax_stack_ptr - 3];
	double b = ax_stack[*ax_stack_ptr - 2];
	double c = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 3] = b;
	ax_stack[*ax_stack_ptr - 2] = c;
	ax_stack[*ax_stack_ptr - 1] = a;
}

void ax_rot2(int n) {
	double a = ax_stack[*ax_stack_ptr - 6];
	double b = ax_stack[*ax_stack_ptr - 5];
	double c = ax_stack[*ax_stack_ptr - 4];
	double d = ax_stack[*ax_stack_ptr - 3];
	double e = ax_stack[*ax_stack_ptr - 2];
	double f = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 6] = b;
	ax_stack[*ax_stack_ptr - 5] = c;
	ax_stack[*ax_stack_ptr - 4] = d;
	ax_stack[*ax_stack_ptr - 3] = e;
	ax_stack[*ax_stack_ptr - 2] = f;
	ax_stack[*ax_stack_ptr - 1] = a;
}

void ax_swap(int n) {
	double temp = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 1] = ax_stack[*ax_stack_ptr - 2];
	ax_stack[*ax_stack_ptr - 2] = temp;
}

void ax_abs(int n) {
	double a = ax_stack[*ax_stack_ptr - 1];
	ax_stack[*ax_stack_ptr - 1] = a < 0 ? -a : a;
}

void ax_inc(int n) {
	ax_stack[*ax_stack_ptr - 1] += 1;
}

void ax_dec(int n) {
	ax_stack[*ax_stack_ptr - 1] -= 1;
}

void ax_read(int n) {
	char input[1024];
	if (fgets(input, sizeof(input), stdin) != NULL) {
		char *token = strtok(input, " ");
		while (token != NULL) {
			ax_push(1, atof(token));
			token = strtok(NULL, " ");
		}
	}
}

void ax_write(int n, const char* format, ...) {
	va_list args;
	va_start(args, format);
	vprintf(format, args);
	va_end(args);
}

void ax_over(int n) {
	ax_push(1, ax_stack[*ax_stack_ptr - 2]);
}
