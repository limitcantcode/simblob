BUILD_DIR := build
BINARY := $(BUILD_DIR)/simblob

.PHONY: build clean

build:
	mkdir -p $(BUILD_DIR)
	CGO_ENABLED=1 go build -o $(BINARY) .

clean:
	rm -rf $(BUILD_DIR)
