package graphqlapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/uleam-web-2026-2/KEMA/internal/intercambios"
	"gorm.io/gorm"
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

type MedioPagoReporte struct {
	medioPago string
	estado    string
	cantidad  int32
}

func (m *MedioPagoReporte) MedioPago() string {
	return m.medioPago
}

func (m *MedioPagoReporte) Estado() string {
	return m.estado
}

func (m *MedioPagoReporte) Cantidad() int32 {
	return m.cantidad
}

type Resolver struct {
	db *gorm.DB
}

func NuevoResolver(db *gorm.DB) *Resolver {
	return &Resolver{db: db}
}

func (r *Resolver) Salud() string {
	return "ok"
}

func (r *Resolver) Libros() ([]*LibroResumen, error) {
	var libros []intercambios.Libro

	err := r.db.
		Order("id DESC").
		Find(&libros).Error

	if err != nil {
		return nil, fmt.Errorf("error al consultar los libros: %w", err)
	}

	resultado := make([]*LibroResumen, 0, len(libros))

	for _, libro := range libros {
		resultado = append(resultado, &LibroResumen{
			id:         int32(libro.ID),
			titulo:     libro.Titulo,
			autor:      libro.Autor,
			disponible: libro.Disponible,
		})
	}

	return resultado, nil
}

func (r *Resolver) MediosPago() ([]*MedioPagoReporte, error) {
type filaMedio struct {
MedioPago string
Estado    string
Cantidad  int32
}

var filas []filaMedio
err := r.db.
Table("solicitudes_pago").
Select("CASE WHEN UPPER(referencia) LIKE 'DEUNA%' OR UPPER(referencia) LIKE 'REF-DEUNA%' THEN 'deuna' ELSE 'deuna' END AS medio_pago, estado, COUNT(*) AS cantidad").
Group("medio_pago, estado").
Scan(&filas).Error

if err != nil {
return nil, fmt.Errorf("error al consultar reportes por medio de pago: %w", err)
}

resultado := make([]*MedioPagoReporte, 0, len(filas))
for _, f := range filas {
resultado = append(resultado, &MedioPagoReporte{
medioPago: f.MedioPago,
estado:    f.Estado,
cantidad:  f.Cantidad,
})
}

return resultado, nil
}

const schemaSDL = `
schema {
query: Query
}

type LibroResumen {
id: Int!
titulo: String!
autor: String!
disponible: Boolean!
}

type MedioPagoReporte {
medioPago: String!
estado: String!
cantidad: Int!
}

type Query {
salud: String!
libros: [LibroResumen!]!
mediosPago: [MedioPagoReporte!]!
}
`

func CalcularProfundidad(query string) int {
	depth := 0
	maxDepth := 0
	inString := false
	escaped := false

	for _, ch := range query {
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
	}

	return maxDepth
}

type peticionGraphQL struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

func NuevoHandler(db *gorm.DB) (http.Handler, error) {
	if db == nil {
		return nil, fmt.Errorf("la conexión a la base de datos es obligatoria")
	}

	parsed, err := graphql.ParseSchema(schemaSDL, NuevoResolver(db))
	if err != nil {
		return nil, fmt.Errorf("error al parsear esquema GraphQL: %w", err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_, _ = w.Write([]byte(`{"error":"método no permitido, use POST"}`))
			return
		}

		var req peticionGraphQL

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			strings.TrimSpace(req.Query) == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"consulta GraphQL inválida"}`))
			return
		}

		profundidad := CalcularProfundidad(req.Query)

		if profundidad > MaxDepth {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": fmt.Sprintf(
					"profundidad %d excede el límite máximo de %d",
					profundidad,
					MaxDepth,
				),
			})
			return
		}

		resp := parsed.Exec(
			r.Context(),
			req.Query,
			req.OperationName,
			req.Variables,
		)

		if len(resp.Errors) > 0 {
			w.WriteHeader(http.StatusBadRequest)
		}

		_ = json.NewEncoder(w).Encode(resp)
	}), nil
}
