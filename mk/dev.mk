.PHONY: check
check:
	@./scripts/check-prereqs.sh

.PHONY: test
test:
	@go test ./...

.PHONY: dev
dev: versions
	@lsof -ti:8080 | xargs kill 2>/dev/null || true
	@$(shell go env GOPATH)/bin/air

.PHONY: hooks
hooks: ## Turn on the git hooks in scripts/githook
	@git config core.hooksPath scripts/githook
	@echo "Git hooks on: scripts/githook"

.PHONY: versions
versions:
	@go run ./cmd/generate-versions/ --local

.PHONY: push
push: ## Push the branch and any tags that were not pushed, after asking
	@./scripts/push.sh $(if $(YES),--yes)

.PHONY: published
published: ## Check that artifact tags are pushed and on the site
	@./scripts/check-published.sh

.PHONY: badges
badges: ## Update README badges with current counts
	@./scripts/update-readme-badges.sh

.PHONY: stats
stats: ## Fetch analytics data to .local/stats/
	@go run ./cmd/stats-fetch/
	@open http://localhost:8080/stats/

.PHONY: eval-local
eval-local: bin/kobo ## Run local skill evals: make eval-local skills/<name> MODEL=<model>
	@./bin/kobo eval $(if $(MODEL),--model $(MODEL)) $(filter-out $@,$(MAKECMDGOALS))

.PHONY: quality
quality: ## Record a review score: make quality skills/<name> SCORE=<n> [AT=<tag>]
	@go run ./cmd/measure quality $(if $(AT),-at $(AT)) $(filter-out $@,$(MAKECMDGOALS)) $(SCORE)

.PHONY: tokens
tokens: ## Count skill tokens with claude -p: make tokens [skills/<name>] [AT=<tag>]
	@go run ./cmd/measure tokens $(if $(AT),-at $(AT)) $(filter-out $@,$(MAKECMDGOALS))

# Phony, so go build always runs and an old binary is never used.
.PHONY: bin/openkata-eval
bin/openkata-eval:
	@go build -o bin/openkata-eval ./cmd/openkata-eval/

.PHONY: bin/kobo
bin/kobo:
	@go build -o bin/kobo ./cmd/kobo/
