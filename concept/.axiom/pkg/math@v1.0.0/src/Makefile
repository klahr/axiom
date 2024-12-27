LIB_NAME = libax_math.so
OUTPUT_DIR = ../../../lib

CC = gcc
CFLAGS = -fPIC -shared -g
LIBS = -lm

SRCS = $(wildcard *.c)

$(OUTPUT_DIR)/$(LIB_NAME): $(SRCS)
	mkdir -p $(OUTPUT_DIR)
	$(CC) $(CFLAGS) -o $(OUTPUT_DIR)/$(LIB_NAME) $(SRCS) $(LIBS)

clean:
	rm -f $(OUTPUT_DIR)/$(LIB_NAME)

