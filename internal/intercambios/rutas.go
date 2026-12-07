package intercambios

import "net/http"

// RutasProtegidas permite a los usuarios autenticados
// consultar, crear y responder solicitudes de intercambio.
// Las operaciones administrativas quedan restringidas.
func RutasProtegidas(handler *Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodPost, http.MethodPatch:
			Proteger(
				handler.Rutas,
				"admin",
				"administrador",
				"usuario",
			)(w, r)

		case http.MethodPut, http.MethodDelete:
			Proteger(
				handler.Rutas,
				"admin",
				"administrador",
			)(w, r)

		default:
			http.Error(
				w,
				"Método no permitido",
				http.StatusMethodNotAllowed,
			)
		}
	}
}
