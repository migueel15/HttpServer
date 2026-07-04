# HttpServer

Servidor HTTP basico implementado en Go sin usar `net/http` como servidor principal. El proyecto construye la capa HTTP sobre conexiones TCP y expone una API pequena para registrar rutas y responder peticiones.

## Lo realizado

- Servidor TCP con `ListenAndServe` y manejo concurrente de conexiones.
- Parser de requests HTTP: linea inicial, headers, `Content-Length` y body limitado.
- Tipo `Header` con operaciones `Add`, `Set`, `Get`, `Values` y `Del`.
- `ResponseWriter` propio para escribir status, headers y body en formato HTTP.
- Router simple por combinacion `METHOD path`, con soporte para `Handle` y `HandleFunc`.
- Ejemplo funcional con endpoints `GET /users` y `POST /users`.

## Estructura

- `src/pkg/httpx`: implementacion del servidor, router, request, response y headers.
- `src/cmd/main.go`: ejemplo de uso levantando el servidor en `127.0.0.1:3000`.
- `.air.toml`: configuracion para desarrollo con recarga usando Air.

## Ejecucion

```bash
go run ./src/cmd
```

Ejemplo de prueba:

```bash
curl http://127.0.0.1:3000/users
curl -X POST http://127.0.0.1:3000/users -d '{"name":"Miguel","age":23}'
```
