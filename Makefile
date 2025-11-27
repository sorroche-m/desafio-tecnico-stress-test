BINARY_NAME=stress-test
CMD_PATH=.
BUILD_DIR=./bin

.PHONY: all
all: build

.PHONY: build
build:
	@echo "Compilando $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)/main.go
	@echo "✓ Executável criado em $(BUILD_DIR)/$(BINARY_NAME)"

.PHONY: run
run: build
	@echo "Executando $(BINARY_NAME)..."
	$(BUILD_DIR)/$(BINARY_NAME)

.PHONY: clean
clean:
	@echo "Removendo arquivos compilados..."
	rm -rf $(BUILD_DIR)
	@echo "✓ Limpeza concluída"

.PHONY: build-prod
build-prod:
	@echo "Compilando para produção..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)/main.go
	@echo "✓ Build de produção criado em $(BUILD_DIR)/$(BINARY_NAME)"

.PHONY: deps
deps:
	@echo "Instalando dependências..."
	go mod download
	go mod tidy
	@echo "✓ Dependências instaladas"


# Ajuda
.PHONY: help
help:
	@echo "Comandos disponíveis:"
	@echo "  make build       - Compila o executável"
	@echo "  make run         - Compila e executa"
	@echo "  make clean       - Remove arquivos compilados"
	@echo "  make build-prod  - Compila versão otimizada"
	@echo "  make deps        - Instala dependências"
