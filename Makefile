SHELL := /bin/sh


.PHONY: tidy run-server run-sim build all


tidy:
go mod tidy


run-server:
go run ./cmd/server


run-sim:
go run ./cmd/simulator -n 1000 -url http://localhost:8080/submit


build:
go build -o bin/server ./cmd/server
go build -o bin/simulator ./cmd/simulator


all: tidy build