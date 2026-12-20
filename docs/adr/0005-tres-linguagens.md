# 0005 — Java, Go e Python, cada um onde rende mais

**Status:** aceita · dezembro de 2026

## Contexto

Três componentes com perfis bem diferentes: uma API com regras de negócio e banco relacional, um
consumidor de alto volume que passa a maior parte do tempo esperando rede, e um worker que fala IMAP e
POP3 e interpreta relatórios de entrega (RFC 3464).

## Decisão

- **API em Java 25 com Spring Boot 4.2.** Validação, transações, Flyway, Spring Kafka com DLQ e Micrometer
  prontos. Testes de integração com Testcontainers (PostgreSQL e Kafka reais).
- **Dispatcher em Go 1.26.** Binário estático em imagem distroless (~23 MB), consumo de memória previsível,
  concorrência simples com vários leitores (goroutines) no mesmo consumer group. `net/smtp` da biblioteca padrão.
- **mailbox-worker em Python 3.13.** `imaplib`, `poplib` e `email` da biblioteca padrão leem DSNs sem
  dependência externa; é também o código que mais muda (heurísticas de bounce).

## Consequências

- O contrato entre os serviços precisa estar escrito ([eventos.md](../eventos.md)) e testado dos dois lados.
- Três toolchains no CI. O `Makefile` esconde isso: `make test` roda as três suítes.
- Logs nos três seguem o mesmo formato (ECS), para o Kibana tratar tudo igual.
