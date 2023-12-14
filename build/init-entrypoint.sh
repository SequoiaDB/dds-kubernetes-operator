#!/bin/bash

set -o errexit
set -o xtrace

install -o "$(id -u)" -g "$(id -g)" -m 0755 -D /dds-entrypoint.sh /opt/dds/dds-entrypoint.sh
install -o "$(id -u)" -g "$(id -g)" -m 0755 -D /dds-healthcheck /opt/dds/dds-healthcheck
