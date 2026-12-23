#!/usr/bin/env bash
set -euo pipefail

TABLE_NAME="${DYNAMODB_TABLE:-usage-events}"
REGION="${AWS_DEFAULT_REGION:-us-east-1}"

echo "Criando tabela ${TABLE_NAME}..."

awslocal dynamodb create-table \
  --table-name "${TABLE_NAME}" \
  --region "${REGION}" \
  --attribute-definitions \
    AttributeName=pk,AttributeType=S \
    AttributeName=sk,AttributeType=S \
  --key-schema \
    AttributeName=pk,KeyType=HASH \
    AttributeName=sk,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST

echo "Tabela ${TABLE_NAME} pronta!"
