# AI Domain Miner v1.0.32

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.32)

## Novedades

- El orden de minado predeterminado ahora es: generar → puntuar con IA → consultar solo los dominios de alta puntuación → clasificar automáticamente.
- La pestaña de puntuación IA solo muestra dominios sin puntuar y sin consultar; los registrados desaparecen de inmediato.
- La pestaña de no disponibles ya no exige umbral de puntuación.
- El umbral de calidad se guarda en la configuración del backend y lo comparten el bucle de minado y los filtros.

## Correcciones

- Corregido: los dominios registrados permanecían en la pestaña de puntuación.
- Corregido: la pestaña de no disponibles omitía dominios registrados por el filtro de puntuación.
- Corregido: la cola de puntuación exigía un dominio registrable e impedía puntuar antes de consultar.

## Mejoras

- Los dominios de baja calidad ya no consumen consultas de registro.
- La pestaña de disponibles también muestra dominios registrables antiguos sin puntuación.
- Los dominios nuevos entran en ambas colas; solo los de alta calidad se consultan tras puntuar.
