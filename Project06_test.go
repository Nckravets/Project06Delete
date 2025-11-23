package main

import (
	"fmt"
	"testing"
)

func TestProject06(t *testing.T) {
	type TestCase struct {
		name   string
		prompt string
		want   string
	}

	// db := NewVectorDB()
	// db.CreateTable()

	// load from previously created databases

	db := openDB("vector_thatdoesntchange.db")

	// loadDB(db, "courses.csv")

	testCases := []TestCase{
		{name: "TestCS272", prompt: "Who is teaching CS 272?", want: "Philp Peterson"},
		{name: "TestPhilGreg", prompt: "What are Phil Peterson and Greg Benson teaching?", want: "Phil Peterson: CS 272 Software Development (sections 01 and 02) and CS 272L Software Development Lab (sections 01 and 02). Greg Benson: CS 315 Computer Architecture (sections 01 and 02) and CS 315L Laboratory (sections 01 and 02)."},
		{name: "TestHR148", prompt: "Which courses is Phil Peterson teaching in HR 148?", want: "Phil Peterson is teaching: CS 272 — Software Development in HR 148."},
		{name: "TestKHall", prompt: "Which department's courses are most frequently scheduled in Kalmanovitz (KA) Hall?", want: "Business department "},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := PromptTools(db, tc.prompt)
			fmt.Print("AI RESPONSE: " + got + "\n")

			aiEvaluation, _, err := AiChat("THIS IS THE WANT: "+tc.want+" AND THIS IS THE GOT "+got, "Do these seem at all simular? Respond with high , medium , or low.")
			if err != nil {
				fmt.Println(err)
			}

			fmt.Print("EVALUATION: " + aiEvaluation + "\n")
			if aiEvaluation == "high" || aiEvaluation == "medium" {
				fmt.Printf("Test %s passed.\n", tc.name)
			} else {
				t.Errorf("Test %s failed: got %q, want %q", tc.name, got, tc.want)
			}
		})

	}
}

// func openDB(path string) *VectorDB {
// 	sqlite_vec.Auto()

// 	db, err := sql.Open("sqlite3", path)
// 	if err != nil {
// 		fmt.Println("Error opening database:", err)
// 		return nil
// 	}

// 	if err := db.Ping(); err != nil {
// 		fmt.Println("Error connecting to database:", err)
// 		return nil
// 	}
// 	client := openai.NewClient(os.Getenv("OPENAI_PROJECT_KEY"))
// 	vdbdb := &VectorDB{db: db, client: client}
// 	return vdbdb

// }
