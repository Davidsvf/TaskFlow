# ADR 001 — Utilizar um monólito modular

- **Estado:** Aceite como proposta inicial
- **Data:** 2026-12-05

## Contexto

O TaskFlow precisa de um Backend organizado, testável e fácil de manter. É um projeto de aprendizagem com âmbito inicial controlado.

## Decisão

Desenvolver uma única aplicação Go, organizada por módulos e camadas (handlers, services, repositories e domínio/modelos).

## Alternativas consideradas

- **Monólito simples sem separação clara:** mais rápido no início, mas tende a misturar responsabilidades.
- **Microserviços:** introduzem comunicação distribuída, deployment e observabilidade adicionais, desnecessários para o âmbito atual.
- **Monólito modular:** permite separar responsabilidades sem introduzir a complexidade de vários serviços.

## Consequências positivas

- Menor complexidade operacional.
- Separação clara de responsabilidades.
- Mais simples de executar e testar localmente.
- Possibilidade de evoluir módulos de forma organizada.

## Consequências negativas

- Os módulos continuam a ser entregues como uma única aplicação.
- A equipa tem de respeitar as fronteiras internas para evitar acoplamento excessivo.

## Revisão

Reavaliar apenas se surgirem necessidades concretas que justifiquem separar componentes.
