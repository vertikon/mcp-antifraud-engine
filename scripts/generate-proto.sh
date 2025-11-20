#!/bin/bash

# Script to generate Go code from protobuf files
# Requirements:
#   - protoc (Protocol Buffer Compiler)
#   - protoc-gen-go (Go plugin for protoc)
#   - protoc-gen-go-grpc (gRPC plugin for protoc)
#
# Install requirements:
#   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Generating protobuf code...${NC}"

# Check if protoc is installed
if ! command -v protoc &> /dev/null; then
    echo -e "${RED}Error: protoc is not installed${NC}"
    echo "Please install protobuf compiler:"
    echo "  - macOS: brew install protobuf"
    echo "  - Ubuntu/Debian: apt-get install protobuf-compiler"
    echo "  - Manual: https://grpc.io/docs/protoc-installation/"
    exit 1
fi

# Check if protoc-gen-go is installed
if ! command -v protoc-gen-go &> /dev/null; then
    echo -e "${RED}Error: protoc-gen-go is not installed${NC}"
    echo "Install with: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"
    exit 1
fi

# Check if protoc-gen-go-grpc is installed
if ! command -v protoc-gen-go-grpc &> /dev/null; then
    echo -e "${RED}Error: protoc-gen-go-grpc is not installed${NC}"
    echo "Install with: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest"
    exit 1
fi

# Create output directory if it doesn't exist
mkdir -p api/generated/go

# Generate Go code from proto files
echo -e "${YELLOW}Generating mcp.proto...${NC}"
protoc \
    --go_out=api/generated/go \
    --go_opt=paths=source_relative \
    --go-grpc_out=api/generated/go \
    --go-grpc_opt=paths=source_relative \
    --proto_path=api/proto \
    api/proto/mcp.proto

echo -e "${YELLOW}Generating ai.proto...${NC}"
protoc \
    --go_out=api/generated/go \
    --go_opt=paths=source_relative \
    --go-grpc_out=api/generated/go \
    --go-grpc_opt=paths=source_relative \
    --proto_path=api/proto \
    api/proto/ai.proto

echo -e "${YELLOW}Generating template.proto...${NC}"
protoc \
    --go_out=api/generated/go \
    --go_opt=paths=source_relative \
    --go-grpc_out=api/generated/go \
    --go-grpc_opt=paths=source_relative \
    --proto_path=api/proto \
    api/proto/template.proto

echo -e "${YELLOW}Generating monitoring.proto...${NC}"
protoc \
    --go_out=api/generated/go \
    --go_opt=paths=source_relative \
    --go-grpc_out=api/generated/go \
    --go-grpc_opt=paths=source_relative \
    --proto_path=api/proto \
    api/proto/monitoring.proto

echo -e "${GREEN}✓ Protobuf code generation completed successfully!${NC}"
echo ""
echo "Generated files:"
echo "  - api/generated/go/mcp/v1/"
echo "  - api/generated/go/ai/v1/"
echo "  - api/generated/go/template/v1/"
echo "  - api/generated/go/monitoring/v1/"
