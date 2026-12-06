# Explorador visual para dicc — documento de idea

Fecha: 2026-12-05  
Estado: **aprobada** (2026-12-05). Plan de desarrollo: [`dicc-explorador-visual-plan.md`](dicc-explorador-visual-plan.md)  
Alcance: únicamente la vista navegable de dicc, como subcomando de solo lectura. No modifica el resto del CLI.

## 1. Problema que quiere resolver

Hoy la documentación generada por dicc se consulta por CLI o abriendo archivos Markdown uno por uno. Para una persona que todavía no conoce la taxonomía, encontrar una ventana, tabla, función o variable por su descripción exige probar comandos o recorrer directorios.

La vista actual tampoco permite recorrer relaciones con clicks: dependencias, conceptos y orígenes aparecen como texto, no como una experiencia de navegación.

## 2. Visión

Un **explorador visual local**, intuitivo y de solo lectura, que permita:

- buscar por descripción, key o texto libre;
- filtrar por categorías de la taxonomía;
- recorrer el árbol dominio → subdominio → concepto → keys/documentos;
- abrir una ficha y seguir dependencias con clicks;
- volver al origen exacto `archivo:línea`;
- navegar hacia atrás y adelante sin perder el contexto.

La interfaz debe responder una pregunta concreta en pocos pasos: **“¿qué es esto, dónde está y con qué se relaciona?”**

## 3. Usuarios y casos de uso

### Caso A — Búsqueda por lenguaje natural

La persona recuerda “la ventana para editar usuarios”, pero no la key.

1. Escribe `editar usuarios`.
2. Ve coincidencias por descripción y key, con su categoría.
3. Abre la ficha correcta y obtiene `archivo:línea`.

### Caso B — Exploración por categoría

La persona quiere entender qué existe en `GUI.usuarios`.

1. Expande `GUI` → `usuarios`.
2. Recorre conceptos y fichas sin conocer los nombres de archivo.
3. Entra a una ficha y sigue una dependencia.

### Caso C — Navegación entre artefactos

La persona está leyendo una ficha y quiere saber de qué depende o qué conceptos la contienen.

1. Abre la ficha.
2. Usa los enlaces de dependencias o el breadcrumb.
3. Vuelve atrás conservando búsqueda, filtros y posición del árbol.

## 4. Modelo conceptual de navegación

La unidad principal no debería ser “un archivo Markdown”, sino el vocabulario de dicc:

```text
Dominio
└── Subdominio
    └── Concepto
        └── Key / ficha
```

El árbol de Markdown queda como representación física de esa taxonomía, no como la estructura mental que el usuario tiene que aprender.

Cada ficha visual debería mostrar, según exista:

- key y descripción;
- dominio, subdominio y concepto;
- estado y fase;
- notas;
- variables y assets;
- dependencias navegables;
- origen `archivo:línea`;
- contenido Markdown renderizado.

## 5. Interfaz propuesta

```text
┌──────────────────────────────────────────────────────────────────────┐
│ dicc       [ Buscar por key o descripción… ]  [Categoría ▾] [Estado ▾]│
├──────────────────┬───────────────────────┬────────────────────────────┤
│ Árbol            │ Resultados / ficha    │ Contexto                   │
│                  │                       │                            │
│ GUI              │ GUI.usuarios…         │ GUI > usuarios > diálogos  │
│  usuarios        │ Editar usuario        │                            │
│   diálogos       │                       │ Descripción, notas, vars   │
│    editar        │ Coincidencias (N)     │ Dependencias               │
│   tablas         │                       │ Origen: archivo:línea      │
│ CLI              │                       │                            │
└──────────────────┴───────────────────────┴────────────────────────────┘
```

No hace falta mantener siempre tres columnas. En pantallas chicas, el árbol y el contexto se pliegan.

### Comportamiento esperado

- La búsqueda actualiza resultados sin recargar toda la página.
- El árbol permite expandir/contraer y seleccionar una categoría.
- Los filtros disponibles son, como mínimo, dominio/subdominio/concepto y estado.
- Cada ficha tiene una URL propia para compartir o recargar sin perder la ubicación.
- Hay botones atrás/adelante y un breadcrumb.
- `/` enfoca la búsqueda; `Esc` la limpia; `Enter` abre el resultado seleccionado.
- Los estados vacío, “sin coincidencias”, “proyecto con errores” y “documento inexistente” se explican con texto claro.

## 6. Requisitos funcionales

### Indispensable para una primera versión

- Ejecutarse localmente y no modificar código, `dicc.toml`, Markdown ni cache.
- Buscar por key y descripción, case-insensitive.
- Filtrar por categorías de taxonomía.
- Navegar el árbol completo con clicks.
- Mostrar fichas y Markdown renderizado.
- Seguir dependencias como enlaces.
- Mostrar el origen `archivo:línea`.
- Mantener búsqueda/filtros/selección al usar atrás y adelante.
- Funcionar también cuando hay documentos manuales en `dicc/` o fichas huérfanas, distinguiéndolos de las fichas vigentes.

