#!/bin/bash
# Скрипт для создания VM для SonarQube
set -e

echo "=== Создание VM для SonarQube ==="

# Создание VM
yc compute instance create \
  --name sonarqube-vm \
  --zone ru-central1-a \
  --network-interface subnet-name=default-ru-central1-a,nat-ip-version=ipv4 \
  --create-boot-disk image-folder-id=standard-images,image-family=ubuntu-2204-lts,size=20 \
  --cores 2 \
  --memory 4 \
  --core-fraction 50 \
  --ssh-key ~/.ssh/id_rsa.pub || echo "VM уже существует"

# Получение внешнего IP
EXTERNAL_IP=$(yc compute instance get sonarqube-vm --format json | jq -r '.network_interfaces[0].primary_v4_address.one_to_one_nat.address')

echo ""
echo "=== VM создана ==="
echo "Имя: sonarqube-vm"
echo "Внешний IP: $EXTERNAL_IP"
echo ""
echo "Подключение:"
echo "ssh ubuntu@$EXTERNAL_IP"
echo ""
echo "После подключения выполните:"
echo "1. sudo apt update && sudo apt install -y docker.io docker-compose"
echo "2. sudo usermod -aG docker \$USER"
echo "3. Скопируйте папку sonarqube на VM"
echo "4. cd sonarqube && docker-compose up -d"

