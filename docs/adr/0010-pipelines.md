# 0010 — Um Makefile, vários orquestradores de CI

**Status:** aceita · dezembro de 2026

## Contexto

O projeto tem definições para GitHub Actions, GitLab CI, Jenkins e Azure Pipelines. Cada um tem um papel,
e o risco é a lógica de build se espalhar e divergir entre eles.

## Decisão

Toda a lógica de build, teste e validação fica no `Makefile` e em `scripts/`. Os pipelines só escolhem
quando rodar cada alvo e com que credenciais.

| Orquestrador | Papel |
|---|---|
| GitHub Actions | CI pública do repositório: tudo o que dá para rodar sem nuvem (testes, lint, Ansible no runner, e2e no Compose e no kind) |
| GitLab CI | esteira da aplicação: imagens, e2e, publicação no ACR e entrega via commit de tag |
| Jenkins | infraestrutura da VM de operação: validações, Ansible com aprovação e e2e noturno, rodando dentro da VNet |
| Azure Pipelines | Terraform da Azure com identidade federada e aprovação por environment |

## Consequências

- O que passa no GitHub Actions passa nos outros, porque são os mesmos alvos. As definições de GitLab,
  Jenkins e Azure Pipelines estão escritas e revisadas, mas só o GitHub Actions roda de verdade neste
  repositório.
- Rodar localmente é igual a rodar no CI: `make test`, `make lint-infra`, `make up e2e`.
