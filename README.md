# TaskFlow API

API REST modular em **Go** construída segundo princípios de *Clean Architecture* para gestão de utilizadores, projetos, membros e tarefas com autenticação JWT e controlo de acessos (RBAC).

---

## Tech Stack

- **Linguagem:** Go
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Base de Dados:** PostgreSQL com [pgx/v5](https://github.com/jackc/pgx) (`pgxpool`)
- **Autenticação:** JWT (`golang-jwt/jwt/v5`) com *refresh token rotation* e hashing em base de dados
- **Segurança:** `bcrypt` para passwords e RBAC (`admin`, `manager`, `member`)
- **Identificadores:** UUID (`google/uuid`)

---

## Arquitetura do Projeto

```text
TaskFlow/
├── cmd/
│   └── api/
│       └── main.go              # Entrypoint, DI, config e graceful shutdown
├── internal/
│   ├── handler/                 # Camada HTTP (parse, validação, mapeamento de erros)
│   ├── middleware/              # Auth JWT, guards RBAC e recovery de pânicos
│   ├── model/                   # Entidades de domínio e enums (UserRole, ProjectStatus, etc.)
│   ├── repository/              # Persistência PostgreSQL (pgxpool)
│   ├── routes/                  # Registo de rotas e grupos no Gin
│   └── service/                 # Regras de negócio e validação de permissões
├── migrations/                  # Scripts SQL de esquema da base de dados
└── tests/
    ├── helpers_test.go          # Utilitários HTTP para testes
    ├── router_smoke_test.go     # Smoke tests sem base de dados
    ├── integration/             # Testes com PostgreSQL real + httptest.Server
    └── e2e/                     # Testes ponta a ponta contra o servidor em execução

---

## Endpoints

Todas as rotas da API usam o prefixo `/api/v1` (exceto `/health`).

### Público & Autenticação
| Método | Rota | Auth | Permissão | Descrição |
| :--- | :--- | :---: | :--- | :--- |
| `GET` | `/health` | Não | — | Healthcheck da API |
| `POST` | `/api/v1/auth/register` | Não | — | Registo de novo utilizador |
| `POST` | `/api/v1/auth/login` | Não | — | Login e emissão de `access_token` + `refresh_token` |
| `POST` | `/api/v1/auth/refresh` | Não | — | Rotação de *refresh token* |
| `POST` | `/api/v1/auth/logout` | Não | — | Revogação do *refresh token* |

### Utilizadores
| Método | Rota | Auth | Permissão | Descrição |
| :--- | :--- | :---: | :--- | :--- |
| `GET` | `/api/v1/users` | Sim | `admin`, `manager` | Listar utilizadores ativos |
| `GET` | `/api/v1/users/:id` | Sim | Autenticado | Obter utilizador por ID |
| `PUT` | `/api/v1/users/:id` | Sim | Próprio / `admin` | Atualizar dados do utilizador |
| `DELETE` | `/api/v1/users/:id` | Sim | `admin` | Desativar utilizador |
| `GET` | `/api/v1/users/:id/projects` | Sim | Autenticado | Listar projetos de um membro |
| `GET` | `/api/v1/users/:id/tasks` | Sim | Autenticado | Listar tarefas atribuídas a um utilizador |

### Projetos
| Método | Rota | Auth | Permissão | Descrição |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/v1/projects` | Sim | Autenticado | Criar projeto (criador entra como `manager`) |
| `GET` | `/api/v1/projects/by-status?status=active\|archived` | Sim | Autenticado | Listar projetos por estado |
| `GET` | `/api/v1/projects/owner/:ownerId` | Sim | Autenticado | Listar projetos por proprietário |
| `GET` | `/api/v1/projects/:id` | Sim | Membro / `admin` | Obter detalhes do projeto |
| `PUT` | `/api/v1/projects/:id` | Sim | Gestor do projeto / `admin` | Atualizar projeto |
| `POST` | `/api/v1/projects/:id/archive` | Sim | Gestor do projeto / `admin` | Arquivar projeto |
| `POST` | `/api/v1/projects/:id/activate` | Sim | Gestor do projeto / `admin` | Reativar projeto |

### Membros de Projeto
| Método | Rota | Auth | Permissão | Descrição |
| :--- | :--- | :---: | :--- | :--- |
| `GET` | `/api/v1/projects/:id/members` | Sim | Membro / `admin` | Listar membros do projeto |
| `POST` | `/api/v1/projects/:id/members` | Sim | Gestor do projeto / `admin` | Adicionar membro ao projeto |
| `PATCH` | `/api/v1/projects/:id/members/:userId/role` | Sim | Gestor do projeto / `admin` | Atualizar papel do membro no projeto |
| `DELETE` | `/api/v1/projects/:id/members/:userId` | Sim | Gestor do projeto / `admin` | Remover membro do projeto |

### Tarefas
| Método | Rota | Auth | Permissão | Descrição |
| :--- | :--- | :---: | :--- | :--- |
| `GET` | `/api/v1/projects/:id/tasks` | Sim | Membro / `admin` | Listar tarefas do projeto (filtros: `assigned_to`, `status`, `priority`) |
| `POST` | `/api/v1/projects/:id/tasks` | Sim | Membro / `admin` | Criar tarefa no projeto |
| `GET` | `/api/v1/tasks/:taskId` | Sim | Membro / `admin` | Obter tarefa por ID |
| `PUT` | `/api/v1/tasks/:taskId` | Sim | Membro / `admin` | Atualizar tarefa |
| `DELETE` | `/api/v1/tasks/:taskId` | Sim | Gestor do projeto / `admin` | Remover tarefa (*soft delete*) |