BINARY := goshelf

.PHONY: all build tidy run demo clean

all: tidy build

tidy:
	go mod tidy

build:
	go build -o $(BINARY) .

run: build
	./$(BINARY)

# Run against the bundled offline mock API.
demo: build
	@go run ./hack/mockapi & \
	MOCK_PID=$$!; \
	sleep 1; \
	GOSHELF_API_BASE=http://localhost:7070 ./$(BINARY) yaml; \
	kill $$MOCK_PID

clean:
	rm -f $(BINARY)
