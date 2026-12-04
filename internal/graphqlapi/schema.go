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
id         int32
titulo     string
autor      string
disponible bool
}

func (l *LibroResumen) ID() int32 {
return l.id
}

func (l *LibroResumen) Titulo() string {
return l.titulo
}

func (l *LibroResumen) Autor() string {
return l.autor
}

func (l *LibroResumen) Disponible() bool {
return l.disponible
}

type Resolver struct {
libros []LibroResumen
}

func NuevoResolver() *Resolver {
return &Resolver{
libros: []LibroResumen{
{id: 1, titulo: "Arquitectura de Software", autor: "M. Richards", disponible: true},
{id: 2, titulo: "Sistemas Distribuidos en Go", autor: "K. Kelsey", disponible: true},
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
id:         nuevoID,
titulo:     strings.TrimSpace(args.Entrada.Titulo),
autor:      strings.TrimSpace(args.Entrada.Autor),
disponible: true,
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

// CalcularProfundidad mide el anidamiento mÃƒÂ¡ximo de bloques `{ ... }` en una consulta GraphQL.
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
_, _ = w.Write([]byte(`{"error":"mÃƒÂ©todo no permitido, use POST"}`))
return
}

var req peticionGraphQL
if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Query) == "" {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusBadRequest)
_, _ = w.Write([]byte(`{"error":"consulta GraphQL invÃƒÂ¡lida"}`))
return
}

profundidad := CalcularProfundidad(req.Query)
if profundidad > MaxDepth {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusBadRequest)
_, _ = w.Write([]byte(fmt.Sprintf(`{"error":"profundidad %d excede el lÃƒÂ­mite mÃƒÂ¡ximo de %d"}`, profundidad, MaxDepth)))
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