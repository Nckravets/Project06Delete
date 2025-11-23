package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	_ "github.com/mattn/go-sqlite3"
	"github.com/sashabaranov/go-openai"
)

type VectorDB struct {
	client *openai.Client
	db     *sql.DB
}

func NewVectorDB() *VectorDB {
	sqlite_vec.Auto()
	name := "vector.db"
	os.Remove(name)
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		log.Fatal(err)
	}

	return &VectorDB{
		client: openai.NewClient(os.Getenv("OPENAI_PROJECT_KEY")),
		db:     db,
	}
}

func (v *VectorDB) CreateTable() {
	_, err := v.db.Exec(`
		CREATE VIRTUAL TABLE demo USING vec0(
			id INTEGER PRIMARY KEY,
			string TEXT,
			embedding FLOAT[3072]
		);
	`)
	if err != nil {
		log.Fatal(err)
	}
}

func (v *VectorDB) CreateBlob(s string) []byte { // embedd in batches ? pass in []string return [][]byte
	req := openai.EmbeddingRequest{
		Input: s,
		Model: openai.LargeEmbedding3,
	}

	resp, err := v.client.CreateEmbeddings(context.TODO(), req)
	if err != nil {
		log.Fatal(err)
	}

	blob, err := sqlite_vec.SerializeFloat32(resp.Data[0].Embedding)
	if err != nil {
		log.Fatal(err)
	}
	return blob
}
func (v *VectorDB) CreateBlobinBatches(s []string) [][]byte { // embedd in batches ? pass in []string return [][]byte
	blobs := [][]byte{}
	req := openai.EmbeddingRequest{
		Input: s,
		Model: openai.LargeEmbedding3,
	}

	resp, err := v.client.CreateEmbeddings(context.TODO(), req)
	if err != nil {
		log.Fatal(err)
	}
	for i := range s {

		blob, err := sqlite_vec.SerializeFloat32(resp.Data[i].Embedding)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(".")
		blobs = append(blobs, blob)
	}

	return blobs
}

func (v *VectorDB) Insert(s string, blob []byte) {

	var exsists bool
	err := v.db.QueryRow(` SELECT EXISTS(SELECT 1 FROM demo WHERE string = ?); `, s).Scan(&exsists)
	if err != nil {
		log.Fatal(err)
	}
	if !exsists {

		_, err = v.db.Exec(`
		INSERT INTO demo (string, embedding) VALUES ( ?, ?);
	`, s, blob)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func (v *VectorDB) Query(q string) []string {
	// Remember to create the embedding blob for the
	// text you want to query for. This is how sqlite-vec
	// calculates the nearest neighbors
	blob := v.CreateBlob(q)

	rows, err := v.db.Query(`
		SELECT id, string, distance FROM demo WHERE embedding
		MATCH ? ORDER BY distance LIMIT 50;
	`, blob)
	if err != nil {
		log.Fatal(err)
	}

	retval := []string{}

	for rows.Next() {
		var id int
		var s string
		var distance float32

		rows.Scan(&id, &s, &distance)

		if distance < 1.5 {
			retval = append(retval, s)
		}
	}
	return retval

}
