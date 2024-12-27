LIB_NAME = libax_math.so

CC = gcc
CFLAGS = -fPIC -shared -g
LIBS = -lm

SRCS = $(wildcard *.c)

$(LIB_NAME): $(SRCS)
	$(CC) $(CFLAGS) -o $(LIB_NAME) $(SRCS) $(LIBS)

clean:
	rm -f $(LIB_NAME)

