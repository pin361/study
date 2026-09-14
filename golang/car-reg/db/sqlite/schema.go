package sqlite

const createGarageTable = `
	CREATE TABLE IF NOT EXISTS garage (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id BIGINT NOT NULL,
		factory TEXT NOT NULL,
		model TEXT NOT NULL,
		year_of_manufacture INT NOT NULL,
		gas TEXT,
		vin TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

func GetSqLiteSchema() string {
	return createGarageTable
}
