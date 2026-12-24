#!/usr/bin/env bash
# Сквозные проверки API. Запуск из корня проекта: ./scripts/smoke.sh
# Требует запущенный стек (docker-compose up) и админа ADMIN_EMAIL / ADMIN_PASSWORD.

set -u

BASE="${BASE_URL:-http://localhost:8080}"
ADMIN_EMAIL="${ADMIN_EMAIL:-email@email}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-1235}"
RUN="$(date +%s)$RANDOM"   # суффикс для тестовых данных, чтобы запуск повторялся

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

PASS=0
FAIL=0
LAST_BODY=""

finish() {
	echo
	echo "Итого: OK=$PASS FAIL=$FAIL"
	if [ "$FAIL" -gt 0 ]; then
		exit 1
	fi
	exit 0
}

# check <описание> <ожидаемый код> <curl-аргументы...>
check() {
	local name="$1" want="$2"
	shift 2

	local code
	code="$(curl -s -o "$TMP/body" -w '%{http_code}' "$@")"
	LAST_BODY="$(cat "$TMP/body")"

	if [ "$code" = "$want" ]; then
		echo "OK   $name ($code)"
		PASS=$((PASS + 1))
	else
		echo "FAIL $name: ожидали $want, получили $code"
		echo "     тело: $LAST_BODY"
		FAIL=$((FAIL + 1))
		finish
	fi
}

# expect <описание> <фрагмент>: проверка подстроки в LAST_BODY (без regex)
expect() {
	local name="$1" fragment="$2"
	if printf '%s' "$LAST_BODY" | grep -qF -- "$fragment"; then
		echo "OK   $name"
		PASS=$((PASS + 1))
	else
		echo "FAIL $name: в ответе нет '$fragment'"
		echo "     тело: $LAST_BODY"
		FAIL=$((FAIL + 1))
		finish
	fi
}

# json_id: первый "id" из LAST_BODY (у наших объектов id идёт первым полем)
json_id() {
	printf '%s' "$LAST_BODY" | sed -n 's/^{"id":\([0-9]*\).*/\1/p'
}

# ---------------------------------------------------------------------------
echo "== Аутентификация =="
check "вход админа" 200 -c "$TMP/admin.txt" -X POST "$BASE/user/login" \
	-H "Content-Type: application/json" \
	-d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}"
check "me админа" 200 -b "$TMP/admin.txt" "$BASE/user/me"
expect "роль admin" '"code":"admin"'
ADMIN_ID="$(json_id)"
check "список пользователей без куки: 401" 401 "$BASE/users"

# ---------------------------------------------------------------------------
echo "== Лимит попыток входа =="
PROBE_EMAIL="probe-$RUN@example.com"
check "probe: регистрация" 201 -X POST "$BASE/user/register" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"Probe\",\"email\":\"$PROBE_EMAIL\",\"password\":\"longenough1\"}"

for i in 1 2 3 4 5; do
	check "неверный пароль $i: 401" 401 -X POST "$BASE/user/login" \
		-H "Content-Type: application/json" \
		-d "{\"email\":\"$PROBE_EMAIL\",\"password\":\"wrong-pass\"}"
done

check "шестая попытка заблокирована: 429" 429 -X POST "$BASE/user/login" \
	-H "Content-Type: application/json" \
	-d "{\"email\":\"$PROBE_EMAIL\",\"password\":\"wrong-pass\"}"
check "верный пароль при блокировке тоже 429" 429 -X POST "$BASE/user/login" \
	-H "Content-Type: application/json" \
	-d "{\"email\":\"$PROBE_EMAIL\",\"password\":\"longenough1\"}"

# ---------------------------------------------------------------------------
echo "== Списки и валидация параметров =="
check "сортировка неизвестного поля: 400" 400 "$BASE/user-statuses?sort=bad"
check "лимит 0: 400" 400 "$BASE/products?limit=0"
check "лимит больше 100 обрезается: 200" 200 "$BASE/products?limit=500"

# ---------------------------------------------------------------------------
echo "== Статусы товаров =="
check "статус: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/status/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-$RUN\",\"code\":\"smoke-$RUN\"}"
S="$(json_id)"
check "статус: получить" 200 -b "$TMP/admin.txt" "$BASE/status?id=$S"
check "статус: id не число: 400" 400 -b "$TMP/admin.txt" "$BASE/status?id=abc"
check "статус: не найден: 404" 404 -b "$TMP/admin.txt" "$BASE/status?id=999999"
check "статус: обновление: 200" 200 -b "$TMP/admin.txt" -X PUT "$BASE/status/update?id=$S" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-upd-$RUN\",\"code\":\"smoke-$RUN\"}"
check "статус: пустое имя при обновлении: 400" 400 -b "$TMP/admin.txt" -X PUT "$BASE/status/update?id=$S" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"\",\"code\":\"x\"}"

