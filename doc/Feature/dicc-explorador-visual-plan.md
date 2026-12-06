# Explorador visual de dicc — plan de desarrollo

Fecha: 2026-12-05  
Estado: **aprobado**; fases 1–4 implementadas, fase 5 pendiente  
Idea origen: [`dicc-explorador-visual-idea.md`](dicc-explorador-visual-idea.md)

## 1. Decisión de producto

Se aprueba la Opción A de la idea: un explorador visual local, de solo lectura, integrado en el
mismo binario de dicc como subcomando `dicc explore`.

Esta decisión revisa la restricción §14.1 del `Plan de desarrollo de dicc.md` de forma acotada:

- habilita únicamente `dicc explore`;
- no habilita `watch`, `server` genérico ni un directorio `web/`;
- el comando escucha solo en loopback y no expone endpoints de escritura;
- no ejecuta comandos ni lee rutas arbitrarias enviadas por el navegador;
- el Markdown de `dicc/` se puede leer para mostrarlo, nunca como fuente del índice.

El índice sigue teniendo una sola fuente de verdad: el código Go con directivas `//dicc:*`.

**Decisión adicional (2026-12-05):** el explorador pasa a ser la vista principal. Los
Markdown de `dicc/` se mantienen como salida legacy/opcional: no se eliminan, no se leen como
fuente y la vista no depende de ellos.

## 2. Decisiones técnicas

| Punto | Decisión |
|---|---|
| Forma | Subcomando `dicc explore`, mismo binario |
| Fuente de datos | `index.Check(root, index.Options{NoCache: true})` |
| Cache | No se lee ni se escribe `.dicc-cache/` |
| Interfaz | HTML, CSS y JS vanilla embebidos con `//go:embed` |
| Dependencias | Ninguna nueva; solo stdlib |
| Fichas | Renderizadas desde el modelo, sin parser Markdown |
| Documentos manuales | Se listan y muestran en crudo; no son fuente |
| Markdown generado | Salida legacy/opcional; el explorador no depende de él |
| Filtros v1 | Taxonomía y estado |
| Servidor | `127.0.0.1`, solo `GET`, sin escritura |
| URL | Rutas por hash para recargar y compartir sin endpoints extra |

## 3. Contrato de datos

`Build(root)` arma un `Snapshot` JSON con:

- `taxonomy`: dominios, subdominios y conceptos, incluidos los conceptos sin keys;
- `keys`: fichas ordenadas con descripción, estado, fase, notas, deps, assets, variables,
  origen, categoría y si están clasificadas;
- `docs`: archivos `.md` de `dicc/` clasificados como `generated`, `orphan` o `manual`;
- `diagnostics`: código, severidad, archivo, línea, mensaje y pistas;
- `counts`: totales de keys, clasificación, documentos y diagnósticos;
- `estados`: valores válidos para el filtro de estado.

El contenido de documentos manuales y huérfanos viaja en el snapshot con un tope de 256 KiB.
Los documentos generados no incluyen contenido: la ficha se arma desde el modelo.

## 4. Servidor

Rutas:

```text
GET /                  shell HTML
GET /static/app.js
GET /static/style.css
GET /api/snapshot      JSON del snapshot
```

- Bind exclusivo a `127.0.0.1`; puerto por defecto 8765 y `--port 0` para efímero.
- Validación de `Host` contra loopback.
- `Content-Security-Policy` restrictiva, `X-Content-Type-Options: nosniff`,
  `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`.
- Cualquier método que no sea `GET` responde 405; rutas desconocidas responden 404.
- Si el proyecto no se puede leer, la API responde 500 con un mensaje claro. Si hay
  diagnósticos de validación, se sirve igual y la UI muestra el aviso.

## 5. Interfaz

- Tres columnas en pantalla ancha: árbol, resultados/ficha y contexto. Se pliegan en
  pantallas chicas.
- Rutas por hash:

  ```text
  #/key/GUI.usuarios.dialogos.editar
  #/concept/GUI.usuarios.dialogos
  #/doc/<ruta-codificada>
  #/docs
  #/?q=...&estado=...&cat=...
  ```

- La búsqueda y los filtros viven en la URL; recargar y atrás/adelante conservan el contexto.
- El árbol expande bajo demanda y muestra conteos; incluye "Sin clasificar" y "Documentos".
- La búsqueda es case-insensitive y sin acentos sobre `id` y `desc`.
- La ficha muestra notas, variables, assets, dependencias clickeables y el origen
  `archivo:línea` con botón de copiar. Las dependencias inexistentes se marcan.
- `Documentos` distingue generados, huérfanos y manuales; los dos últimos se abren en crudo.
- Atajos: `/` enfoca la búsqueda, `Esc` limpia y `Enter` abre el primer resultado.
- Estados vacíos y de error explicados con texto claro.

## 6. Fases

### Fase 1 — Snapshot de solo lectura (implementada)

`internal/explore/snapshot.go` y tests. Sin escrituras y sin cambios al modelo de `index`.

### Fase 2 — Servidor HTTP (implementada)

`internal/explore/server.go` y tests con `httptest`: rutas, métodos, Host, CSP y JSON.

### Fase 3 — Interfaz (implementada)

`internal/explore/static/` con `index.html`, `app.js` y `style.css` embebidos. Verificada con
Chromium headless: búsqueda por descripción, ficha, dependencias, atrás/adelante, filtros,
árbol, atajos y documentos manuales/huérfanos.

### Fase 4 — CLI y README (implementada)

`dicc explore [--port N]` registrado en `internal/cli`, con `--port 0` para puerto libre.
README actualizado con el flujo principal, la seguridad loopback y la salida Markdown como
legacy. La UI tiene botón de recarga y una nota de legacy en `Documentos`.

### Fase 5 — Validación (pendiente)

Repasar los flujos A/B/C y los criterios de §11 de la idea con un proyecto real.

## 7. Criterios de aceptación

- `go build ./...`, `go vet ./...` y `go test ./...` pasan.
- `dicc explore` funciona en un proyecto válido y en uno con errores de validación.
- No crea ni modifica `.dicc-cache/`, `dicc/` ni `dicc.toml`.
- No hay endpoints de escritura ni lectura de rutas arbitrarias.
- Sin dependencias nuevas.
- La UI distingue fichas vigentes, huérfanas y manuales.
- Se encuentra una ficha por descripción sin conocer la key, se abre en un click y se
  llega al origen en otro.
- Atrás/adelante conserva búsqueda, filtros y selección.

## 8. Fuera de alcance v1

Watch o refresco automático, búsqueda en notas/variables, filtro por fase, badge
`DESACTUALIZADO`, render Markdown real, abrir el editor en `archivo:línea`, assets servidos
como archivos, export estático, app de escritorio y autenticación.
