SERVICE ?= post-service
DIR     := services/$(SERVICE)
COMPOSE := docker compose -f $(DIR)/docker-compose.yml
SKILLS  := .claude/skills

.PHONY: up down logs check validate api-test

up: ## Build and start the service, its database and its mocks
	$(COMPOSE) up --build --detach --wait $(SERVICE)
	@echo "post-service:      http://localhost:8081"
	@echo "mocks (Microcks):  http://localhost:8585"

down: ## Stop everything and delete the demo data
	$(COMPOSE) down --volumes

logs: ## Show the service logs
	$(COMPOSE) logs --tail 100 $(SERVICE)

check: ## Check formatting, vet and build
	@test -z "$$(gofmt -l services)" || (gofmt -l services; exit 1)
	go vet ./...
	go build ./...

validate: ## Check the test basis, the approved cases and the tests against each other
	uv run $(SKILLS)/api-test-basis/scripts/validate.py $(DIR)
	uv run $(SKILLS)/api-test-design/scripts/validate.py $(DIR) --approved
	uv run $(SKILLS)/api-test-automate/scripts/validate.py $(DIR)

api-test: ## Run the API tests and write test/report.html
	uv run $(SKILLS)/api-test-report/scripts/report.py $(DIR)
