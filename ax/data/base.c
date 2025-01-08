#include <stdio.h>

#define AX_STACK_COUNT 4
#define AX_STACK_SIZE 128

long double ax_stacks[AX_STACK_COUNT][AX_STACK_SIZE] = {0};
int ax_stack_ptrs[AX_STACK_COUNT] = {0};

long double* ax_stack = ax_stacks[0];
int* ax_stack_ptr = ax_stack_ptrs;

void set_a() {
	ax_stack = ax_stacks[0];
	ax_stack_ptr = ax_stack_ptrs;
}

void set_b() {
	ax_stack = ax_stacks[1];
	ax_stack_ptr = ax_stack_ptrs + 1;
}

void set_c() {
	ax_stack = ax_stacks[2];
	ax_stack_ptr = ax_stack_ptrs + 2;
}

void set_d() {
	ax_stack = ax_stacks[3];
	ax_stack_ptr = ax_stack_ptrs + 3;
}

void push(long double x) {
	ax_stack[*ax_stack_ptr] = x;
	*ax_stack_ptr += 1;
}

void pop() {
	*ax_stack_ptr -= 1;
}

void print() {
	for (int i = 0; i < AX_STACK_COUNT; i++) {
		for (int j = 0; j < ax_stack_ptrs[i]; j++) {
			printf("%Lf ", ax_stacks[i][j]);
		}
		printf("\n");
	}
}
