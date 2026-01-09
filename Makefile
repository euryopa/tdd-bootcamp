.PHONY: test test-v test-coverage fmt clean

test:
	go test ./...

test-v:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

fmt:
	go fmt ./...

clean:
	rm -f coverage.out coverage.html
