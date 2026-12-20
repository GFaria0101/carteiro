# 0003 — Um banco por serviço: PostgreSQL na API, MySQL no dispatcher

**Status:** aceita · dezembro de 2026

## Contexto

A API guarda clientes, mensagens, histórico de estados e outbox. O dispatcher guarda a lista de supressão,
o estado de cada entrega (para deduplicar reentregas) e cada tentativa SMTP. São dados com donos e ritmos
diferentes.

## Decisão

Cada serviço tem o seu banco e é o único a ler e escrever nele. O que precisa atravessar vai por evento.

- **PostgreSQL na API:** `JSONB` na outbox, `ON CONFLICT DO NOTHING` para idempotência, `FOR UPDATE SKIP
  LOCKED` para o relay, Flyway para migrações.
- **MySQL no dispatcher:** tabelas simples, muitas escritas curtas, `INSERT IGNORE`
  para a supressão. Migrações embutidas no binário Go, protegidas por `GET_LOCK` para várias réplicas
  subirem ao mesmo tempo.

## Por que dois motores

Um motor só seria mais barato de operar, e o PostgreSQL atenderia os dois. Mantive dois porque o
ambiente onde este projeto se encaixa tem os dois em produção e porque a fronteira fica impossível de
furar: não existe *join* entre os bancos nem tentação de ler a tabela do outro.

## Consequências

- Consultar "por que esta mensagem foi suprimida" exige olhar a API (estado) e o log do dispatcher
  (motivo). O `detail` do evento `SUPPRESSED` carrega o motivo para reduzir essa ida e volta.
- Backups, versões e alertas para dois motores. Na Azure, os dois são Flexible Servers gerenciados.
