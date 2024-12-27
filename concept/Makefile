TARGET = program

CC = gcc
CFLAGS = -g -O0 -fno-omit-frame-pointer -L. -lax_std -lax_math -Wl,-rpath,.

SRCS = program.c

LIBS = -lax_std -lax_math
LIB_PATHS = -L./std -L./math

$(TARGET): $(SRCS) $(wildcard *.so)
	$(CC) -o $(TARGET) $(SRCS) $(CFLAGS) $(LIB_PATHS) $(LIBS)

clean:
	rm -f $(TARGET)

