package graphqlapi

import (
"encoding/json"
"fmt"
"net/http"
"strings"
"unicode"

graphql "github.com/graph-gophers/graphql-go"
)

const MaxDepth = 8

type LibroResumen struct {
ID         int32
Titulo     string
Autor      string
Disponible bool
}

type Resolver struct {
libros []LibroResumen
}

func NuevoResolver() *Resolver {
return &Resolver{
libros: []LibroResumen{
{ID: 1, Titulo: "Arquitectura de Software", Autor: "M. Richards", Disponible: true},
{ID: 2, Titulo: "Sistemas Distribuidos en Go", Autor: "K. Kelsey", Disponible: true},
},
}
}

func (r *Resolver) Salud() string {
return "ok"
}

func (r *Resolver) Libros() []*LibroResumen {
out := make([]*LibroResumen, 0, len(r.libros))
for i := range r.libros {
item := r.libros[i]
out = append(out, &item)
}
return out
}

type RegistrarLibroInput struct {
Titulo string
Autor  string
}

func (r *Resolver) RegistrarLibro(args struct{ Entrada RegistrarLibroInput }) *LibroResumen {
nuevoID := int32(len(r.libros) + 1)
item := LibroResumen{
ID:         nuevoID,
Titulo:     strings.TrimSpace(args.Entrada.Titulo),
Autor:      strings.TrimSpace(args.Entrada.Autor),
Disponible: true,
}
r.libros = append(r.libros, item)
return &item
}

const schemaSDL = `
schema {
query: Query
mutation: Mutation
}

type LibroResumen {
id: Int!
titulo: String!
autor: String!
disponible: Boolean!
}

input RegistrarLibroInput {
titulo: String!
autor: String!
}

type Query {
salud: String!
libros: [LibroResumen!]!
}

type Mutation {
registrarLibro(entrada: RegistrarLibroInput!): LibroResumen!
}
`

// CalcularProfundidad mide el anidamiento máximo de bloques `{ ... }` en una consulta GraphQL.
func CalcularProfundidad(query string) int {
depth := 0
maxDepth := 0
inString := false
escaped := false

for i, ch := range query {
if inString {
if escaped {
escaped = false
continue
}
if ch == '\\' {
escaped = true
continue
}
if ch == '"' {
inString = false
}
continue
}

if ch == '"' {
inString = true
continue
}

if ch == '{' {
depth++
if depth > maxDepth {
maxDepth = depth
}
continue
}

if ch == '}' {
depth--
if depth < 0 {
depth = 0
}
}

_ = i
_ = unicode.IsSpace(ch)
}

return maxDepth
}

type peticionGraphQL struct {
Query         string                 `json:"query"`
OperationName string                 `json:"operationName"`
Variables     map[string]interface{} `json:"variables"`
}

func NuevoHandler() (http.Handler, error) {
parsed, err := graphql.ParseSchema(schemaSDL, NuevoResolver())
if err != nil {
return nil, fmt.Errorf("error al parsear esquema GraphQL: %w", err)
}

return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusMethodNotAllowed)
_, _ = w.Write([]byte(`{"error":"método no permitido, use POST"}`))
return
}

var req peticionGraphQL
if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Query) == "" {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusBadRequest)
_, _ = w.Write([]byte(`{"error":"consulta GraphQL inválida"}`))
return
}

profundidad := CalcularProfundidad(req.Query)
if profundidad > MaxDepth {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusBadRequest)
_, _ = w.Write([]byte(fmt.Sprintf(`{"error":"profundidad %d excede el límite máximo de %d"}`, profundidad, MaxDepth)))
return
}

resp := parsed.Exec(r.Context(), req.Query, req.OperationName, req.Variables)
w.Header().Set("Content-Type", "application/json")
if len(resp.Errors) > 0 {
w.WriteHeader(http.StatusBadRequest)
}
_ = json.NewEncoder(w).Encode(resp)
}), nil
}