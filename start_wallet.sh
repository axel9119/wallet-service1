#!/bin/bash

echo "1️⃣ Проверка, запущен ли Docker..."
if ! docker info >/dev/null 2>&1; then
    echo "Docker не запущен! Открываем Docker Desktop..."
    open -a Docker
    echo "Ожидание запуска Docker..."
    while ! docker info >/dev/null 2>&1; do
        sleep 2
    done
fi

echo "✅ Docker запущен"

echo "2️⃣ Поднимаем контейнеры..."
docker-compose up -d
echo "✅ Контейнеры подняты"
docker ps

WALLET_UUID="00000000-0000-0000-0000-000000000001"

echo "3️⃣ Делаем тестовый депозит в кошелек $WALLET_UUID..."
curl -s -X POST http://localhost:8080/api/v1/wallet \
-H "Content-Type: application/json" \
-d "{\"valletId\":\"$WALLET_UUID\",\"operationType\":\"DEPOSIT\",\"amount\":1000}" | jq .

echo "4️⃣ Проверяем баланс кошелька..."
curl -s http://localhost:8080/api/v1/wallets/$WALLET_UUID | jq .

echo "✅ Система готова к работе!"
