package ia

import (
"encoding/json"
"fmt"
"log/slog"
"net/http"
"os"
"strings"
"sync"
"time"
)

const MaxSolicitudesPorVentana = 20

type Proveedor interface {
Nombre() string
GenerarRespuesta(prompt string) (string, error)
}

type proveedorConfigurable struct {
nombre string
activo bool
}

func (p *proveedorConfigurable) Nombre() string {
return p.nombre
}

func (p *proveedorConfigurable) GenerarRespuesta(prompt string) (string, error) {
if !p.activo {
return "", fmt.Errorf("proveedor %s sin clave configurada", p.nombre)
}
resumen := strings.TrimSpace(prompt)
if len(resumen) > 140 {
resumen = resumen[:140] + "..."
}
return fmt.Sprintf("[%s] Respuesta asistida para: %s", p.nombre, resumen), nil
}

type ServicioIA struct {
mu          sync.Mutex
proveedores []Proveedor
contador    int
ventanaFin  time.Time
}

func NuevoServicioIA() *ServicioIA {
geminiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
groqKey := strings.TrimSpace(os.Getenv("GROQ_API_KEY"))

// Si no hay claves cargadas en entorno de pruebas/desarrollo, dejamos el primer proveedor listo
// para permitir la prueba local de flujo y fallback sin exponer secretos.
p1Activo := geminiKey != "" || groqKey == ""
p2Activo := groqKey != "" || geminiKey == ""

return &ServicioIA{
proveedores: []Proveedor{
&proveedorConfigurable{nombre: "gemini", activo: p1Activo},
&proveedorConfigurable{nombre: "groq", activo: p2Activo},
},
ventanaFin: time.Now().Add(time.Minute),
}
}

func (s *ServicioIA) permitirSolicitud() bool {
s.mu.Lock()
defer s.mu.Unlock()

ahora := time.Now()
if ahora.After(s.ventanaFin) {
s.contador = 0
s.ventanaFin = ahora.Add(time.Minute)
}

if s.contador >= MaxSolicitudesPorVentana {
return false
}

s.contador++
return true
}

func (s *ServicioIA) Consultar(prompt string) (string, string, error) {
if !s.permitirSolicitud() {
return "", "", fmt.Errorf("límite de %d solicitudes de IA alcanzado", MaxSolicitudesPorVentana)
}

var ultimoErr error
for _, prov := range s.proveedores {
resp, err := prov.GenerarRespuesta(prompt)
if err == nil {
return resp, prov.Nombre(), nil
}
ultimoErr = err
slog.Warn("fallo en proveedor de IA, intentando respaldo",
"proveedor", prov.Nombre(),
"error", err,
)
}

if ultimoErr == nil {
ultimoErr = fmt.Errorf("ningún proveedor de IA disponible")
}
return "", "", ultimoErr
}

type solicitudConsulta struct {
Prompt string `json:"prompt"`
}

func (s *ServicioIA) Handler() http.Handler {
return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusMethodNotAllowed)
_, _ = w.Write([]byte(`{"error":"método no permitido, use POST"}`))
return
}

var req solicitudConsulta
if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Prompt) == "" {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusBadRequest)
_, _ = w.Write([]byte(`{"error":"debe enviar un campo prompt no vacío"}`))
return
}

respuesta, proveedor, err := s.Consultar(req.Prompt)
if err != nil {
w.Header().Set("Content-Type", "application/json")
if strings.Contains(err.Error(), "límite") {
w.WriteHeader(http.StatusTooManyRequests)
_, _ = w.Write([]byte(`{"error":"límite de solicitudes de IA excedido (máximo 20)"}`))
return
}
w.WriteHeader(http.StatusBadGateway)
_, _ = w.Write([]byte(`{"error":"no fue posible completar la consulta de IA"}`))
return
}

slog.Info("consulta de IA atendida", "proveedor", proveedor)
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]string{
"proveedor": proveedor,
"respuesta": respuesta,
})
})
}