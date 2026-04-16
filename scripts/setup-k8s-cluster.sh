#!/bin/bash
# Скрипт для настройки K8s кластера в Yandex Cloud
# Использование: ./setup-k8s-cluster.sh <FOLDER_ID>

set -e

FOLDER_ID=$1

if [ -z "$FOLDER_ID" ]; then
    echo "Использование: $0 <FOLDER_ID>"
    exit 1
fi

echo "Инициализация YC..."
yc init

echo "Установка folder-id..."
yc config set folder-id $FOLDER_ID

echo "Создание сети..."
yc vpc network create --name k8s-network

echo "Создание подсети..."
yc vpc subnet create --name k8s-subnet --network-name k8s-network --range 10.1.0.0/16 --zone ru-central1-a

echo "Создание service account..."
yc iam service-account create --name k8s-sa
SA_ID=$(yc iam service-account get k8s-sa --format json | jq -r .id)

echo "Назначение ролей service account..."
yc resource-manager folder add-access-binding $FOLDER_ID --role editor --subject serviceAccount:$SA_ID
yc resource-manager folder add-access-binding $FOLDER_ID --role container-registry.images.puller --subject serviceAccount:$SA_ID

echo "Создание кластера..."
yc managed-kubernetes cluster create \
  --name devops-k8s \
  --network-name k8s-network \
  --zone ru-central1-a \
  --subnet-name k8s-subnet \
  --public-ip \
  --service-account-id $SA_ID \
  --node-service-account-id $SA_ID

echo "Создание node group..."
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
  --disk-size 30

echo "Настройка kubectl..."
yc managed-kubernetes cluster get-credentials devops-k8s --external

echo "Проверка подключения..."
kubectl cluster-info

echo "Готово! Кластер создан и настроен."
