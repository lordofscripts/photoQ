GO=go
GOFLAGS = -v
BIN_OUT=$(GOBIN)/photoQ
MAIN=cmd/photoQ/*.go

.PHONY: clean build

build:
	$(GO) build -tags logx $(GOFLAGS) -o ${BIN_OUT} ${MAIN}

release:
	$(GO) build $(GOFLAGS) -o ${BIN_OUT} ${MAIN}

clean:
	go clean

#photoQ: cmd/photoQ/main.go
#	go build -o ./photoQ cmd/photoQ/main.go

run:
	go run -race  $MAIN

lint: 
	@gofmt -l . | grep ".*\.go"

test:
	go test tests/*test.go	