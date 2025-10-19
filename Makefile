.PHONY: all start stop

all: start

start:
	@echo "Starting services..."
	@(cd ./public-service && go run main.go &)
	@(cd ./user-service && go run main.go &)
	@(cd ./listing-service && . ./.venv/bin/activate && python ./listing_service.py &)
	@echo "Services started in background."
	@echo "Run 'make stop' to stop all services."

stop:
	@echo "Stopping services..."
	@pkill -f "go run main.go" || true
	@pkill -f "python ./listing_service.py" || true
	@echo "Services stopped."
