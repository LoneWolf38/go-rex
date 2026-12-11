.PHONY: test-all test test-race

test-all: test test-race

test:
	go test -count=1 ./...

test-race:
	go test -race -count=1 ./...
