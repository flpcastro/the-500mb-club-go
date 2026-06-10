BASE_URL ?= http://localhost:8080
RESULTS_DIR ?= stress/results

RATE ?= 200
DURATION ?= 1m
ENDURANCE_DURATION ?= 10m
MAX_RPS ?= 1200
STEP_RPS ?= 200
STEP_DURATION ?= 45s
SPIKE_RPS ?= 1200
VUS ?= 200
MAX_VUS ?= 1500

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make compose-up       Start the local Docker Compose stack"
	@echo "  make compose-down     Stop the local Docker Compose stack"
	@echo "  make health           Check /healthz through the load balancer"
	@echo "  make unit             Run Go unit tests"
	@echo "  make smoke            Run k6 smoke checks"
	@echo "  make steady           Run steady load, default RATE=200 DURATION=1m"
	@echo "  make capacity         Run capacity ramp, default MAX_RPS=1200"
	@echo "  make spike            Run spike test, default SPIKE_RPS=1200"
	@echo "  make endurance        Run endurance test, default RATE=200 DURATION=10m"
	@echo "  make stress           Run smoke, steady, capacity, spike, and endurance"
	@echo "  make stats            Show one-shot Docker container stats"

.PHONY: compose-up
compose-up:
	docker compose up -d

.PHONY: compose-down
compose-down:
	docker compose down

.PHONY: health
health:
	curl -fsS "$(BASE_URL)/healthz"

.PHONY: unit
unit:
	go test ./...

.PHONY: smoke
smoke:
	BASE_URL="$(BASE_URL)" RESULTS_DIR="$(RESULTS_DIR)" ./stress/run.sh smoke

.PHONY: steady
steady:
	BASE_URL="$(BASE_URL)" RESULTS_DIR="$(RESULTS_DIR)" RATE="$(RATE)" DURATION="$(DURATION)" VUS="$(VUS)" MAX_VUS="$(MAX_VUS)" ./stress/run.sh steady

.PHONY: capacity
capacity:
	BASE_URL="$(BASE_URL)" RESULTS_DIR="$(RESULTS_DIR)" MAX_RPS="$(MAX_RPS)" STEP_RPS="$(STEP_RPS)" STEP_DURATION="$(STEP_DURATION)" VUS="$(VUS)" MAX_VUS="$(MAX_VUS)" ./stress/run.sh capacity

.PHONY: spike
spike:
	BASE_URL="$(BASE_URL)" RESULTS_DIR="$(RESULTS_DIR)" SPIKE_RPS="$(SPIKE_RPS)" VUS="$(VUS)" MAX_VUS="$(MAX_VUS)" ./stress/run.sh spike

.PHONY: endurance
endurance:
	BASE_URL="$(BASE_URL)" RESULTS_DIR="$(RESULTS_DIR)" RATE="$(RATE)" DURATION="$(ENDURANCE_DURATION)" VUS="$(VUS)" MAX_VUS="$(MAX_VUS)" ./stress/run.sh endurance

.PHONY: stress
stress: smoke steady capacity spike endurance

.PHONY: stats
stats:
	docker stats --no-stream --format 'table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}'
