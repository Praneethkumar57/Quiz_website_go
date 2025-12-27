package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	_ "github.com/lib/pq"
)

type Questions struct {
	question string
	optiona  string
	optionb  string
	optionc  string
	optiond  string
	answer   string
}

type Quest struct {
	Id       int
	Question string
	OptionA  string
	OptionB  string
	OptionC  string
	OptionD  string
}

func insertQuestions(db *sql.DB, questions Questions) int {
	query := `INSERT INTO quiz(question,optiona,optionb,optionc,optiond,answer)
				VALUES($1, $2, $3, $4, $5, $6) RETURNING id`

	var pk int
	err := db.QueryRow(query, questions.question, questions.optiona, questions.optionb, questions.optionc, questions.optiond, questions.answer).Scan(&pk)
	if err != nil {
		log.Fatal(err)
	}
	return pk
}

func createQuestionsTable(db *sql.DB) {
	/*Questions
	ID
	Question
	Optiona
	Optionb
	Optionc
	Optiond
	answer
	*/

	query := `CREATE TABLE IF NOT EXISTS quiz(
				id SERIAL PRIMARY KEY,
				question VARCHAR(300) NOT NULL,
				optiona VARCHAR(20) NOT NULL,
				optionb VARCHAR(20) NOT NULL,
				optionc VARCHAR(20) NOT NULL,
				optiond VARCHAR(20) NOT NULL,
				answer VARCHAR(20) NOT NULL
			)`

	_, err := db.Exec(query)

	if err != nil {
		log.Fatal(err)
	}
}

func randomQuestions(db *sql.DB) ([]Quest, error) {
	rows, err := db.Query(`
				SELECT id, question, optiona, optionb, optionc,optiond
				FROM quiz
				ORDER BY RANDOM()
				LIMIT 5`)

	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var quests []Quest

	for rows.Next() {
		var q Quest
		err := rows.Scan(&q.Id, &q.Question, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD)
		if err != nil {
			log.Fatal(err)
		}

		quests = append(quests, q)
	}
	return quests, err
}

func questionsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		questions, err := randomQuestions(db)
		if err != nil {
			http.Error(w, "Failed to load questions", 500)
			return
		}

		tmpl := template.Must(template.ParseFiles("templates/questions.html"))
		tmpl.Execute(w, questions)
	}
}

func getCorrectAnswer(db *sql.DB, id int) (string, error) {
	var answer string
	err := db.QueryRow(
		"SELECT answer FROM quiz WHERE id = $1",
		id,
	).Scan(&answer)

	return answer, err
}

func formHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Parse error", 400)
			return
		}

		score := 0

		for key, values := range r.Form {
			// key example: "q12"
			if key[0] != 'q' {
				continue
			}

			// extract ID from "q12"
			id, err := strconv.Atoi(key[1:])
			if err != nil {
				continue
			}

			selected := values[0]

			correct, err := getCorrectAnswer(db, id)
			if err != nil {
				continue
			}

			if selected == correct {
				score++
			}
		}

		fmt.Fprintf(w, "You scored %d", score)
	}
}

func main() {
	connstr := "postgres://postgres:secret@localhost:5432/questions?sslmode=disable"

	db, err := sql.Open("postgres", connstr)

	defer db.Close()

	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	// create questions table
	createQuestionsTable(db)

	// Now insert questions and store in db
	// questions := Questions{"What is the capital of India?", "Mumbai", "Delhi", "Chennai", "Hyderabad", "Delhi"}
	// pk := insertQuestions(db, questions)
	// fmt.Printf("ID created %d", pk)

	// questions1 := Questions{"Which language is used for web development?", "C++", "HTML", "Java", "Linux", "HTML"}
	// _ = insertQuestions(db, questions1)

	// questions2 := Questions{
	// 	"CPU stands for?",
	// 	"Central Unit",
	// 	"CPU Power",
	// 	"Proc Unit",
	// 	"Control Unit",
	// 	"Central Unit",
	// }
	// _ = insertQuestions(db, questions2)

	// questions3 := Questions{
	// 	"Not a programming lang?",
	// 	"Java",
	// 	"Python",
	// 	"HTML",
	// 	"C++",
	// 	"HTML",
	// }
	// _ = insertQuestions(db, questions3)

	// questions4 := Questions{
	// 	"Who developed Go?",
	// 	"Microsoft",
	// 	"Google",
	// 	"Apple",
	// 	"Amazon",
	// 	"Google",
	// }
	// _ = insertQuestions(db, questions4)

	// questions5 := Questions{
	// 	"Web protocol?",
	// 	"FTP",
	// 	"HTTP",
	// 	"SMTP",
	// 	"SSH",
	// 	"HTTP",
	// }
	// _ = insertQuestions(db, questions5)

	// questions6 := Questions{
	// 	"RAM stands for?",
	// 	"Read Memory",
	// 	"Random Memory",
	// 	"Run Memory",
	// 	"Rapid Memory",
	// 	"Random Memory",
	// }
	// _ = insertQuestions(db, questions6)

	// questions7 := Questions{
	// 	"HTML link tag?",
	// 	"<link>",
	// 	"<a>",
	// 	"<href>",
	// 	"<url>",
	// 	"<a>",
	// }
	// _ = insertQuestions(db, questions7)

	// questions8 := Questions{
	// 	"Operating system?",
	// 	"Linux",
	// 	"Chrome",
	// 	"Google",
	// 	"HTML",
	// 	"Linux",
	// }
	// _ = insertQuestions(db, questions8)

	// questions9 := Questions{
	// 	"Go comment symbol?",
	// 	"#",
	// 	"//",
	// 	"<!-->",
	// 	"**",
	// 	"//",
	// }
	// _ = insertQuestions(db, questions9)

	// var question string
	// var optiona string
	// var optionb string
	// var optionc string
	// var optiond string
	// var answer string

	// query := "SELECT question,optiona,optionb,optionc,optiond,answer FROM quiz WHERE id=$1"
	// err = db.QueryRow(query, 1).Scan(&question, &optiona, &optionb, &optionc, &optiond, &answer)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Printf("Question: %s\n", question)
	// fmt.Printf("a: %s ", optiona)
	// fmt.Printf("b: %s ", optionb)
	// fmt.Printf("c: %s ", optionc)
	// fmt.Printf("d: %s\n", optiond)
	// fmt.Printf("Answer: %s\n", answer)

	// create function to generate some random questions from database

	// fileServer := http.FileServer(http.Dir("./static"))
	// http.Handle("/", fileServer)
	// http.HandleFunc("/questions", questionsHandler(db))

	http.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("./static")),
	))

	http.HandleFunc("/questions", questionsHandler(db))
	http.HandleFunc("/form", formHandler(db))

	fmt.Printf("Starting server at port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

	// http.HandleFunc("/", indexHandler)

	// http.HandleFunc("/questions", questionsHandler(db))
	// //http.HandleFunc("/form", formHandler)

	// fmt.Println("Starting server at port 8080")
	// log.Fatal(http.ListenAndServe(":8080", nil))

}
