package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func loadDB(db *VectorDB, url string) {

	file, err := os.Open(url) //https://www.bytesizego.com/blog/reading-file-line-by-line-golang
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	fullCSV := []string{}

	for scanner.Scan() {
		line := scanner.Text()

		fmt.Println(line)

		fullCSV = append(fullCSV, line)

		// this is so the embeddings are created in batches of 2000 to avoid rate limits
		if len(fullCSV) >= 600 {
			blobs := db.CreateBlobinBatches(fullCSV)
			for i := range fullCSV {
				db.Insert(fullCSV[i], blobs[i])
				fmt.Print(".")
			}
			fullCSV = []string{}
		}

	}
	// adds everything left over after the last batch
	blobs := db.CreateBlobinBatches(fullCSV)
	for i := range fullCSV {
		db.Insert(fullCSV[i], blobs[i])
		fmt.Print(".")
	}
}
