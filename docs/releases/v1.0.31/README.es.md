# AI Domain Miner v1.0.31

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.31)

## Novedades

- Se unificaron “puntuación por lotes” y “puntuación de la página actual” en un solo botón “Puntuación IA de dominios”.
- Puntúa todos los dominios sin puntuar en bucle, hasta 200 por lote y 10 por solicitud, hasta completar y clasificar.
- Muestra el progreso por lotes; “Detener puntuación” cancela el bucle y la solicitud en curso.
- Se detiene tras dos lotes sin progreso para evitar consumo innecesario de tokens.

## Correcciones

- Se eliminaron los botones de puntuación duplicados.
- Ya no hace falta separar página actual y todos los dominios.

## Mejoras

- Los dominios puntuados se clasifican en consulta, baja calidad, disponible o no disponible.
- Se mantienen la puntuación estricta, revisión, umbral de calidad, exportación y copia.
