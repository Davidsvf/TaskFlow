# Modelo de dados — TaskFlow API

- **Estado:** proposta conceptual; ainda não é o schema SQL definitivo.

## 1. Entidades

### users

| Campo | Tipo proposto | Restrições |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(100) | NOT NULL |
| email | VARCHAR(255) | NOT NULL, UNIQUE |
| password_hash | TEXT | NOT NULL |
| role | VARCHAR(20) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |
is_active BOOLEAN NOT NULL DEFAULT TRUE
deactivated_at TIMESTAMPTZ NULL

Valores de role propostos: `admin`, `manager`, `member`.

### projects

| Campo | Tipo proposto | Restrições |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(150) | NOT NULL |
| description | TEXT | opcional |
| created_by | UUID | FK para users |
| status | VARCHAR(20) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |
archived_at TIMESTAMPTZ NULL

Estados propostos: `active`, `archived`.

### project_members

| Campo | Tipo proposto | Restrições |
|---|---|---|
| project_id | UUID | PK composta, FK |
| user_id | UUID | PK composta, FK |
role 'manager' 'member'
| joined_at | TIMESTAMPTZ | NOT NULL |

Chave primária composta: `(project_id, user_id)`.

### tasks

| Campo | Tipo proposto | Restrições |
|---|---|---|
| id | UUID | PK |
| project_id | UUID | NOT NULL, FK |
| assigned_to | UUID | FK opcional para users |
| title | VARCHAR(200) | NOT NULL |
| description | TEXT | opcional |
| status | VARCHAR(20) | NOT NULL |
| priority | VARCHAR(20) | NOT NULL |
| due_date | TIMESTAMPTZ | opcional |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |
deleted_at TIMESTAMPTZ NULL

Estados propostos: `todo`, `in_progress`, `done`. Prioridades: `low`, `medium`, `high`.

### refresh_tokens

| Campo | Tipo proposto | Restrições |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | NOT NULL, FK |
| token_hash | TEXT | NOT NULL |
| expires_at | TIMESTAMPTZ | NOT NULL |
| revoked_at | TIMESTAMPTZ | opcional |
| created_at | TIMESTAMPTZ | NOT NULL |

Guardar o hash do refresh token, não o token em texto simples.

## 2. Relações

- `users` 1:N `projects` através de `created_by`.
- `projects` 1:N `tasks`.
- `users` N:M `projects` através de `project_members`.
- `users` 1:N `tasks` através de `assigned_to` (atribuição opcional).
- `users` 1:N `refresh_tokens`.

## 3. Integridade referencial

As foreign keys devem impedir referências a registos inexistentes.

A regra “o responsável por uma tarefa tem de ser membro do respetivo projeto” exige uma validação transacional na aplicação e poderá ser reforçada no schema com uma constraint/foreign key composta, após validação do desenho.

As políticas `ON DELETE` ainda não estão fechadas. Não escolher `CASCADE` indiscriminadamente: a eliminação de utilizadores/projetos pode destruir histórico importante.

## 4. Índices a avaliar

- Índice único em `users.email`.
- Índice em `projects.created_by`.
- Índice em `project_members.user_id`.
- Índice em `tasks.project_id`.
- Índice em `tasks.assigned_to`.
- Índices compostos para filtros frequentes de tarefas, a confirmar com as queries reais.

## 5. Decisões pendentes

- UUID gerado pela aplicação ou pela base de dados.
- Política de soft delete para tarefas/utilizadores.
- Política de retenção e revogação de refresh tokens.
- Tipos e constraints finais para estados e prioridades.
- Estratégia de timestamps e atualização de `updated_at`.
- Regras de eliminação e arquivamento.

## 6. Migrations

O schema será criado através de migrations versionadas, com ficheiros `up` e `down`. Alterações ao schema devem ser revistas e versionadas no Git.
