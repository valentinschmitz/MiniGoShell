BINARY_NAME=MiniGoShell

all: build

build:
	go build -o $(BINARY_NAME) .

run: build
	./$(BINARY_NAME)

leaks: build
	leaks -atExit -- ./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
