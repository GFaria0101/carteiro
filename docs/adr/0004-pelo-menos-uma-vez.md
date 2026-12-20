# 0004 — Entrega ao menos uma vez, com deduplicação nos consumidores

**Status:** aceita · dezembro de 2026

## Contexto

SMTP não é transacional com nada: depois que o servidor responde `250`, o e-mail saiu. Se o dispatcher
cai entre o `250` e gravar `SENT`, não há como saber, ao reprocessar, se aquela mensagem já foi enviada.

## Decisão

- Kafka com *commit* manual depois do processamento: em caso de queda, o registro volta.
- Todo evento tem `eventId`, e todo consumidor deduplica: a API por `processed_event`, o dispatcher pela
  tabela `delivery` (estado final = só republica o resultado, não envia de novo).
- A janela entre o `250` e o `UPDATE` em `delivery` é aceita como risco: nela, o destinatário pode
  receber duas cópias.

## Alternativas

- **No máximo uma vez** (marcar `SENDING` e nunca reenviar depois de uma queda). Elimina a duplicata, mas
  troca por perda silenciosa. Para e-mail transacional (senha, confirmação de compra), perder é pior.
- **Exactly-once do Kafka** (transações). Resolveria entre tópicos, não entre Kafka e SMTP. E o Event
  Hubs não suporta transações.

## Consequências

- O `Message-ID` do e-mail é derivado do `messageId` (`<uuid@domínio>`), então clientes de e-mail que
  agrupam por `Message-ID` tendem a mostrar a duplicata como uma só.
- O teste de ponta a ponta confere que reenviar o mesmo pedido (mesma `Idempotency-Key`) devolve a
  mesma mensagem com `200` e `Idempotent-Replayed`, sem criar outra; os testes do dispatcher conferem
  que uma reentrega de mensagem finalizada não abre nova conversa SMTP.
