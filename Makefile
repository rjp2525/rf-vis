.PHONY: build run swift clean test test-v test-cover

build:
	go build -o bin/rf-viz ./cmd/rf-viz

run: build
	./bin/rf-viz

swift:
	swiftc swift/wifi_scan.swift -o /tmp/wifi_scan -framework CoreWLAN -framework Foundation
	swiftc swift/ble_scan.swift -o /tmp/ble_scan -framework CoreBluetooth -framework Foundation

test:
	go test ./... -count=1

test-v:
	go test ./... -count=1 -v

test-cover:
	go test ./... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out

clean:
	rm -rf bin/ coverage.out
	rm -f /tmp/wifi_scan /tmp/ble_scan
