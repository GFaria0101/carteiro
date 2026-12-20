#!/bin/sh
# Gera o arquivo de senhas na subida a partir das variáveis de ambiente: nenhuma senha fica no repositório.
set -eu
: "${OPS_USER:?defina OPS_USER}"
: "${OPS_PASSWORD:?defina OPS_PASSWORD}"
htpasswd -cbB /tmp/ops.htpasswd "$OPS_USER" "$OPS_PASSWORD" >/dev/null 2>&1
exec httpd-foreground "$@"
