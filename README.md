# API de Horta Comunitária

API REST em Go para cadastrar e administrar canteiros de uma horta comunitária. O banco de dados é PostgreSQL e o acesso protegido por API key.

## Modelo de dados

### Canteiro

| Campo | Tipo | Validação |
|---|---|---|
| `id` | inteiro | gerado pelo servidor |
| `nome` | texto | obrigatório, de 2 a 100 caracteres |
| `area_m2` | número | maior que 0 e no máximo 10000 |
| `tipo_solo` | texto | `argiloso`, `arenoso`, `humoso` ou `misto` |
| `responsavel` | texto | obrigatório, de 2 a 100 caracteres |
| `data_criacao` | data | formato `AAAA-MM-DD`, não pode ser futura |

Exemplo:

```json
{
  "nome": "Canteiro de ervas",
  "area_m2": 12.5,
  "tipo_solo": "humoso",
  "responsavel": "Ana Silva",
  "data_criacao": "2026-12-01"
}
```

## Pré-requisitos

- Go 1.22 ou superior
- PostgreSQL
- Uma conta de usuário PostgreSQL própria para a aplicação (não use `postgres`)

## Executar do zero

Crie o banco e o usuário. Ajuste usuário e senha conforme sua instalação:

```sql
CREATE USER horta_app;
CREATE DATABASE horta OWNER horta_app;
\password horta_app
```

Aplique o schema como usuário da aplicação:

```bash
psql -U horta_app -d horta -f schema.sql
```

Defina as variáveis de ambiente no terminal:

```bash
export DATABASE_URL='postgres://horta_app:SUA_SENHA_LOCAL@localhost:5432/horta?sslmode=disable'
export PORT=8080
```

Baixe as dependências, gere uma chave e inicie o servidor:

```bash
go mod tidy
go run ./cmd/generate-key
# Copie a chave exibida uma única vez

go run ./cmd
```

A chave é enviada no cabeçalho `X-API-Key`. O banco guarda somente o hash SHA-256 da chave. O mesmo arquivo `.env.example` contém apenas placeholders; não contém segredo real.

## Endpoints

| Método | Rota | Autenticação | Sucesso | Erros |
|---|---|---|---|---|
| GET | `/health` | não | 200 | - |
| GET | `/canteiros` | `X-API-Key` | 200 | 401, 500 |
| POST | `/canteiros` | `X-API-Key` | 201, cabeçalho `Location` | 400, 401, 500 |
| GET | `/canteiros/{id}` | `X-API-Key` | 200 | 400, 401, 404, 500 |
| PUT | `/canteiros/{id}` | `X-API-Key` | 200 | 400, 401, 404, 500 |
| DELETE | `/canteiros/{id}` | `X-API-Key` | 204 | 400, 401, 404, 500 |

Corpo usado em POST e PUT:

```json
{
  "nome": "Canteiro de hortaliças",
  "area_m2": 20,
  "tipo_solo": "misto",
  "responsavel": "João Souza",
  "data_criacao": "2026-11-30"
}
```

Respostas de erro têm o formato:

```json
{"erro":"mensagem clara"}
```

Falhas internas não mostram detalhes da conexão ou do banco.

## Testes HTTP

Abra `requests.http` no VS Code com a extensão REST Client. Substitua `@apiKey` pela chave gerada pelo comando `go run ./cmd/generate-key`; não faça commit da chave real. Cada teste contém o status esperado no título.

## Organização

- `cmd/main.go`: inicialização enxuta da aplicação
- `cmd/generate-key`: geração de chave e armazenamento somente do hash
- `internal/config`: leitura de variáveis de ambiente
- `internal/database`: abertura da conexão PostgreSQL
- `internal/model`: entidades e validações
- `internal/repository`: interfaces e DAOs com SQL parametrizado
- `internal/handler`: handlers HTTP sem SQL
- `internal/security`: middleware de API key

## Verificação

```bash
gofmt -w cmd internal
go vet ./...
go test ./...
```
