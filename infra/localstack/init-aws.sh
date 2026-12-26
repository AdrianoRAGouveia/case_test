#!/bin/bash
set -e

table_name="${TABLE_NAME:-usage_events}"

awslocal dynamodb create-table \
  --table-name "$table_name" \
  --attribute-definitions \
    AttributeName=pk,AttributeType=S \
    AttributeName=sk,AttributeType=S \
  --key-schema \
    AttributeName=pk,KeyType=HASH \
    AttributeName=sk,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST

echo "Tabela $table_name criada com sucesso no LocalStack."