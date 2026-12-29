package controllers

import (
	"database/sql"
	"fmt"
	"github.com/gorilla/mux"
	"github.com/ichtrojan/go-todo/models"
	"html/template"
	"net/http"
)

var (
	view     *template.Template
	database *sql.DB
)

// Init parses the page and sets the database the handlers use. Call it before serving a request.
func Init(db *sql.DB) error {
	page, err := template.ParseFiles("./views/index.html")

	if err != nil {
		return err
	}

	view = page
	database = db

	return nil
}

func Show(w http.ResponseWriter, r *http.Request) {
	statement, err := database.Query(`SELECT id, item, completed FROM todos ORDER BY id`)

	if err != nil {
		fmt.Println(err)
		http.Error(w, "could not read the todos", http.StatusInternalServerError)
		return
	}

	defer statement.Close()

	var todos []models.Todo

	for statement.Next() {
		var todo models.Todo

		err = statement.Scan(&todo.Id, &todo.Item, &todo.Completed)

		if err != nil {
			fmt.Println(err)
			continue
		}

		todos = append(todos, todo)
	}

	if err = statement.Err(); err != nil {
		fmt.Println(err)
	}

	data := models.View{
		Todos: todos,
	}

	_ = view.Execute(w, data)
}

func Add(w http.ResponseWriter, r *http.Request) {

	item := r.FormValue("item")

	_, err := database.Exec(`INSERT INTO todos (item) VALUES (?)`, item)

	if err != nil {
		fmt.Println(err)
	}

	http.Redirect(w, r, "/", 301)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := database.Exec(`DELETE FROM todos WHERE id = ?`, id)

	if err != nil {
		fmt.Println(err)
	}

	http.Redirect(w, r, "/", 301)
}

func Complete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := database.Exec(`UPDATE todos SET completed = 1 WHERE id = ?`, id)

	if err != nil {
		fmt.Println(err)
	}

	http.Redirect(w, r, "/", 301)
}
