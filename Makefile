.PHONY: build run test bdd-test clean generate

# Build the application
build:
	go build -o bin/user-service main.go

# Run the application
run:
	go run main.go -f etc/user-api.yaml

# Generate go-zero code from API definition
generate:
	goctl api go -api api/user.api -dir .


# Install goctl (go-zero CLI tool)
install-goctl:
	@echo "Installing goctl..."
	go install github.com/zeromicro/go-zero/tools/goctl@latest
	@echo "goctl installed at: $(GOCTL)"
	@echo "Verifying goctl installation..."
	$(GOCTL) --version
	@echo ""
	@echo "If 'goctl --version' doesn't work in your terminal, add this to your shell profile:"
	@echo "export PATH=\$$PATH:$(GOBIN)"

# Install godog CLI
install-godog:
	@echo "Installing godog CLI..."
	go install github.com/cucumber/godog/cmd/godog@latest
	@echo "godog installed successfully"

# Run unit tests
test:
	go test ./...

# Run BDD tests
bdd-test:
	cd test/bdd && go test -v

# Run BDD tests with specific tags
bdd-test-tag:
	cd test/bdd && go test -v -godog.tags="@user"

# Run BDD tests via direct godog command (alternative approach)
bdd-godog: start-test-service
	@echo "Running BDD tests with godog command..."
	godog run features/ || true
	@$(MAKE) stop-test-service

# Run BDD tests with godog and custom format
bdd-godog-pretty: start-test-service
	@echo "Running BDD tests with pretty format..."
	godog run --format=pretty features/ || true
	@$(MAKE) stop-test-service

# Run BDD tests with godog and JUnit output
bdd-godog-junit: start-test-service
	@echo "Running BDD tests with JUnit format..."
	godog run --format=junit --output=test-results.xml features/ || true
	@$(MAKE) stop-test-service

# Clean build artifacts
clean:
	rm -rf bin/

# Install dependencies
deps:
	go mod download
	go mod tidy

# Start the service in background for testing
start-service:
	nohup go run main.go -f etc/user-api.yaml > service.log 2>&1 &

# Stop the background service
stop-service:
	pkill -f "go run main.go"

# Run integration tests against running service
integration-test:
	curl -X POST http://localhost:8888/api/users \
		-H "Content-Type: application/json" \
		-d '{"name":"Test User","email":"test@example.com","age":25}'

# Setup project structure
setup:
	mkdir -p bin features test/bdd internal/{config,svc,logic,handler,types} etc api

