# Issues pendientes

## [11.1] Escapes de newline en plain/TOON — resuelto

- Estado: resuelto (2026-12-03).
- Origen: contratest fase 11, riesgo #17.
- Descripción original: plain y TOON escapaban `\`, `"` y tab, pero no newlines en nombres de
  archivo; un path con `\n` rompía el contrato "un registro por línea".
- Decisión: escapar `\`→`\\`, tab→`\t`, newline→`\n` y CR→`\r` en los campos de archivo de
  `ls`, `find`, `get` (Origen), `path`, `keys` (plain y `--tree`) y en TOON cuando el campo va
  entre comillas. Un CRLF se preserva como `\r\n`. `desc` también escapa newline y CR. Los
  diagnósticos de `check`/`index` escapan el path y los newline/CR del mensaje por separado.
  JSON no cambia (`encoding/json` ya escapa).
- Nota: `estado` no puede contener newline porque proviene de una línea de comentario; el caso
  real era `Origin.File`. No se aborda la ambigüedad de `:` dentro del nombre de archivo.
