#!/bin/bash

set -eux

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

mkdir -p "$HOME/.local/bin/"
install -m 755 "$SCRIPT_DIR/bin"/* "$HOME/.local/bin/"

# set kubeconfig variable
cat >>"$HOME/.profile" <<EOF
KUBECONFIG="$HOME/.vecu/cache/kubeconfig.yaml"
EOF

# enable autocompletion for bash
cat >>"$HOME/.bashrc" <<EOF
if [ -f /etc/bash_completion ]; then
  source <("$HOME/.local/bin/vecu" completion bash)
fi
EOF

echo "vhpc-tools installed in $HOME/.local/bin/"
