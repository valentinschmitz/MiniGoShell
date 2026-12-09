BINARY_NAME=MiniGoShell

CONTENTS_FOLDER=contents

all: help

help:
	cat $(CONTENTS_FOLDER)/help

build:
	go build -o $(BINARY_NAME) .

run: build
	./$(BINARY_NAME)

leaks-macos: build
	leaks -atExit -- ./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
