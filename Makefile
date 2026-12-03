.PHONY: up deploy all down status backend frontend test

up:
	./network/network.sh up

deploy:
	./network/network.sh deploy

all:
	./network/network.sh all

down:
	./network/network.sh down

status:
	./network/network.sh status

backend:
	cd backend && GOTOOLCHAIN=local go build -o ../bin/relic-server . && cd .. && ./bin/relic-server

frontend:
	cd frontend && npm run dev

test:
	./scripts/e2e_test.sh
