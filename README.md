# GoTaskHub

![CI](https://github.com/<seu-usuario-ou-org>/gotaskhub/actions/workflows/ci.yml/badge.svg)

GoTaskHub é uma API backend para gerenciamento de tarefas (to-do), escrita em Go, com autenticação JWT, persistência em PostgreSQL, cache em Redis, testes automatizados, arquitetura limpa e documentação Swagger.

## Sumário
- [Funcionalidades](#funcionalidades)
- [Como rodar localmente](#como-rodar-localmente)
- [Rodando com Docker](#rodando-com-docker)
- [Testes e qualidade](#testes-e-qualidade)
- [Endpoints principais](#endpoints-principais)
- [Documentação da API](#documentação-da-api)
- [CI/CD](#cicd)
- [Versionamento e contribuições](#versionamento-e-contribuições)
- [Changelog](#changelog)

## Funcionalidades
- Cadastro e login de usuários (JWT)
- CRUD de tarefas
- Cache de tarefas em Redis
- Documentação Swagger acessível via `/docs`
- Testes automatizados (unitários e integração)
- CI/CD com GitHub Actions
- Docker Compose para ambiente completo
- Clean Architecture, SOLID, RESTful

## Como rodar localmente

Pré-requisitos: Go 1.22+, Docker (opcional para banco/redis)

```bash
git clone https://github.com/<seu-usuario-ou-org>/gotaskhub.git
cd gotaskhub
cp .env.example .env
go mod tidy
# Suba banco e redis (opcional)
docker compose -f docker/docker-compose.yml up -d
# Rode a API
make run
# ou
cd cmd && go run main.go
```

## Rodando com Docker

```bash
cd docker
docker compose up --build
```
- API: http://localhost:8080
- Swagger: http://localhost:8080/docs
- Postgres: localhost:5432 (user: postgres, senha: postgres, db: gotaskhub)
- Redis: localhost:6379

## Testes e qualidade

```bash
make test   # roda todos os testes e mostra cobertura
make lint   # checa formatação e vet
```
- Testes de integração cobrem banco, cache, autenticação e rotas protegidas.
- CI roda testes e lint a cada push/PR.

## Endpoints principais

| Método | Caminho             | Descrição                  | Autenticação |
|--------|---------------------|----------------------------|--------------|
| GET    | /health             | Health check               | Não          |
| POST   | /v1/auth/signup     | Cadastro de usuário        | Não          |
| POST   | /v1/auth/login      | Login, retorna JWT         | Não          |
| GET    | /v1/tasks           | Listar tarefas             | Sim          |
| POST   | /v1/tasks           | Criar tarefa               | Sim          |
| PUT    | /v1/tasks/:id       | Atualizar tarefa           | Sim          |
| DELETE | /v1/tasks/:id       | Excluir tarefa             | Sim          |

**Autenticação:** Envie o header `Authorization: Bearer <token>`

## Documentação da API

- Swagger UI: [http://localhost:8080/docs](http://localhost:8080/docs)
- Gere a doc localmente:
```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/main.go
```

## CI/CD
- Pipeline GitHub Actions: build, testes, lint, containers de banco e redis.
- Badge de status no topo deste README.

## Versionamento e contribuições
- Branches: `main` (produção), `develop` (dev), `feature/*`, `hotfix/*`
- Tags: v1.0.0, v1.1.0, ...
- Veja o [CHANGELOG.md](CHANGELOG.md)
- PRs e issues são bem-vindos!

## Changelog
Veja [CHANGELOG.md](CHANGELOG.md)

## Licença
MIT
