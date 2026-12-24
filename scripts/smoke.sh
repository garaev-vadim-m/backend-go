#!/usr/bin/env bash
# Сквозные проверки API. Запуск из корня проекта: ./scripts/smoke.sh
# Требует запущенный стек (docker-compose up) и админа email@email / 1235.

set -u

BASE="${BASE_URL:-http://localhost:8080}"
ADMIN_EMAIL="${ADMIN_EMAIL:-email@email}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-1235}"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

PASS=0
FAIL=0

# check <описание> <ожидаемый код> <curl-аргументы...>
# Выполняет запрос, сравнивает HTTP-код, печатает результат.
# Тело ответа сохраняется в $LAST_BODY для дальнейших проверок.
check() {
	local name="$1" want="$2"
	shift 2

	local out code
	out="$(curl -s -o "$TMP/body" -w '%{http_code}' "$@")"
	code="$out"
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

# expect <описание> <условие>
# Проверка содержимого ответа через grep по LAST_BODY.
expect() {
	local name="$1" pattern="$2"
	if echo "$LAST_BODY" | grep -q -- "$pattern"; then
		echo "OK   $name"
		PASS=$((PASS + 1))
	else
		echo "FAIL $name: в ответе нет '$pattern'"
		echo "     тело: $LAST_BODY"
		FAIL=$((FAIL + 1))
		finish
	fi
}

# login <cookie-файл> <email> <пароль>
login() {
	local jar="$1" email="$2" password="$3"
	check "login $email" 200 -c "$jar" -X POST "$BASE/user/login" \
		-H "Content-Type: application/json" \
		-d "{\"email\":\"$email\",\"password\":\"$password\"}"
}

finish() {
	echo
	echo "Итого: OK=$PASS FAIL=$FAIL"
	if [ "$FAIL" -gt 0 ]; then
		exit 1
	fi
	exit 0
}

# ---- Блоки проверок добавляем ниже ----

echo "== Аутентификация =="
login "$TMP/admin.txt" "$ADMIN_EMAIL" "$ADMIN_PASSWORD"
check "me для админа" 200 -b "$TMP/admin.txt" "$BASE/user/me"
expect "роль admin" '"code":"admin"'

check "без куки на админской ручке" 401 "$BASE/users"

finish
