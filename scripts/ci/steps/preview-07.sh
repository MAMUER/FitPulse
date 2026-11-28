#!/bin/bash
mkdir -p ~/.kube
printf '%s' "$KUBECONFIG" > ~/.kube/config
chmod 600 ~/.kube/config
