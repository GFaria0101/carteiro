# @summary Base comum a todas as VMs do Carteiro.
#
# @param timezone Fuso horário do sistema.
# @param packages Pacotes que devem estar presentes.
# @param admins Usuários administradores e suas chaves SSH públicas.
class profile::base (
  String[1] $timezone,
  Array[String[1]] $packages,
  Hash[String[1], Hash] $admins,
) {
  package { $packages:
    ensure => installed,
  }

  file { '/etc/timezone':
    ensure  => file,
    content => "${timezone}\n",
    notify  => Exec['carteiro-set-timezone'],
  }

  exec { 'carteiro-set-timezone':
    command     => "/usr/bin/timedatectl set-timezone ${timezone}",
    refreshonly => true,
  }

  group { 'carteiro-admins':
    ensure => present,
    system => true,
  }

  $admins.each |String $name, Hash $cfg| {
    user { $name:
      ensure     => present,
      uid        => $cfg['uid'],
      groups     => ['carteiro-admins', 'sudo'],
      shell      => '/bin/bash',
      managehome => true,
      require    => Group['carteiro-admins'],
    }

    $cfg['ssh_keys'].each |Integer $idx, String $key| {
      $parts = split($key, ' ')
      ssh_authorized_key { "${name}-${idx}":
        ensure => present,
        user   => $name,
        type   => $parts[0],
        key    => $parts[1],
      }
    }
  }

  service { 'auditd':
    ensure  => running,
    enable  => true,
    require => Package['auditd'],
  }

  file { '/etc/audit/rules.d/carteiro.rules':
    ensure  => file,
    owner   => 'root',
    group   => 'root',
    mode    => '0640',
    content => epp('profile/audit.rules.epp'),
    require => Package['auditd'],
    notify  => Exec['carteiro-augenrules'],
  }

  exec { 'carteiro-augenrules':
    command     => '/usr/sbin/augenrules --load',
    refreshonly => true,
  }
}
