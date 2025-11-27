# Stress Test CLI 🚀

Ferramenta CLI em **Go** para realizar testes de carga em serviços web.

## 📦 Instalação e Execução

### Opção 1: Via Docker (Recomendado)

Não requer instalação do Go.

```bash
# 1. Construir a imagem
docker build -t stress-test .

# 2. Executar o teste
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Opção 2: Desenvolvimento Local (Via Makefile)

Se você possui Go e Make instalados, utilize os comandos do `Makefile` para gerenciar o projeto.

```bash
# Compilar o binário (o arquivo será gerado em ./bin/stress-test)
make build

# Executar a ferramenta
./bin/stress-test --url=http://google.com --requests=1000 --concurrency=10
```

> **Dica:** Execute `make help` para ver outros comandos disponíveis (como `build-prod` ou `clean`).

## ⚙️ Parâmetros

A aplicação aceita as seguintes flags obrigatórias:

| Flag | Descrição |
| :--- | :--- |
| `--url` | URL do serviço a ser testado. |
| `--requests` | Número total de requisições a serem realizadas. |
| `--concurrency` | Número de chamadas simultâneas. |

## 📊 Relatório Final

Após a execução, o sistema exibe um relatório contendo:

* Tempo total gasto na execução.
* Total de requests realizados.
* Quantidade de requests com sucesso (HTTP 200).
* Distribuição de todos os códigos de status HTTP.