check "товар со статусом: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/product/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-st-$RUN\",\"price\":\"5.00\",\"stock\":1,\"status_id\":$S}"
P1="$(json_id)"
check "статус используется товаром: 409" 409 -b "$TMP/admin.txt" -X DELETE "$BASE/status/delete?id=$S"
check "удалить товар: 204" 204 -b "$TMP/admin.txt" -X DELETE "$BASE/product/delete?id=$P1"
check "удалить статус: 204" 204 -b "$TMP/admin.txt" -X DELETE "$BASE/status/delete?id=$S"
check "повторное удаление статуса: 404" 404 -b "$TMP/admin.txt" -X DELETE "$BASE/status/delete?id=$S"

# ---------------------------------------------------------------------------
echo "== Типы и роли пользователей, пользователи =="
check "тип пользователя: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/user-status/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-$RUN\",\"code\":\"smoke-$RUN\"}"
UST="$(json_id)"

check "роль: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/rule/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-$RUN\",\"code\":\"smoke-$RUN\"}"
RULE="$(json_id)"

NEW_EMAIL="new-$RUN@example.com"
check "пользователь: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/user/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"Smoke\",\"email\":\"$NEW_EMAIL\",\"password\":\"longenough1\",\"status_id\":$UST,\"rule_id\":$RULE}"
NEW_ID="$(json_id)"

check "дубль почты: 409" 409 -b "$TMP/admin.txt" -X POST "$BASE/user/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"Dup\",\"email\":\"$NEW_EMAIL\",\"password\":\"longenough1\",\"status_id\":$UST,\"rule_id\":$RULE}"
check "без почты: 400" 400 -b "$TMP/admin.txt" -X POST "$BASE/user/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"NoMail\",\"password\":\"longenough1\",\"status_id\":$UST,\"rule_id\":$RULE}"
check "пользователь: получить" 200 -b "$TMP/admin.txt" "$BASE/user?id=$NEW_ID"
expect "почта на месте" "\"email\":\"$NEW_EMAIL\""
check "обновление без статуса: 400" 400 -b "$TMP/admin.txt" -X PUT "$BASE/user/update?id=$NEW_ID" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"Smoke2\",\"email\":\"$NEW_EMAIL\",\"rule_id\":$RULE}"
check "обновление: 200" 200 -b "$TMP/admin.txt" -X PUT "$BASE/user/update?id=$NEW_ID" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"Smoke2\",\"email\":\"$NEW_EMAIL\",\"status_id\":$UST,\"rule_id\":$RULE}"

check "тип пользователя используется: 409" 409 -b "$TMP/admin.txt" -X DELETE "$BASE/user-status/delete?id=$UST"
check "роль используется: 409" 409 -b "$TMP/admin.txt" -X DELETE "$BASE/rule/delete?id=$RULE"
check "удалить пользователя: 204" 204 -b "$TMP/admin.txt" -X DELETE "$BASE/user/delete?id=$NEW_ID"
check "удалить тип пользователя: 204" 204 -b "$TMP/admin.txt" -X DELETE "$BASE/user-status/delete?id=$UST"
check "удалить роль: 204" 204 -b "$TMP/admin.txt" -X DELETE "$BASE/rule/delete?id=$RULE"

# ---------------------------------------------------------------------------
echo "== Корзина гостя и перенос при регистрации =="
check "товар для корзины: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/product/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-cart-$RUN\",\"price\":\"5.00\",\"stock\":5}"
P2="$(json_id)"

check "гость добавляет товар: 204" 204 -c "$TMP/guest.txt" -X POST "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":2}"
check "гостевая корзина: 200" 200 -b "$TMP/guest.txt" "$BASE/cart"
expect "итог гостевой корзины 10.00" '"total":"10.00"'

