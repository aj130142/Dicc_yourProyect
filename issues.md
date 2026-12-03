# Issues pendientes

## [11.1] Escapes de newline en plain/TOON

- Estado: pendiente
- Origen: contratest fase 11, riesgo #17.
- Descripción: plain y TOON escapan `\`, `"` y tab, pero no newlines en nombres de archivo ni
  estados. Un path con `\n` rompería el contrato "un registro por línea".
- Spec: §10.1/§10.3 solo exigen escapar `\`, `"` y tab; no definen newlines.
- Decisión pendiente: escapar `\n` como `\n` (backslash + n), o documentar que paths/estados no
  pueden contener newlines.
