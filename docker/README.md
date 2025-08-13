# Docker para GoTaskHub

## Subindo tudo (API + Postgres + Redis)

```bash
cd docker
# Builda e sobe todos os serviços
docker compose up --build
```

- API: http://localhost:8080
- Swagger: http://localhost:8080/docs
- Postgres: localhost:5432 (user: postgres, senha: postgres, db: gotaskhub)
- Redis: localhost:6379

## Parar tudo
```bash
docker compose down
```
