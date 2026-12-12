# Contrato inicial da API — TaskFlow

- **Prefixo:** `/api/v1`
- **Formato:** JSON
- **Estado:** proposta; permissões e schemas detalhados serão fechados antes da implementação.

## 1. Convenções

- Usar os métodos HTTP de acordo com a operação.
- Utilizar UUID nos identificadores públicos.
- Validar query parameters, path parameters e body.
- Não devolver hashes de passwords ou tokens internos.
- Endpoints protegidos exigem autenticação.
- Aplicar paginação nas listagens.
- Manter respostas de erro consistentes.

## 2. Endpoints previstos

### Autenticação

| Método | Caminho | Descrição | Autenticação |
|---|---|---|---|
| POST | `/auth/login` | Iniciar sessão | Não |
| POST | `/auth/refresh` | Renovar tokens | Refresh token |
| POST | `/auth/logout` | Terminar sessão/revogar refresh token | Sim |

### Utilizadores

| Método | Caminho | Descrição | Autorização prevista |
|---|---|---|---|
| POST | `/users` | Criar utilizador | Admin |
| GET | `/users/me` | Consultar perfil | Autenticado |
| PATCH | `/users/me` | Atualizar perfil | Autenticado |
| GET | `/users` | Listar utilizadores | Admin |

### Projetos

| Método | Caminho | Descrição | Autorização prevista |
|---|---|---|---|
| POST | `/projects` | Criar projeto | Admin/Manager autorizado |
| GET | `/projects` | Listar projetos acessíveis | Autenticado |
| GET | `/projects/:id` | Consultar projeto | Membro/autorizado |
| PATCH | `/projects/:id` | Atualizar projeto | Manager autorizado/Admin |
| POST | `/projects/:id/archive` | Arquivar projeto | Manager autorizado/Admin |
| POST | `/projects/:id/members` | Adicionar membro | Manager autorizado/Admin |

### Tarefas

| Método | Caminho | Descrição | Autorização prevista |
|---|---|---|---|
| POST | `/tasks` | Criar tarefa | Membro com permissão |
| GET | `/tasks` | Listar tarefas acessíveis | Autenticado |
| GET | `/tasks/:id` | Consultar tarefa | Membro/autorizado |
| PATCH | `/tasks/:id` | Atualizar tarefa | Conforme política |
| DELETE | `/tasks/:id` | Eliminar tarefa | Conforme política |

## 3. Filtros e paginação

Exemplo:

```http
GET /api/v1/tasks?status=in_progress&priority=high&page=1&limit=20
```

Parâmetros previstos:

- `status`
- `priority`
- `assignee_id`
- `project_id`
- `search`
- `page`
- `limit`

Os valores permitidos, limites e ordenação serão definidos durante a implementação.

## 4. Códigos HTTP previstos

| Código | Utilização |
|---|---|
| 200 | Pedido concluído |
| 201 | Recurso criado |
| 204 | Operação concluída sem corpo |
| 400 | Pedido malformado ou parâmetros inválidos |
| 401 | Não autenticado |
| 403 | Sem autorização |
| 404 | Recurso não encontrado |
| 409 | Conflito, por exemplo email duplicado |
| 422 | Dados válidos em formato, mas incompatíveis com regras de negócio |
| 500 | Erro interno inesperado |

## 5. Formato de erro proposto

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The provided data is invalid",
    "details": {
      "email": "Invalid email format"
    }
  }
}
```

## 6. Exemplo de criação de tarefa

Pedido ilustrativo:

```http
POST /api/v1/tasks
Content-Type: application/json
Authorization: Bearer <access-token>
```

```json
{
  "title": "Implementar sistema de login",
  "description": "Criar autenticação",
  "priority": "high",
  "project_id": "uuid-do-projeto"
}
```

Resposta ilustrativa: `201 Created`.

```json
{
  "data": {
    "id": "uuid-da-tarefa",
    "title": "Implementar sistema de login",
    "status": "todo",
    "priority": "high"
  }
}
```

Os schemas completos de request/response e a especificação OpenAPI serão produzidos quando os contratos estiverem estabilizados.
