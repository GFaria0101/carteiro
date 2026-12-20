# @summary VM de operação: portal Apache, agente do Jenkins e exportação de métricas.
#
# O Apache e o agente do Jenkins são instalados pelo Ansible; o Puppet mantém a base da máquina
# (usuários, SSH, horário, kernel, auditoria) e corrige desvios a cada 30 minutos.
class role::ops {
  include profile::base
  include profile::ssh
  include profile::time
  include profile::sysctl
  include profile::node_exporter
}
