#!/bin/bash
# Скрипт для настройки инфраструктуры в Yandex Cloud
# Использование: ./setup-infra.sh

set -e

FOLDER_ID=$(yc config get folder-id)
CLOUD_ID=$(yc config get cloud-id)

echo "Используется папка: $FOLDER_ID"
echo "Используется облако: $CLOUD_ID"

# 1. Создание сети и подсети
echo "=== Создание сети ==="
yc vpc network create --name k8s-network || echo "Сеть уже существует"

echo "=== Создание подсети ==="
yc vpc subnet create \
  --name k8s-subnet \
  --network-name k8s-network \
  --range 10.1.0.0/16 \
  --zone ru-central1-a || echo "Подсеть уже существует"

# 2. Создание service account для K8s
echo "=== Создание service account ==="
yc iam service-account create --name k8s-sa || echo "Service account уже существует"
SA_ID=$(yc iam service-account get k8s-sa --format json | jq -r .id)
echo "Service Account ID: $SA_ID"

echo "=== Назначение ролей service account ==="
yc resource-manager folder add-access-binding $FOLDER_ID \
  --role editor \
  --subject serviceAccount:$SA_ID || echo "Роль editor уже назначена"

yc resource-manager folder add-access-binding $FOLDER_ID \
  --role container-registry.images.puller \
  --subject serviceAccount:$SA_ID || echo "Роль images.puller уже назначена"

# 3. Создание Container Registry
echo "=== Создание Container Registry ==="
yc container registry create --name devops-registry || echo "Registry уже существует"
REGISTRY_ID=$(yc container registry get --name devops-registry --format json | jq -r .id)
echo "Registry ID: $REGISTRY_ID"

# 4. Создание K8s кластера
echo "=== Создание K8s кластера ==="
yc managed-kubernetes cluster create \
  --name devops-k8s \
  --network-name k8s-network \
  --zone ru-central1-a \
  --subnet-name k8s-subnet \
  --public-ip \
  --service-account-id $SA_ID \
  --node-service-account-id $SA_ID || echo "Кластер уже существует"

# 5. Создание node group
echo "=== Создание node group ==="
yc managed-kubernetes node-group create \
  --name devops-nodes \
  --cluster-name devops-k8s \
  --platform standard-v2 \
  --location zone=ru-central1-a \
  --network-interface subnets=k8s-subnet,ipv4-address=nat \
  --fixed-size 2 \
  --cores 2 \
  --memory 4 \
  --core-fraction 50 \
  --disk-type network-hdd \
  --disk-size 30 || echo "Node group уже существует"

# 6. Настройка kubectl
echo "=== Настройка kubectl ==="
yc managed-kubernetes cluster get-credentials devops-k8s --external

echo "=== Проверка подключения ==="
kubectl cluster-info

echo ""
echo "=== Готово! ==="
echo "Registry ID: $REGISTRY_ID"
echo "Сохраните этот ID в GitHub Secrets как YC_REGISTRY_ID"

