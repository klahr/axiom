LIB_NAME = libax_std.so

CC = gcc
CFLAGS = -fPIC -shared -g

SRCS = $(wildcard *.c)

$(LIB_NAME): $(SRCS)
	$(CC) $(CFLAGS) -o $(LIB_NAME) $(SRCS)

clean:
	rm -f $(LIB_NAME)

