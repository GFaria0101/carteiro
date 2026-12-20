# @summary Parâmetros de kernel endurecidos, mais ajustes por papel vindos do Hiera.
#
# @param settings Ajustes adicionais (chave sysctl => valor).
class profile::sysctl (
  Hash[String[1], Variant[String, Integer]] $settings = {},
) {
  $hardening = {
    'net.ipv4.conf.all.accept_redirects'     => 0,
    'net.ipv4.conf.default.accept_redirects' => 0,
    'net.ipv4.conf.all.send_redirects'       => 0,
    'net.ipv4.conf.all.rp_filter'            => 1,
    'net.ipv4.tcp_syncookies'                => 1,
    'kernel.kptr_restrict'                   => 2,
    'kernel.dmesg_restrict'                  => 1,
    'fs.protected_hardlinks'                 => 1,
    'fs.protected_symlinks'                  => 1,
  }

  $all = $hardening + $settings

  file { '/etc/sysctl.d/90-carteiro.conf':
    ensure  => file,
    owner   => 'root',
    group   => 'root',
    mode    => '0644',
    content => $all.map |$k, $v| { "${k} = ${v}\n" }.sort.join(''),
    notify  => Exec['carteiro-sysctl-reload'],
  }

  exec { 'carteiro-sysctl-reload':
    command     => '/usr/sbin/sysctl --system',
    refreshonly => true,
  }
}
