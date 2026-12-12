# Arquitetura — TaskFlow API

- **Estado:** proposta inicial
- **Estilo:** monólito modular, organizado por camadas

## 1. Visão geral

O TaskFlow será uma única aplicação Backend em Go, exposta através de uma API REST com Gin. A persistência será assegurada por PostgreSQL.

Não serão introduzidos microserviços nesta fase.

## 2. Fluxo de um pedido

```text
Cliente HTTP
    |
    v
Gin Router
    |
    v
Middleware (quando aplicável)
    |
    v
Handler
    |
    v
Service
    |
    v
Repository
    |
    v
PostgreSQL
```

### Responsabilidades

- **Router:** associa métodos e caminhos HTTP aos handlers.
- **Middleware:** trata preocupações transversais, como autenticação, logging e recuperação de panics.
- **Handler:** interpreta o pedido HTTP, valida o formato de entrada e constrói a resposta.
- **Service:** implementa regras de negócio e coordena operações.
- **Repository:** encapsula consultas e operações de persistência.
- **Config:** carrega e valida configuração da aplicação.
- **Model/Domain:** representa os conceitos e tipos usados pelo domínio.

## 3. Estrutura de pastas prevista

```text
taskflow-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── middleware/
│   ├── service/
│   ├── repository/
│   ├── model/
│   └── routes/
├── migrations/
├── docs/
├── tests/
│   ├── integration/
│   └── e2e/
├── .github/
│   └── workflows/
├── Dockerfile
├── compose.yaml
├── Makefile
├── .env.example
├── .gitignore
├── go.mod
└── go.sum
```

Esta é uma estrutura de referência, não uma obrigação de criar todas as pastas imediatamente. A estrutura será ajustada à medida que o código e os módulos existirem.

## 4. Dependências e tecnologias previstas

- Go — linguagem.
- Gin — servidor HTTP e routing.
- PostgreSQL — base de dados relacional.
- pgx — driver e toolkit PostgreSQL.
- golang-migrate — migrations.
- bcrypt — hashing de passwords.
- Biblioteca JWT — emissão e validação de access tokens, após avaliação.
- Testify — apenas se acrescentar valor face ao package `testing` nativo.
- OpenAPI/Swagger — contrato e documentação da API.
- Docker Compose — ambiente local.

As versões serão escolhidas e fixadas no início da implementação.

## 5. Configuração e segredos

- Configuração por variáveis de ambiente.
- `.env.example` contém apenas nomes e valores de exemplo não secretos.
- `.env` real não deve ser versionado.
- A aplicação deve validar configuração obrigatória no arranque.
- Tokens, passwords e credenciais não devem aparecer nos logs.

## 6. Tratamento de erros

A camada de domínio/serviço não deve depender de detalhes de resposta HTTP. Os handlers traduzem resultados e erros da aplicação para códigos e respostas HTTP consistentes.

Erros inesperados devem produzir uma resposta genérica ao cliente e informação técnica adequada nos logs, sem revelar detalhes internos.

## 7. Testes

- Unitários: testar regras de negócio e funções isoladas.
- Integração: testar repositories e comportamento com PostgreSQL real de teste.
- HTTP/handler: testar pedidos e respostas.
- End-to-end: validar fluxos completos selecionados.

## 8. Observabilidade

Na primeira versão serão introduzidos logs estruturados e um endpoint de health check. Métricas e tracing distribuído ficam fora do MVP.

## 9. Decisões pendentes

- Política de autorização detalhada.
- Estratégia final de access/refresh tokens.
- Política de eliminação de tarefas e utilizadores.
- Limites máximos de paginação.
- Política de CORS e origens permitidas quando existir frontend.
