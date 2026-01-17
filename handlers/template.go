package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func RenderTemplate(c *gin.Context, tmplName string, data gin.H) {
	// dereference uint pointers so that template doesn't break
	funcMap := template.FuncMap{
		"derefUint": func(i *uint) uint {
			if i == nil {
				return 0
			}
			return *i
		},
	}

	// Create a new template with the function map
	tmpl := template.New("layout").Funcs(funcMap)

	// Parse layout.html + the specific page template together
	tmpl, err := tmpl.ParseFiles(
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", tmplName),
	)
	if err != nil {
		c.String(http.StatusInternalServerError, "Template error: %v", err)
		return
	}

	// Execute the layout template (which will include the page content)
	err = tmpl.ExecuteTemplate(c.Writer, "layout", data)
	if err != nil {
		c.String(http.StatusInternalServerError, "Render error: %v", err)
	}
}
