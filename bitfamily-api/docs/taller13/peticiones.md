# Peticiones y evidencias — Taller 13

| Petición | Antes (taller 12) | Con el WebSocket | Con el reto |
| :--- | :---: | :---: | :---: |
| GET Listar Categorias | 200 | 200 | 200 |
| GET Listar Tareas | 200 | 200 | 200 |
| POST Crear Tarea | 201 | 201 | 201 |
| GET Ver Tarea por ID | 200 | 200 | 200 |
| PUT Actualizar Tarea | 400 | 400 | 400 |
| PATCH Cambiar Estado | 422 | 422 | 422 |
| GET /ws (sin token) | — | 401 | 401 |
| GET /ws (otro origen) | — | 403 | 403 |
| GET /ws (token + origen válido) | — | 101 | 101 |

## Evidencias generadas (puerto 8090)

* `prueba_servicio.txt`: pruebas unitarias del servicio al cambiar el estado de una tarea (envía aviso al dueño en transición válida y no envía aviso ante transición inválida).
* `ws_sin_token.txt`: respuesta `401 Unauthorized` al conectar a `/ws` sin token.
* `ws_otro_origen.txt`: respuesta `403 Forbidden` al conectar a `/ws` con un `Origin` distinto al permitido.
* `ws_permitido.txt`: respuesta `101 Switching Protocols` al conectar a `/ws` con token válido y origen permitido (`http://localhost:5173`).
* `prueba_websocket.txt`: pruebas de conexión WebSocket (`401`, `403` y entrega de avisos filtrada desde el servidor).
* `aviso_navegador.png`: captura con dos ventanas mostrando el aviso en tiempo real solo para el usuario correspondiente y sin recargar.
* `logs_avisos.txt`: registro de peticiones y conexiones del servidor durante la prueba, con los tokens sanitizados (`token=BORRADO`).
* `prueba_reto.txt`: salida de la prueba del reto (`go test ... -run Reto -v`) verificando el envío de avisos al crear un registro según el rol y sin exponerlo a otros usuarios.