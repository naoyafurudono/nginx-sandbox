.PHONY: start stop reload logs clean

start:
	@echo "Starting nginx and httpbin containers..."
	@docker-compose up -d
	@echo "Services started. nginx is available at http://localhost:8080"

stop:
	@echo "Stopping containers..."
	@docker-compose down

reload:
	@echo "Reloading nginx configuration..."
	@docker-compose exec nginx nginx -s reload
	@echo "nginx configuration reloaded"

logs:
	@docker-compose logs -f

logs-nginx:
	@docker-compose logs -f nginx

logs-httpbin:
	@docker-compose logs -f httpbin

clean:
	@echo "Cleaning up containers and volumes..."
	@docker-compose down -v
	@rm -rf logs/*
	@echo "Cleanup complete"
