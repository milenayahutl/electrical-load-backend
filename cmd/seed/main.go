
package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("SEED_DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=electricity_db port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	const count = 120000

	var sourceCount int64

	err = db.Table("electricity_consumers").
		Where("id = ? AND status = ?", 12, "опубликован").
		Count(&sourceCount).Error

	if err != nil {
		log.Fatal(err)
	}

	if sourceCount != 1 {
		log.Fatal("Не найдена исходная карточка")
	}

	fmt.Println("Начинается генерация приборов...")

	result := db.Exec(`
		WITH generated AS MATERIALIZED (
			SELECT
				n,
				ROUND((0.1 + RANDOM() * 4.9)::numeric, 2) AS power
			FROM generate_series(1, ?) AS n
		)
		INSERT INTO electricity_consumers (
			name,
			description,
			status,
			image,
			video,
			power_kw,
			current_a,
			date_create,
			creator_id,
			date_formation,
			date_completion
		)
		SELECT
			'Тестовый электроприбор №' || g.n,
			'Тестовый электроприбор для проверки пагинации и индексов',
			'опубликован',
			source.image,
			source.video,
			g.power,
			ROUND(g.power * 1000 / 220, 2),
			NOW(),
			source.creator_id,
			NOW(),
			NULL
		FROM generated g
		CROSS JOIN electricity_consumers source
		WHERE source.id = 12
		  AND NOT EXISTS (
			SELECT 1
			FROM electricity_consumers existing
			WHERE existing.name =
				'Тестовый электроприбор №' || g.n
		  )
	`, count)

	if result.Error != nil {
		log.Fatal("Ошибка генерации: ", result.Error)
	}

	fmt.Printf("Добавлено приборов: %d\n", result.RowsAffected)

	if err := db.Exec("ANALYZE electricity_consumers").Error; err != nil {
		log.Fatal(err)
	}

	fmt.Println("Генерация завершена!")
}
