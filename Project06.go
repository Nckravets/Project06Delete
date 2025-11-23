package main

import (
	// "context"

	"bufio"
	"database/sql"
	"fmt"
	"os"
	"time"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	"github.com/sashabaranov/go-openai"
)

func main() {

	t0 := time.Now()

	// db := NewVectorDB()
	// db.CreateTable()

	// loadDB(db, "courses.csv")

	db := openDB("vector_thatdoesntchange.db")

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("AI Catalog> ")

	for scanner.Scan() {
		line := scanner.Text()
		start := time.Now()
		fmt.Println(PromptTools(db, line))

		finish := time.Now()
		fmt.Printf("Time taken: %v\n", finish.Sub(start))

		fmt.Print("AI Catalog> ")
	}

	t1 := time.Now()
	fmt.Printf("Total Time : %v\n", t1.Sub(t0)) //https://pkg.go.dev/time

}

func openDB(path string) *VectorDB {
	sqlite_vec.Auto()

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		fmt.Println("Error opening database:", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		fmt.Println("Error connecting to database:", err)
		return nil
	}
	client := openai.NewClient(os.Getenv("OPENAI_PROJECT_KEY"))
	vdbdb := &VectorDB{db: db, client: client}
	return vdbdb

}
