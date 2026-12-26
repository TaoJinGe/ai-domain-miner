# AI Domain Miner v1.0.43

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.43)

## Novedades

- Todos los dominios reciben una puntuación real; ya no existe el 0.0.
- El incumplimiento de una regla estricta se limita a 3.5 en lugar de 0.

## Correcciones

- Corregidas las puntuaciones forzadas a 0.0 con `qualified: false`.
- Corregidas las dimensiones ausentes que caían a 0.0.
- Corregidas las filas antiguas con 0.0 imposibles de repuntuar.

## Mejoras

- Base de datos v3: los 0.0 heredados se limpian y se encolan.
- Las puntuaciones vacías se muestran como «—».
- Tras actualizar, la acción normal de puntuación los repara.
