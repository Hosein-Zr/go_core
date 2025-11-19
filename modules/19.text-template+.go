package modules

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

// ======================================================
//  WHAT IS text/template?
// ======================================================
//
// text/template is a Go package for generating text output
// (HTML, Markdown, config files, emails, CLI output, logs).
//
// It lets you insert dynamic values using {{ }} syntax.
//
// This example explains EVERYTHING.
//


func TextTemplateGolang() {

	// ======================================================
	//  1. SIMPLE TEMPLATE WITH A STRING
	// ======================================================

	t1 := template.Must(template.New("simple").Parse(
		"Hello {{.Name}}, welcome to {{.Place}}!\n",
	))

	// Data for template: can be struct or map
	data1 := map[string]string{
		"Name":  "Alice",
		"Place": "Golang World",
	}

	t1.Execute(os.Stdout, data1)



	// ======================================================
	//  2. TEMPLATE USING STRUCT
	// ======================================================

	type Person struct {
		Name string
		Age  int
	}

	t2 := template.Must(template.New("struct").Parse(
		"{{.Name}} is {{.Age}} years old.\n",
	))

	p := Person{Name: "Bob", Age: 30}

	t2.Execute(os.Stdout, p)



	// ======================================================
	//  3. IF STATEMENT IN TEMPLATE
	// ======================================================

	t3 := template.Must(template.New("if").Parse(`
{{if .IsAdmin}}
User is admin.
{{else}}
User is normal user.
{{end}}
`))

	data3 := map[string]bool{"IsAdmin": true}

	t3.Execute(os.Stdout, data3)



	// ======================================================
	//  4. RANGE (LOOP) IN TEMPLATE
	// ======================================================

	t4 := template.Must(template.New("range").Parse(`
List of items:
{{range .}}
- {{.}}
{{end}}
`))

	items := []string{"Go", "Rust", "Python"}

	t4.Execute(os.Stdout, items)



	// ======================================================
	//  5. NESTED DATA (STRUCT WITH SLICE)
	// ======================================================

	type User struct {
		Name   string
		Friends []string
	}

	u := User{
		Name:    "Charlie",
		Friends: []string{"Alice", "Bob", "Diana"},
	}

	t5 := template.Must(template.New("nested").Parse(`
User: {{.Name}}
Friends:
{{range .Friends}} - {{.}}
{{end}}
`))

	t5.Execute(os.Stdout, u)



	// ======================================================
	//  6. USING FUNCTIONS INSIDE TEMPLATE
	// ======================================================
	//
	// You can pass custom Go functions to a template.
	//

	funcs := template.FuncMap{
		"upper": func(s string) string {
			return strings.ToUpper(s)
		},
		"double": func(n int) int {
			return n * 2
		},
	}

	t6 := template.Must(
		template.New("funcs").Funcs(funcs).Parse(`
Uppercase: {{upper .Name}}
Double age: {{double .Age}}
`))

	t6.Execute(os.Stdout, Person{Name: "David", Age: 22})



	// ======================================================
	//  7. TEMPLATE INCLUDING ANOTHER TEMPLATE (PARTIALS)
	// ======================================================

	// Define base template
	base := `User Info:
Name: {{.Name}}
{{template "footer"}}`

	// Define footer
	footer := `{{define "footer"}}-- END OF USER --{{end}}`

	t7 := template.Must(template.New("base").Parse(base))
	template.Must(t7.Parse(footer))

	t7.Execute(os.Stdout, Person{Name: "Emma", Age: 25})



	// ======================================================
	//  8. PARSE MULTIPLE TEMPLATES FROM STRING
	// ======================================================

	files := `
{{define "header"}}--- HEADER ---{{end}}
{{define "body"}}This is body content for {{.Name}}{{end}}
{{define "footer"}}--- FOOTER ---{{end}}
`

	t8 := template.Must(template.New("all").Parse(files))

	fmt.Println()
	t8.ExecuteTemplate(os.Stdout, "header", nil)
	t8.ExecuteTemplate(os.Stdout, "body", Person{Name: "Frank", Age: 40})
	t8.ExecuteTemplate(os.Stdout, "footer", nil)



	// ======================================================
	//  9. PARSE TEMPLATE FROM FILE (REAL PROJECT USE)
	// ======================================================
	//
	// Create a file example_template.txt with:
	//
	//   Hi {{.Name}}!
	//   Your score is {{.Score}}.
	//
	// Uncomment this block after creating the file.
	//

	/*
		tFile, err := template.ParseFiles("example_template.txt")
		if err != nil {
			panic(err)
		}

		tFile.Execute(os.Stdout, map[string]any{
			"Name":  "George",
			"Score": 98,
		})
	*/



	// ======================================================
	//  10. ERROR HANDLING WITH Execute
	// ======================================================

	err := t1.Execute(os.Stdout, nil) // incorrect data
	if err != nil {
		fmt.Println("Template error:", err)
	}
}
