#include <stdio.h>
#include <stdarg.h>

#define AX_STACK_COUNT 4
#define AX_STACK_SIZE 128

double ax_stacks[AX_STACK_COUNT][AX_STACK_SIZE] = {0};
int ax_stack_ptrs[AX_STACK_COUNT] = {0};

double* ax_stack = ax_stacks[0];
int* ax_stack_ptr = ax_stack_ptrs;

void set_a(int n) {
	ax_stack = ax_stacks[0];
	ax_stack_ptr = ax_stack_ptrs;
}

void set_b(int n) {
	ax_stack = ax_stacks[1];
	ax_stack_ptr = ax_stack_ptrs + 1;
}

void set_c(int n) {
	ax_stack = ax_stacks[2];
	ax_stack_ptr = ax_stack_ptrs + 2;
}

void set_d(int n) {
	ax_stack = ax_stacks[3];
	ax_stack_ptr = ax_stack_ptrs + 3;
}

void push(int n, ...) {
	va_list args;
	va_start(args, n);  
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args, double);
		*ax_stack_ptr += 1;
	}
	va_end(args);
}

void push_a(int n, ...) {
	set_a(0);
	va_list args;
	va_start(args, n);  
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args, double);
		*ax_stack_ptr += 1;
	}
	va_end(args);
}

void push_b(int n, ...) {
	set_b(0);
	va_list args;
	va_start(args, n);  
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args, double);
		*ax_stack_ptr += 1;
	}
	va_end(args);
}

void push_c(int n, ...) {
	set_c(0);
	va_list args;
	va_start(args, n);  
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args, double);
		*ax_stack_ptr += 1;
	}
	va_end(args);
}

void push_d(int n, ...) {
	set_d(0);
	va_list args;
	va_start(args, n);  
	for (int i = 0; i < n; ++i) {
		ax_stack[*ax_stack_ptr] = va_arg(args, double);
		*ax_stack_ptr += 1;
	}
	va_end(args);
}

void pop(int n) {
	*ax_stack_ptr -= 1;
}

void print(int n) {
	for (int i = 0; i < AX_STACK_COUNT; i++) {
		for (int j = 0; j < ax_stack_ptrs[i]; j++) {
			printf("%f ", ax_stacks[i][j]);
		}
		printf("\n");
	}
}
