package main

import (
	"log"
	"net/http"
	"text/template"
	"path/filepath"
)

// Define uma estrutura para armazenar os dados do formulário de contato.
type ContatoData struct {
	Mensagem string
}

// Handler genérico para renderizar os templates.
func renderTemplate(w http.ResponseWriter, tmplName string, data interface{}) {
	// O caminho agora aponta para a pasta "Front-Html" fora da pasta "Back-Go".
	path := filepath.Join("..", "Front-Html", tmplName)
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		// Loga o erro de forma mais detalhada para facilitar a depuração.
		log.Printf("Erro ao carregar o template %s: %v", path, err)
		http.Error(w, "Erro ao carregar o template: "+err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// Handler para a página inicial (Home).
func homeHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "Home.html", nil)
}

// Handler para a página 'Sobre'.
func sobreHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "Sobre.html", nil)
}

// Handler para a página 'Contato'.
func contatoHandler(w http.ResponseWriter, r *http.Request) {
	// Se a requisição for um POST (envio do formulário).
	if r.Method == http.MethodPost {
		log.Printf("Formulário de contato recebido: Email: %s, Mensagem: %s", r.FormValue("email"), r.FormValue("mensagem"))
		renderTemplate(w, "contato.html", ContatoData{Mensagem: "Sua mensagem foi enviada com sucesso!"})
		return
	}

	// Se a requisição for um GET (carregamento da página).
	renderTemplate(w, "Contato.html", ContatoData{Mensagem: ""})
}

func main() {
	// Registra os handlers para as diferentes rotas.
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/sobre", sobreHandler)
	http.HandleFunc("/contato", contatoHandler)

	// Inicia o servidor na porta 8080.
	port := "8080"
	log.Printf("Servidor iniciado em http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
