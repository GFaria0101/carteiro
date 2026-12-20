# @summary SSH só com chave, sem root e restrito ao grupo de administradores.
#
# @param port Porta do sshd.
# @param allow_groups Grupos que podem entrar por SSH.
class profile::ssh (
  Stdlib::Port $port,
  Array[String[1]] $allow_groups,
) {
  package { 'openssh-server':
    ensure => installed,
  }

  file { '/etc/ssh/sshd_config.d/10-carteiro.conf':
    ensure       => file,
    owner        => 'root',
    group        => 'root',
    mode         => '0644',
    content      => epp('profile/sshd_carteiro.conf.epp', {
        'port'         => $port,
        'allow_groups' => $allow_groups,
    }),
    validate_cmd => '/usr/sbin/sshd -t -f /etc/ssh/sshd_config',
    require      => Package['openssh-server'],
    notify       => Service['ssh'],
  }

  service { 'ssh':
    ensure => running,
    enable => true,
  }
}
