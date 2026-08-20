# Fluxo de desenvolvimento

## Objetivo

Construir primeiro um MVP coerente e executável. O histórico Git será consolidado depois, por responsabilidades técnicas, sem manipular datas e sem assinaturas de ferramentas.

## Estado atual

O repositório possui um checkpoint executável em `main`. Novas responsabilidades são desenvolvidas em branches `feature/{SPEC-ID}-{slug}` e só devem ser integradas depois dos testes proporcionais ao risco.

## Ordem de evolução

```mermaid
flowchart LR
    Foundation[Fundação] --> Inventory[Inventory]
    Inventory --> Billing[Billing]
    Billing --> Docker[Stack Docker]
    Docker --> Integration[Fechamento idempotente]
    Integration --> Web[Angular MVP]
    Web --> Tests[Testes completos]
    Tests --> History[Consolidação do histórico]
    History --> GitFlow[Git Flow]
```

1. estrutura, specs, contratos e ADRs;
2. Inventory completo;
3. Billing completo;
4. Dockerfiles, Compose e migrations;
5. fechamento HTTP idempotente e recuperação por retentativa;
6. Angular organizado por features;
7. testes unitários, integração, concorrência e E2E;
8. observabilidade e documentação de apresentação;
9. consolidação dos commits;
10. ativação do Git Flow.

## Ambiente oficial

Docker Compose é a referência para:

- builds;
- migrations;
- execução dos serviços;
- PostgreSQL;
- testes de integração;
- testes E2E.

Execuções locais servem apenas como feedback rápido. Uma funcionalidade integrada só é considerada validada após passar no ambiente Docker.

## Desenvolvimento orientado por especificação

```mermaid
flowchart LR
    Requirement[Requisito] --> Spec[Spec aprovada]
    Spec --> Contract[Contrato]
    Contract --> Test[Teste]
    Test --> Code[Implementação]
    Code --> Docker[Validação Docker]
    Docker --> Evidence[Evidência]
```

Regras de domínio seguem TDD. Limites e linguagem seguem DDD leve. Mudanças arquiteturais relevantes exigem ADR.

## Critério para consolidar o MVP

- Inventory e Billing compilam;
- migrations sobem em bancos vazios;
- produto e nota podem ser cadastrados;
- fechamento HTTP consome estoque e fecha a nota;
- repetição não duplica o efeito;
- falha do Inventory pode ser recuperada;
- Angular executa o fluxo principal;
- testes unitários e integração passam via Docker.

## Git Flow após o MVP

```mermaid
gitGraph
    commit id: "v0.1.0"
    branch develop
    checkout develop
    branch feature/SPEC-NNN
    checkout feature/SPEC-NNN
    commit id: "feature"
    checkout develop
    merge feature/SPEC-NNN
    branch release/0.2.0
    checkout release/0.2.0
    commit id: "release checks"
    checkout main
    merge release/0.2.0 tag: "v0.2.0"
    checkout develop
    merge release/0.2.0
```

- `main`: versões liberáveis e tags;
- `develop`: integração da próxima versão;
- `feature/{SPEC-ID}-{slug}`: mudanças funcionais;
- `release/{version}`: estabilização sem novas features;
- `hotfix/{version}`: correção originada em `main`.

Features entram em `develop` por squash. Releases e hotfixes preservam merge commit.
