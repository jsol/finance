package main

import (
	"fmt"
	"net/http"
	"strings"

	store "github.com/jsol/finance/store"
)

func (app *application) printCategories(w http.ResponseWriter, r *http.Request, template string) {

	categories, _ := app.queries.ListCategories(r.Context())
	var cats []Category

	for _, c := range categories {
		cat := Category{ID: c.ID, Name: c.Name}
		cats = append(cats, cat)
	}

	app.executeTemplate(w, template, cats)
}

func (app *application) categoryHandler(w http.ResponseWriter, r *http.Request) {
	app.printCategories(w, r, "category_details")
}

func (app *application) addCategoryHandler(w http.ResponseWriter, r *http.Request) {

	name := r.PostFormValue("name")
	id := strings.ToLower(name)

	args := store.AddCategoryParams{ID: []byte(id), Name: name}

	err := app.queries.AddCategory(r.Context(), args)

	if err != nil {
		fmt.Printf("Error adding category %s: ", name)
		fmt.Println(err)
	}

	app.printCategories(w, r, "category_list")
}

func (app *application) deleteCategoryHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	err := app.queries.RemoveCategory(r.Context(), []byte(id))

	if err != nil {
		fmt.Println(err)
		w.WriteHeader(400)
		return
	}

	app.printCategories(w, r, "category_list")
}

func (app *application) updateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PostFormValue("id")
	name := r.PostFormValue("name")

	args := store.UpdateCategoryParams{ID: []byte(id), Name: name}
	err := app.queries.UpdateCategory(r.Context(), args)

	if err != nil {
		fmt.Printf("Error updating category %s: ", name)
		fmt.Println(err)
	}

	app.printCategories(w, r, "category_list")
}