REG_EMAIL="reg-$RUN@example.com"
check "регистрация с переносом корзины: 201" 201 -b "$TMP/guest.txt" -c "$TMP/user.txt" -X POST "$BASE/user/register" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"Reg\",\"email\":\"$REG_EMAIL\",\"password\":\"longenough1\"}"
expect "регистрация вошла сразу" '"logged_in":true'
check "me пользователя: 200" 200 -b "$TMP/user.txt" "$BASE/user/me"
expect "роль user" '"code":"user"'
USER_ID="$(json_id)"
check "корзина пользователя после переноса: 200" 200 -b "$TMP/user.txt" "$BASE/cart"
expect "товар перенесён" "\"product_id\":$P2"

# ---------------------------------------------------------------------------
echo "== Права доступа =="
check "список пользователей для обычного: 403" 403 -b "$TMP/user.txt" "$BASE/users"
check "создание статуса для обычного: 403" 403 -b "$TMP/user.txt" -X POST "$BASE/status/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"x\",\"code\":\"x\"}"
check "админский просмотр корзин для обычного: 403" 403 -b "$TMP/user.txt" "$BASE/carts"
check "чужой профиль для обычного: 404" 404 -b "$TMP/user.txt" "$BASE/user?id=$ADMIN_ID"
check "свой профиль для обычного: 200" 200 -b "$TMP/user.txt" "$BASE/user?id=$USER_ID"

# ---------------------------------------------------------------------------
echo "== Изменение количества и очистка корзины =="
check "изменить количество на 3: 204" 204 -b "$TMP/user.txt" -X PUT "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":3}"
check "количество больше остатка: 409" 409 -b "$TMP/user.txt" -X PUT "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":6}"
check "отрицательное количество: 400" 400 -b "$TMP/user.txt" -X PUT "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":-1}"

check "товар, которого нет в корзине: создание" 201 -b "$TMP/admin.txt" -X POST "$BASE/product/create" \
	-H "Content-Type: application/json" \
	-d "{\"name\":\"smoke-put-$RUN\",\"price\":\"1.00\",\"stock\":10}"
P3="$(json_id)"
check "товара нет в корзине: 404" 404 -b "$TMP/user.txt" -X PUT "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P3,\"quantity\":1}"

check "количество 0 удаляет позицию: 204" 204 -b "$TMP/user.txt" -X PUT "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":0}"
check "корзина пуста после удаления: 200" 200 -b "$TMP/user.txt" "$BASE/cart"
expect "позиций нет" '"items":[]'

check "вернуть 2 штуки: 204" 204 -b "$TMP/user.txt" -X POST "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":2}"
check "очистка корзины: 204" 204 -b "$TMP/user.txt" -X DELETE "$BASE/cart"
check "после очистки корзина пуста: 200" 200 -b "$TMP/user.txt" "$BASE/cart"
expect "корзина пустая" '"items":[]'
check "снова 2 штуки для заказа: 204" 204 -b "$TMP/user.txt" -X POST "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":2}"

# ---------------------------------------------------------------------------
echo "== Оформление заказа =="
check "оформление: 201" 201 -b "$TMP/user.txt" -X POST "$BASE/order/checkout" \
	-H "Idempotency-Key: smoke-$RUN-1"
expect "сумма заказа 10.00" '"total":"10.00"'
ORDER_ID="$(json_id)"

check "повтор с тем же ключом: 200" 200 -b "$TMP/user.txt" -X POST "$BASE/order/checkout" \
	-H "Idempotency-Key: smoke-$RUN-1"
expect "тот же заказ" "\"id\":$ORDER_ID,"

check "товар: получить" 200 -b "$TMP/admin.txt" "$BASE/product?id=$P2"
expect "остаток уменьшился до 3" '"stock":3'

check "пустая корзина: 400" 400 -b "$TMP/user.txt" -X POST "$BASE/order/checkout" \
	-H "Idempotency-Key: smoke-$RUN-2"
check "кладём 5 при остатке 3: 204" 204 -b "$TMP/user.txt" -X POST "$BASE/cart/items" \
	-H "Content-Type: application/json" \
	-d "{\"product_id\":$P2,\"quantity\":5}"
check "нехватка остатка: 409" 409 -b "$TMP/user.txt" -X POST "$BASE/order/checkout" \
	-H "Idempotency-Key: smoke-$RUN-3"
check "убрать позицию из корзины: 204" 204 -b "$TMP/user.txt" -X DELETE "$BASE/cart/items?product_id=$P2"
check "товар из заказа нельзя удалить: 409" 409 -b "$TMP/admin.txt" -X DELETE "$BASE/product/delete?id=$P2"

finish
