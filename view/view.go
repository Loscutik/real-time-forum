package view

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"

	"forum/logger"
)

// We might want to make a configuration file for these hardcoded values.
const (
	TEMPLATES_PATH = "./webui/templates/"
	STATIC_PATH    = "./webui/static/"
)

var (
	Files = []string{
		TEMPLATES_PATH + "base.html",
		TEMPLATES_PATH + "menu.html",
		TEMPLATES_PATH + "categories.html",
		TEMPLATES_PATH + "register.html",
		TEMPLATES_PATH + "login.html",
		TEMPLATES_PATH + "createpost.html",
	} // Files that are always served.
)

type View struct {
	Template         *template.Template
	Vars          map[string]interface{}
	Authenticated bool
}

// Creates a new template view
func New(path string) (*View, error) {
	view := &View{
		Vars:          make(map[string]interface{}),
		Authenticated: false,
	}
	files := append(make([]string, 0), TEMPLATES_PATH+path)
	files =   append(files, Files...)
	view.Vars["Authenticated"] = false
	// Load the templates
	var err error
	view.Template, err = template.ParseFiles(files...)
	if err != nil {
		return nil , errors.New(logger.GetCurrentFuncName() + ": " + err.Error())
	}

	return view, nil
}

// Executes the template and sends it to the client
func (v *View) Execute(w http.ResponseWriter) error {

	// Set authenticated for the template
	if v.Authenticated { //TODO change this behavior
		v.Vars["Authenticated"] = true
	}

	// Execute the template with our custom data (Vars)
	// return ts.Execute(w, v.Vars)
	return v.Template.Execute(w, v.Vars)
}

/*
executes a template for the given error (statusCode)
*/
func ExecuteError(w http.ResponseWriter, r *http.Request, statusCode int) error {
	var pageName string
	switch statusCode {
	case http.StatusNotFound:
		pageName = "error404.html"
	case http.StatusForbidden:
		pageName = "forbidden.tmpl"
	default:
		pageName = "error404.html"
	}

	view, err:= New(pageName)
	if err != nil {
		http.NotFound(w,r)
		return fmt.Errorf("can't parse %s template: %v", pageName, err)
	}

	if err= view.Execute(w); err!=nil {
		http.NotFound(w,r)
		return fmt.Errorf("can't execute  %s template: %v", pageName, err)
	}
	return nil
}
