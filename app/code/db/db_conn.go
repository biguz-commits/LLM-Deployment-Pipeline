package sqlite_tables

import (
	"database/sql"
	"errors"
	"log"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

type Secret struct {
	ModelName string
	Username  string
	Password  string
	APIKey    string
}

func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	ddl := `
	CREATE TABLE IF NOT EXISTS secrets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		modelname TEXT,
		username TEXT NOT NULL,
		password TEXT NOT NULL,
		api_key TEXT
	);
	`
	if _, err := db.Exec(ddl); err != nil {
		return nil, err
	}
	log.Println("Database initialized and table ensured")
	return db, nil
}

func PopulateSecrets(db *sql.DB, items []Secret) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO secrets (modelname, username, password, api_key) VALUES (?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, it := range items {
		hashed, err := bcrypt.GenerateFromPassword([]byte(it.Password), bcrypt.DefaultCost)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := stmt.Exec(it.ModelName, it.Username, string(hashed), it.APIKey); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("Inserted %d secret(s)", len(items))
	return nil
}

func GetAPIKey(db *sql.DB, username, password string) (string, error) {
	var hashed string
	var apiKey string
	err := db.QueryRow(`SELECT password, api_key FROM secrets WHERE username = ? ORDER BY id DESC LIMIT 1`, username).Scan(&hashed, &apiKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.New("credentials not found")
		}
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	log.Println("API key retrieved for user")
	return apiKey, nil
}

func ValidateAPIKey(db *sql.DB, modelName, apiKey string) (bool, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM secrets WHERE modelname = ? AND api_key = ?`, modelName, apiKey).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}



func DatabasePrep(path string) (*sql.DB, error) {
	db, err := InitDB(path)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(`DELETE FROM secrets`); err != nil {
		_ = db.Close()
		return nil, err
	}
	log.Println("All records deleted")

	items := []Secret{
		{ModelName: "gemma", Username: "tommy", Password: "thomas123", APIKey: ""},
		{ModelName: "gemma", Username: "enver", Password: "enver123", APIKey: ""},
	}
	if err := PopulateSecrets(db, items); err != nil {
		_ = db.Close()
		return nil, err
	}

	log.Println("Database repopulated successfully")
	return db, nil
}


