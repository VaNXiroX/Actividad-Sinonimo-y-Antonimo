package main

import (
	"html/template"
	"net/http"
	"regexp"
	"strings"
	"unicode"
)

type Resultado struct {
	Palabra  string
	Sinonimo string
}

type PaginaData struct {
	Entrada    string
	Resultados []Resultado
}

func identificarLexema(t string) string {

	// 1. Módulo de Sinónimos (Prioridad Alta)
	// Normalizamos a minúsculas para asegurar la coincidencia
	palabra := strings.ToLower(t)

	diccionarioSinonimos := map[string]string{
		"inicio":   "comienzo",
		"fin":      "termino",
		"error":    "fallo",
		"ayuda":    "auxilio",
		"dato":     "informacion",
		"borrar":   "eliminar",
		"buscar":   "localizar",
		"grande":   "enorme",
		"rapido":   "veloz",
		"programa": "software",
	}

	if sinonimo, existe := diccionarioSinonimos[palabra]; existe {
		return sinonimo
	}

	// 2. Operadores Matemáticos
	switch t {
	case "=":
		return "igual"
	case "+":
		return "suma"
	case "-":
		return "resta"
	case "*":
		return "multiplicación"
	case "/":
		return "división"
	}

	// 3. Números
	if unicode.IsDigit(rune(t[0])) {
		return "numero"
	}

	// 4. Palabras Reservadas COBOL
	comandosCobol := map[string]bool{
		"DISPLAY":  true,
		"ACCEPT":   true,
		"MOVE":     true,
		"ADD":      true,
		"SUBTRACT": true,
		"MULTIPLY": true,
		"DIVIDE":   true,
		"COMPUTE":  true,
		"PERFORM":  true,
		"STOP":     true,
	}

	if comandosCobol[strings.ToUpper(t)] {
		return "reservada_cobol"
	}

	// 5. Análisis de Identificadores y Variables
	esTodoMinuscula := true
	tieneMayuscula := false

	for _, r := range t {
		if unicode.IsUpper(r) {
			tieneMayuscula = true
		}
		if !unicode.IsLower(r) {
			esTodoMinuscula = false
		}
	}

	if len(t) == 1 && esTodoMinuscula {
		return "variable"
	}

	if (len(t) >= 2 && esTodoMinuscula) || tieneMayuscula {
		return "identificador"
	}

	return "desconocido"
}

func handler(w http.ResponseWriter, r *http.Request) {
	data := PaginaData{}

	if r.Method == http.MethodPost {
		entrada := r.FormValue("entrada")
		data.Entrada = entrada

		// Regex ajustado para capturar palabras, números y símbolos
		re := regexp.MustCompile(`[a-zA-Z]+|[0-9]+|[=+\-*/]`)
		tokens := re.FindAllString(entrada, -1)

		for _, t := range tokens {
			sinonimo := identificarLexema(t)
			data.Resultados = append(data.Resultados, Resultado{Palabra: t, Sinonimo: sinonimo})
		}
	}

	// Asegúrese de que el archivo index.html exista en el directorio de ejecución
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Error al cargar la interfaz visual (index.html no encontrado)", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func main() {
	http.HandleFunc("/", handler)
	println("Servidor iniciado. Protocolos activos en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
