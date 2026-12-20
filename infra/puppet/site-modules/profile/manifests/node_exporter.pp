# @summary node_exporter para o Prometheus coletar CPU, memória, disco e rede da VM.
#
# @param version Versão do node_exporter.
# @param listen Endereço de escuta.
class profile::node_exporter (
  String[1] $version,
  String[1] $listen,
) {
  $archive = "node_exporter-${version}.linux-amd64"
  $url     = "https://github.com/prometheus/node_exporter/releases/download/v${version}/${archive}.tar.gz"

  user { 'node_exporter':
    ensure => present,
    system => true,
    shell  => '/usr/sbin/nologin',
  }

  exec { 'node_exporter-install':
    command => "/usr/bin/curl -fsSL ${url} | /usr/bin/tar -xz -C /opt && /usr/bin/ln -sfn /opt/${archive} /opt/node_exporter",
    creates => "/opt/${archive}/node_exporter",
    path    => ['/usr/bin', '/bin'],
    notify  => Service['node_exporter'],
  }

  file { '/etc/systemd/system/node_exporter.service':
    ensure  => file,
    owner   => 'root',
    group   => 'root',
    mode    => '0644',
    content => epp('profile/node_exporter.service.epp', { 'listen' => $listen }),
    notify  => [Exec['node_exporter-daemon-reload'], Service['node_exporter']],
  }

  exec { 'node_exporter-daemon-reload':
    command     => '/usr/bin/systemctl daemon-reload',
    refreshonly => true,
  }

  service { 'node_exporter':
    ensure  => running,
    enable  => true,
    require => [User['node_exporter'], Exec['node_exporter-install'], Exec['node_exporter-daemon-reload']],
  }
}
