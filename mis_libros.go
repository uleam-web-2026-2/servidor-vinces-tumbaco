package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/uleam-web-2026-2/KEMA/internal/intercambios"
	"gorm.io/gorm"
)

type LibroUsuarioDTO struct {
	Titulo      string `json:"titulo"`
	Autor       string `json:"autor"`
	Genero      string `json:"genero"`
	Estado      string `json:"estado"`
	Descripcion string `json:"descripcion"`
	ISBN        string `json:"isbn"`
}

type LibroRespuestaDTO struct {
	ID          uint   `json:"id"`
	Titulo      string `json:"titulo"`
	Autor       string `json:"autor"`
	Genero      string `json:"genero"`
	Estado      string `json:"estado"`
	Descripcion string `json:"descripcion"`
	ISBN        string `json:"isbn"`
	Disponible  bool   `json:"disponible"`
}

func convertirLibro(libro intercambios.Libro) LibroRespuestaDTO {
	return LibroRespuestaDTO{
		ID:          libro.ID,
		Titulo:      libro.Titulo,
		Autor:       libro.Autor,
		Genero:      libro.Genero,
		Estado:      libro.Estado,
		Descripcion: libro.Descripcion,
		ISBN:        libro.ISBN,
		Disponible:  libro.Disponible,
	}
}

func rutasMisLibros(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		usuarioID := intercambios.ExtraerSolicitanteDesdeRequest(r)
		if usuarioID == 0 {
			http.Error(w, "Debes iniciar sesión", http.StatusUnauthorized)
			return
		}

		partes := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

		if len(partes) == 1 {
			switch r.Method {
			case http.MethodGet:
				var libros []intercambios.Libro

				err := db.Where("usuario_id = ?", usuarioID).
					Order("id DESC").
					Find(&libros).Error

				if err != nil {
					http.Error(w, "Error al consultar tus libros", 500)
					return
				}

				respuesta := make([]LibroRespuestaDTO, 0, len(libros))
				for _, libro := range libros {
					respuesta = append(respuesta, convertirLibro(libro))
				}

				json.NewEncoder(w).Encode(respuesta)

			case http.MethodPost:
				var datos LibroUsuarioDTO

				if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
					http.Error(w, "Datos inválidos", 400)
					return
				}

				datos.Titulo = strings.TrimSpace(datos.Titulo)
				datos.Autor = strings.TrimSpace(datos.Autor)
				datos.Genero = strings.TrimSpace(datos.Genero)
				datos.Estado = strings.TrimSpace(datos.Estado)
				datos.Descripcion = strings.TrimSpace(datos.Descripcion)
				datos.ISBN = strings.TrimSpace(datos.ISBN)

				if datos.Titulo == "" || datos.Autor == "" {
					http.Error(w, "Título y autor son obligatorios", 400)
					return
				}

				libro := intercambios.Libro{
					Titulo:      datos.Titulo,
					Autor:       datos.Autor,
					Genero:      datos.Genero,
					Estado:      datos.Estado,
					Descripcion: datos.Descripcion,
					Disponible:  true,
					UsuarioID:   &usuarioID,
				}

				var err error

				if datos.ISBN == "" {
					// Al omitir ISBN, PostgreSQL guarda NULL,
					// permitiendo varios libros sin ISBN.
					err = db.Omit("ISBN").Create(&libro).Error
				} else {
					libro.ISBN = datos.ISBN
					err = db.Create(&libro).Error
				}

				if err != nil {
					http.Error(w, "No se pudo registrar el libro. Comprueba si el ISBN ya existe.", 500)
					return
				}

				w.WriteHeader(http.StatusCreated)
				json.NewEncoder(w).Encode(convertirLibro(libro))

			default:
				http.Error(w, "Método no permitido", 405)
			}

			return
		}

		if len(partes) != 2 {
			http.NotFound(w, r)
			return
		}

		id, err := strconv.ParseUint(partes[1], 10, 32)
		if err != nil || id == 0 {
			http.Error(w, "Identificador inválido", 400)
			return
		}

		switch r.Method {
		case http.MethodPut:
			var datos LibroUsuarioDTO

			if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
				http.Error(w, "Datos inválidos", 400)
				return
			}

			datos.Titulo = strings.TrimSpace(datos.Titulo)
			datos.Autor = strings.TrimSpace(datos.Autor)
			datos.Genero = strings.TrimSpace(datos.Genero)
			datos.Estado = strings.TrimSpace(datos.Estado)
			datos.Descripcion = strings.TrimSpace(datos.Descripcion)
			datos.ISBN = strings.TrimSpace(datos.ISBN)

			if datos.Titulo == "" || datos.Autor == "" {
				http.Error(w, "Título y autor son obligatorios", 400)
				return
			}

			var isbn interface{} = datos.ISBN
			if datos.ISBN == "" {
				isbn = nil
			}

			resultado := db.Model(&intercambios.Libro{}).
				Where("id = ? AND usuario_id = ?", id, usuarioID).
				Updates(map[string]interface{}{
					"titulo":      datos.Titulo,
					"autor":       datos.Autor,
					"genero":      datos.Genero,
					"estado":      datos.Estado,
					"descripcion": datos.Descripcion,
					"isbn":        isbn,
				})

			if resultado.Error != nil {
				http.Error(w, "No se pudo actualizar el libro", 500)
				return
			}

			if resultado.RowsAffected == 0 {
				http.Error(w, "Libro no encontrado", 404)
				return
			}

			w.WriteHeader(http.StatusNoContent)

		case http.MethodDelete:
			resultado := db.Where(
				"id = ? AND usuario_id = ?",
				id,
				usuarioID,
			).Delete(&intercambios.Libro{})

			if resultado.Error != nil {
				http.Error(w, "No se pudo eliminar el libro", 500)
				return
			}

			if resultado.RowsAffected == 0 {
				http.Error(w, "Libro no encontrado", 404)
				return
			}

			w.WriteHeader(http.StatusNoContent)

		default:
			http.Error(w, "Método no permitido", 405)
		}
	}
}
