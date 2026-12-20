# @summary Horário sincronizado com chrony: logs e métricas de várias máquinas precisam bater.
#
# @param servers Servidores NTP.
class profile::time (
  Array[String[1], 1] $servers,
) {
  package { 'chrony':
    ensure => installed,
  }

  file { '/etc/chrony/sources.d/carteiro.sources':
    ensure  => file,
    owner   => 'root',
    group   => 'root',
    mode    => '0644',
    content => $servers.map |$s| { "server ${s} iburst\n" }.join(''),
    require => Package['chrony'],
    notify  => Service['chrony'],
  }

  service { 'chrony':
    ensure => running,
    enable => true,
  }
}
