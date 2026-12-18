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

.PHONY: ci
ci: ## Run every check that needs no agent: make ci [BASE=main] [ONLY=a,b]
	@./scripts/ci.sh

.PHONY: commit-check
commit-check: ## Check one commit message: make commit-check MSG=<file>
	@test -n "$(MSG)" || { echo "usage: make commit-check MSG=<file>" >&2; exit 2; }
	@go run ./cmd/changelog check-message "$(MSG)"
	@python3 -B .agents/skills/clear-writing/scripts/check.py "$(MSG)"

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

.PHONY: security
security: ## Scan skills with SkillSpector and its LLM stage: make security [skills/<name>] [AT=<tag>]
	@go run ./cmd/measure security $(if $(AT),-at $(AT)) $(filter-out $@,$(MAKECMDGOALS))
	@$(MAKE) --no-print-directory versions >/dev/null

.PHONY: security-accept
security-accept: ## Accept a safe security finding: make security-accept skills/<name> FINDING=<rule>:<file> REASON="<why>" [LLM=1]
	@test -n "$(FINDING)" -a -n "$(REASON)" || { echo 'usage: make security-accept skills/<name> FINDING=<rule>:<file> REASON="<why>" [LLM=1]' >&2; exit 2; }
	@./scripts/security-accept.sh $(if $(LLM),--llm) $(filter-out $@,$(MAKECMDGOALS)) "$(FINDING)" "$(REASON)"

# Phony, so go build always runs and an old binary is never used.
.PHONY: bin/kobo
bin/kobo:
	@go build -o bin/kobo ./cmd/kobo/
