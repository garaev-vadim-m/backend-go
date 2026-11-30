package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"hello-go-backend/internal/auth"
)

// SeedAdmin создает роли admin и user и технического админа, если их еще нет.
// Пароль админа хешируется, как и у остальных пользователей.
func SeedAdmin() error {
	email := getenvDefault("ADMIN_EMAIL", "email@email")
	password := getenvDefault("ADMIN_PASSWORD", "1235")
	name := getenvDefault("ADMIN_NAME", "tech")

	adminRuleID, err := ensureRule("admin", "Администратор")
	if err != nil {
		return err
	}
	if _, err := ensureRule("user", "Пользователь"); err != nil {
		return err
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("seed admin hash: %w", err)
	}

	var stored sql.NullString
	err = DB.QueryRow(`SELECT password FROM users WHERE email = $1`, email).Scan(&stored)

	if errors.Is(err, sql.ErrNoRows) {
		_, err = DB.Exec(
			`INSERT INTO users (name, email, password, rule_id) VALUES ($1, $2, $3, $4)`,
			name, email, hash, adminRuleID,
		)
		if err != nil {
			return fmt.Errorf("seed admin insert: %w", err)
		}
		log.Printf("✓ admin user created: %s", email)
		return nil
	}
	if err != nil {
		return fmt.Errorf("seed admin check: %w", err)
	}

	if !stored.Valid || !auth.CheckPassword(stored.String, password) {
		_, err = DB.Exec(
			`UPDATE users SET password = $1, rule_id = $2 WHERE email = $3`,
			hash, adminRuleID, email,
		)
		if err != nil {
			return fmt.Errorf("seed admin update: %w", err)
		}
		log.Printf("✓ admin password updated: %s", email)
		return nil
	}

	_, err = DB.Exec(
		`UPDATE users SET rule_id = $1 WHERE email = $2 AND rule_id IS DISTINCT FROM $1`,
		adminRuleID, email,
	)
	if err != nil {
		return fmt.Errorf("seed admin rule update: %w", err)
	}

	return nil
}

// SeedProducts создает демонстрационные товары, если их еще нет.
func SeedProducts() error {
	products := []struct {
		Name        string
		Description string
		Price       string
		Stock       int
	}{
		{"Кофе зерновой", "Арабика средней обжарки, 1 кг", "1299.00", 24},
		{"Чай зеленый", "Листовой чай, 100 г", "349.00", 40},
		{"Шоколад горький", "72% какао, 100 г", "189.00", 55},
		{"Мед цветочный", "Натуральный мед, 500 г", "549.00", 18},
		{"Оливковое масло", "Extra virgin, 750 мл", "899.00", 20},
		{"Паста спагетти", "Из твердых сортов пшеницы, 500 г", "159.00", 60},
		{"Рис басмати", "Длиннозерный рис, 1 кг", "279.00", 35},
		{"Соль морская", "Мелкая, 500 г", "129.00", 70},
		{"Перец черный", "Молотый, 100 г", "149.00", 45},
		{"Какао порошок", "Натуральный какао, 200 г", "329.00", 30},
		{"Гранола", "С орехами и медом, 400 г", "459.00", 22},
		{"Орехи кешью", "Жареные, 200 г", "599.00", 16},
		{"Миндаль", "Очищенный, 200 г", "549.00", 19},
		{"Вода минеральная", "Негазированная, 1.5 л", "79.00", 120},
		{"Сок апельсиновый", "Прямого отжима, 1 л", "219.00", 33},
		{"Йогурт натуральный", "Без добавок, 300 г", "119.00", 28},
		{"Сыр твердый", "Выдержанный, 250 г", "429.00", 14},
		{"Хлеб цельнозерновой", "Нарезной, 400 г", "99.00", 25},
		{"Печенье овсяное", "Домашний стиль, 300 г", "169.00", 38},
		{"Джем ягодный", "Малиновый, 250 г", "259.00", 21},
		{"Тунец консервированный", "В собственном соку, 185 г", "239.00", 27},
		{"Томатный соус", "Классический, 500 г", "199.00", 32},
		{"Овсяные хлопья", "Крупного помола, 800 г", "149.00", 48},
		{"Кокосовое молоко", "Для готовки, 400 мл", "229.00", 26},
		{"Мука пшеничная", "Высший сорт, 2 кг", "139.00", 50},
	}

	for _, p := range products {
		var id int
		err := DB.QueryRow(`SELECT id FROM products WHERE name = $1 LIMIT 1`, p.Name).Scan(&id)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("seed product %s check: %w", p.Name, err)
		}

		_, err = DB.Exec(
			`INSERT INTO products (name, description, price, stock) VALUES ($1, $2, $3::numeric, $4::int)`,
			p.Name, p.Description, p.Price, p.Stock,
		)
		if err != nil {
			return fmt.Errorf("seed product %s insert: %w", p.Name, err)
		}
	}

	log.Printf("✓ demo products seeded")
	return nil
}

// ensureRule находит роль по code или создает её.
func ensureRule(code, name string) (int, error) {
	var id int
	err := DB.QueryRow(`SELECT id FROM rules WHERE code = $1 ORDER BY id LIMIT 1`, code).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("seed rule %s check: %w", code, err)
	}

	err = DB.QueryRow(`INSERT INTO rules (name, code) VALUES ($1, $2) RETURNING id`, name, code).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("seed rule %s insert: %w", code, err)
	}
	return id, nil
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
