#!/usr/bin/env bash
# Exporta para o Terraform a identidade federada que a tarefa AzureCLI@2 recebeu da service connection
# (addSpnToEnvironment: true), sem segredo de cliente.
# shellcheck disable=SC2154  # servicePrincipalId, idToken e tenantId vêm da tarefa AzureCLI@2
export ARM_CLIENT_ID="$servicePrincipalId"
export ARM_OIDC_TOKEN="$idToken"
export ARM_TENANT_ID="$tenantId"
ARM_SUBSCRIPTION_ID=$(az account show --query id -o tsv)
export ARM_SUBSCRIPTION_ID
export ARM_USE_OIDC=true
export ARM_USE_AZUREAD=true