### Deseable después de validar la idea

- Búsqueda también en notas y variables.
- Filtros por fase y por “tiene errores/warnings”.
- Estado visual de `DESACTUALIZADO`, huérfano o manual.
- Historial reciente y accesos de teclado adicionales.

### No forma parte de la idea inicial

- Editar código, taxonomía o documentación.
- Servicio público, cuentas, multiusuario o colaboración.
- CMS genérico de Markdown.
- Watch en tiempo real, servidor permanente o panel de administración.
- Auto-fix, borrado de huérfanos o ejecución de comandos desde la interfaz.

## 7. Forma técnica posible

Estas son opciones de producto/arquitectura, **no tareas aprobadas**.

### Opción A — App web local escrita en Go (recomendada para evaluar primero)

Un ejecutable Go abre una interfaz web en el navegador, escuchando solo en loopback. La interfaz se sirve embebida en el binario.

Ventajas:

- funciona en Linux, macOS y Windows sin Electron;
- reutiliza `internal/index` y el mismo modelo que ya producen `Load`/`Check`;
- evita mantener un segundo parser de Markdown como fuente de verdad;
- distribución coherente con dicc: un solo binario y pocas dependencias.

La fuente de datos recomendada es el **modelo en vivo del proyecto**, no releer los Markdown como si fueran la fuente. El Markdown puede seguir existiendo para lectura/publicación; la vista visual es otra representación del mismo modelo.

### Opción B — App de escritorio con webview/Wails

Da una ventana nativa, pero agrega dependencias, empaquetado y diferencias por sistema operativo. Solo tendría sentido si “app de escritorio” es un requisito explícito, no por estética.

### Opción C — Sitio estático generado por `index`

Genera HTML y un índice de búsqueda para publicar documentación. Es útil para compartir en GitHub Pages, pero no reemplaza una vista local actualizada al momento ni cubre el mismo caso de uso.

## 8. Restricciones técnicas y de seguridad

- Escuchar únicamente en `127.0.0.1` o `::1`, no exponer la red por defecto.
- No ofrecer endpoints de escritura, ejecución de comandos o lectura arbitraria del filesystem.
- Usar el modelo validado por dicc, no inferir rutas desde texto enviado por el navegador.
- Mantener el binario usable sin Node.js, npm ni toolchain frontend.
- No convertir el explorador en un proceso residente obligatorio para usar el CLI.

## 9. Conflicto con el diseño actual

El `Plan de desarrollo de dicc.md`, §14.1, actualmente prohíbe implementar `watch`, `server` y `web/`.

Por lo tanto, esta idea **no debe implementarse sin una decisión explícita de producto** que revise esa restricción. Documentarla no cambia el alcance actual del proyecto.

**Decisión (2026-12-05):** aprobada como subcomando de solo lectura `dicc explore`, integrado en el mismo binario y limitado a loopback. La revisión acotada de §14.1 y el plan de fases están en [`dicc-explorador-visual-plan.md`](dicc-explorador-visual-plan.md).

## 10. Decisiones pendientes

1. ¿Web local, desktop o sitio estático?
2. ¿El público principal es el desarrollador local o también se publicará documentación para un equipo?
3. ¿“Categoría” significa solo taxonomía o también estado/fase/tipo de artefacto?
4. ¿La vista usa el modelo en vivo o los archivos generados en disco?
5. ¿Qué debe mostrar cuando el proyecto tiene errores de validación o está desactualizado?
6. ¿Se acepta JavaScript propio mínimo o se busca una interfaz sin JavaScript?
7. ¿El explorador forma parte del binario `dicc` o será un ejecutable separado?

**Resueltas el 2026-12-05:** web local en Go, público local, filtros de taxonomía y estado, modelo en vivo sin cache, aviso de diagnósticos, JavaScript vanilla mínimo y mismo binario. El detalle está en [`dicc-explorador-visual-plan.md`](dicc-explorador-visual-plan.md).

## 11. Criterios para validar la idea antes de comprometer desarrollo

- Una persona encuentra una ficha por descripción sin conocer la key.
- Desde un resultado llega a la ficha en un click y al origen en otro.
- Puede recorrer toda la taxonomía sin abrir el explorador de archivos.
- Las dependencias se pueden seguir sin volver a buscar.
- Atrás/adelante conserva el contexto.
- Un árbol grande sigue siendo usable y no bloquea la interfaz.

El siguiente paso razonable sería validar esos flujos con un prototipo de una sola pantalla y un proyecto real. **No se propone todavía una implementación completa.**
