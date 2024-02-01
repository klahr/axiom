CC = clang
CFLAGS = -g -o ./bin/axiom

all: src/file.c src/generator.c src/main.c src/module.c src/lexer.c
	$(CC) $(CFLAGS) $^

clean:
	rm -f ./bin/axiom
