package main

import (
	"database/sql"
	"fmt"
	"log"

	"gorm.io/gorm"
	"gorm.io/driver/postgres"
)

func insert(db *sql.DB) {
	result, err := db.Exec("Insert into user(id,name,height) values (?,?,?)", 2, "samyak", 175.5)
	if err != nil {
		log.Fatal(err)
	}
	id, _ := result.LastInsertId()
	fmt.Println("id and row is here", id)
}

func read(db *sql.DB) {
	rows, err := db.Query("Select * from user where height > ?", 0)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name string
		var height float64
		err = rows.Scan(&id, &name, &height)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(id, name, height)
	}
}

func update(db *sql.DB) {
	_, err := db.Exec("update user set height=175.4 where id = ?", 2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Updated user id 2")
}

func delete(db *sql.DB) {
	_, err := db.Exec("delete from user where id = ? ", 2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("deleted user id 2")
}

func main() {
	/* dsn := "root:@tcp(127.0.0.1:3306)/testdb" */
	/* db, err := sql.Open("mysql", dsn) */
	dsn := "host=localhost user=kalpesh password=1100 dbname=testdb port=5432 sslmode=disable Timezone=Asia/Kolkata"

	_, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to DB")
}
