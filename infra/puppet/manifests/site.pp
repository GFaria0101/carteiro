# Ponto de entrada: o papel vem da extensão pp_role do certificado do nó (gravada no CSR pelo
# Ansible a partir da tag puppet-role da VM). Sem papel, só a base.
node default {
  $role = $trusted['extensions']['pp_role']

  if $role {
    include "role::${role}"
  } else {
    include profile::base
  }
}
