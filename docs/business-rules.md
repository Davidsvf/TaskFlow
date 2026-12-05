# Regras de negócio — TaskFlow API

- **Estado:** proposta inicial
- **Versão:** 0.1

As regras abaixo descrevem comportamentos que o sistema deve garantir. As regras assinaladas como **por validar** precisam de decisão antes da implementação.

| ID | Regra | Estado |
|---|---|---|
| RN01 | Cada utilizador tem um endereço de email único. | Proposta |
| RN02 | Cada projeto tem um criador. | Proposta |
| RN03 | Apenas utilizadores com acesso ao projeto podem consultar os seus dados e tarefas. | Proposta |
| RN04 | Cada tarefa pertence obrigatoriamente a um projeto existente. | Proposta |
| RN05 | Uma tarefa pode não ter responsável atribuído. | Proposta |
| RN06 | Apenas Admin ou Manager autorizado pode criar projetos. | Por validar: âmbito do Manager |
| RN07 | Um utilizador só pode ser atribuído a uma tarefa se for membro do projeto. | Proposta |
| RN08 | Um projeto arquivado não aceita novas tarefas nem novos membros. | Proposta |
| RN09 | Um projeto arquivado continua consultável por utilizadores autorizados. | Proposta |
| RN10 | Um refresh token revogado ou expirado não pode renovar uma sessão. | Proposta |
| RN11 | Uma tarefa deve ter um título não vazio. | Proposta |
| RN12 | O estado e a prioridade de uma tarefa só podem assumir valores definidos pelo sistema. | Proposta |

## Estados e prioridades propostos

### Estado da tarefa

- `todo`
- `in_progress`
- `done`

### Prioridade

- `low`
- `medium`
- `high`

## Autorização — proposta inicial

- **Admin:** administração global.
- **Manager:** gestão dos projetos para os quais tem permissões de gestão.
- **Member:** consulta dos projetos de que é membro e atualização limitada das tarefas que lhe estão atribuídas.

A matriz exata de permissões será definida antes da implementação dos middlewares e services.

## Transições de estado

A proposta inicial permite:

- `todo` → `in_progress`
- `in_progress` → `done`
- `done` → `in_progress`, apenas quando permitido por um utilizador com autorização adequada.

A regra original sobre reabrir tarefas precisa de ser fechada: definir explicitamente quem pode reabrir uma tarefa e se também é permitido regressar de `done` para `todo`.

## Integridade e concorrência

- A base de dados deve impedir tarefas associadas a projetos inexistentes.
- A atribuição de uma tarefa deve validar a pertença do responsável ao projeto.
- Operações que alterem várias tabelas de forma dependente devem utilizar transações.
- As restrições de unicidade e integridade não devem depender apenas de validações na API.

## Questões para decisão

1. Um Manager pode gerir projetos criados por outros Managers? SIM
2. Um Admin pode consultar e alterar todos os projetos? SIM
3. Quem pode eliminar tarefas? MANAGER E ADMIN
4. O que acontece às tarefas quando um projeto é arquivado? PERMANECEM GUARDADAS
5. Uma tarefa concluída pode ser reaberta por um Member? NÃO
6. A eliminação de utilizadores deve ser bloqueada quando existem tarefas associadas, ou deve existir desativação da conta? DESATIVAÇÃO DA CONTA
