# 0007 — Ansible para mudanças, Puppet para estado

**Status:** aceita · dezembro de 2026

## Contexto

Quase tudo roda no AKS, mas a VM de operação existe (portal Apache, agente do Jenkins dentro da VNet).
Ela precisa de duas coisas diferentes:

- Instalar e reconfigurar componentes quando há uma entrega (nova versão do portal, novo agente).
- Manter a base da máquina (SSH, usuários, kernel, auditoria) igual ao combinado, mesmo depois que
  alguém entra e mexe na mão.

## Decisão

- **Ansible** faz o que acontece em momentos definidos, disparado pelo Jenkins: instala o agente
  OpenVox/Puppet, o portal Apache e o agente do Jenkins. Roda primeiro com `--check --diff`, e o apply
  espera aprovação.
- **Puppet** (OpenVox 8) cuida do estado contínuo: o agente roda a cada 30 minutos e corrige desvios
  na base. O papel do nó vem da extensão `pp_role` do certificado, gravada pelo Ansible no primeiro
  pedido; os dados ficam no Hiera.

A fronteira é explícita: o Puppet não toca no Apache nem no Jenkins, o Ansible não toca em SSH, sysctl
ou auditd depois do bootstrap.

## Alternativas

- **Só Ansible com execução periódica.** Funciona, mas o relatório de desvio e a correção contínua são
  o forte do Puppet, e um `ansible-pull` em cron vira um Puppet pior.
- **Só Puppet.** Bom para estado, ruim para orquestrar uma entrega com ordem entre máquinas e aprovação
  no meio.

## Consequências

- Dois códigos de gerência para a mesma VM; a fronteira acima precisa ser respeitada em revisão.
- O CI valida os dois: `ansible-lint` no perfil `production` e syntax-check, o papel do portal aplicado
  de verdade num runner Ubuntu (duas vezes, a segunda sem mudanças), e `puppet-lint` mais a compilação
  do catálogo do papel `ops` em `--noop`.
