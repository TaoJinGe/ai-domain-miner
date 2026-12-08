# AI Domain Miner v1.0.34

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.34)

## Novedades

- «Iniciar minería» primero completa los dominios fallidos, agotados o sin terminar antes de generar nuevos.
- El orden es fijo: puntuar con IA → baja calidad se queda en su pestaña → alta calidad se consulta → clasificación automática.
- Los estados failed/unknown se reencolan al iniciar, sin saltarse fallos anteriores.
- La barra de estado muestra la recuperación pendiente.
- «Continuar» tras una pausa también reintenta lo pendiente.

## Correcciones

- Corregido: se generaban dominios nuevos mientras los fallos históricos se omitían.
- Corregido: los dominios fallidos no volvían a la cola porque su estado no era pending.

## Mejoras

- Solo se generan dominios nuevos cuando no queda backlog.
- Los dominios antiguos de baja calidad se clasifican sin gastar consultas.
- Prueba añadida: los dominios heredados se puntúan antes de generar.
