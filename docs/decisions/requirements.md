# Requisitos — TaskFlow API

- **Estado:** proposta inicial
- **Versão:** 0.1
- **Última atualização:** 2026-12-05

## 1. Objetivo

Disponibilizar uma API REST para centralizar a gestão de projetos e tarefas de uma equipa.

## 2. Perfis de utilizador

| Perfil | Responsabilidade prevista |
|---|---|
| Admin | Administração global e gestão de utilizadores |
| Manager | Criação e gestão dos projetos sob a sua responsabilidade |
| Member | Consulta dos projetos a que pertence e trabalho nas tarefas |

As permissões exatas por operação serão detalhadas antes da implementação da autorização.

## 3. Requisitos funcionais

### RF01 — Utilizadores e autenticação

- **RF01.1** — Permitir iniciar sessão.
- **RF01.2** — Permitir terminar sessão e revogar a sessão/token de renovação.
- **RF01.3** — Permitir consultar o perfil do utilizador autenticado.
- **RF01.4** — Permitir ao administrador criar utilizadores.
- **RF01.5** — Permitir ao utilizador atualizar os dados permitidos do seu perfil.
- **RF01.6** — Permitir renovar a sessão através de refresh token.

### RF02 — Projetos

- **RF02.1** — Criar projetos.
- **RF02.2** — Listar projetos acessíveis ao utilizador.
- **RF02.3** — Consultar um projeto específico.
- **RF02.4** — Atualizar os dados de um projeto, mediante autorização.
- **RF02.5** — Arquivar projetos.
- **RF02.6** — Adicionar membros a projetos, mediante autorização.

### RF03 — Tarefas

- **RF03.1** — Criar tarefas associadas a um projeto.
- **RF03.2** — Listar tarefas que o utilizador tem autorização para consultar.
- **RF03.3** — Consultar uma tarefa específica.
- **RF03.4** — Atualizar os campos permitidos de uma tarefa.
- **RF03.5** — Eliminar tarefas, mediante autorização.
- **RF03.6** — Atribuir uma tarefa a um utilizador elegível.
- **RF03.7** — Alterar o estado de uma tarefa.
- **RF03.8** — Definir prioridade e data limite.

### RF04 — Pesquisa e organização

- **RF04.1** — Filtrar tarefas por estado.
- **RF04.2** — Filtrar tarefas por prioridade.
- **RF04.3** — Filtrar tarefas por responsável.
- **RF04.4** — Pesquisar tarefas por título.
- **RF04.5** — Paginar resultados.

## 4. Requisitos não funcionais

- **RNF01 — Segurança:** passwords armazenadas apenas como hashes adequados para passwords; nunca em texto simples.
- **RNF02 — Autorização:** operações protegidas devem validar identidade e permissões no servidor.
- **RNF03 — Integridade:** relações e restrições importantes devem ser garantidas também pela base de dados.
- **RNF04 — Manutenção:** separar responsabilidades HTTP, negócio e persistência.
- **RNF05 — Testabilidade:** disponibilizar testes unitários e de integração automatizados.
- **RNF06 — Portabilidade:** permitir executar a aplicação e PostgreSQL num ambiente local reproduzível com Docker.
- **RNF07 — Documentação:** documentar instalação, configuração, decisões e contrato HTTP.
- **RNF08 — Observabilidade:** registar eventos relevantes e erros sem expor credenciais ou dados sensíveis.
- **RNF09 — Performance:** evitar listagens ilimitadas e preparar consultas e índices adequados às necessidades reais.

## 5. Fora do âmbito do MVP inicial

- Frontend web ou aplicação móvel.
- Microserviços.
- Redis e cache distribuída.
- Filas de mensagens.
- Notificações por email.
- Anexos de ficheiros.
- Relatórios avançados.

## 6. Critérios de aceitação gerais

- Os endpoints respeitam as permissões definidas.
- Os dados inválidos recebem respostas de erro consistentes.
- As relações entre entidades não permitem referências inexistentes.
- As operações críticas têm testes automatizados.
- Um developer consegue configurar e executar o projeto seguindo o README.

## 7. Pontos por esclarecer

- O registo público de utilizadores estará desativado no MVP? A proposta atual prevê criação pelo Admin. 
- Um Manager pode gerir apenas projetos que criou ou também projetos onde foi promovido?
- Um Member pode alterar qualquer campo da tarefa atribuída ou apenas estado e progresso?
- A eliminação de tarefas será física ou lógica (soft delete)?
- Quais os estados finais e transições permitidas para uma tarefa?

Um Manager não pode gerir projetos de outro Manager, mesmo que seja membro desse projeto.

Um Admin pode gerir todos os projetos.

Um projeto arquivado mantém as tarefas, mas fica em modo de consulta até ser reativado por um Admin.

Um Member só pode alterar o estado das tarefas que lhe estão atribuídas.

Um Member não pode reabrir tarefas concluídas.

Um Manager autorizado ou Admin pode reabrir uma tarefa de done para in_progress.

A desativação de utilizadores e a eliminação de tarefas não apagam fisicamente os registos.
