# AI Domain Miner v1.0.36

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.36)

## Novedades

- La pestaña «baja calidad» pasa a llamarse «puntuación baja».
- Nuevo botón «repuntuar ceros» para volver a puntuar dominios con 0.0.

## Correcciones

- Corregidos los 0.0 cuando el modelo devuelve las seis dimensiones planas o bajo `dimensions`.
- Compatibilidad con matrices de dimensiones y el campo antiguo `score`.

## Mejoras

- Las dimensiones se limitan a 0–10.
- Las puntuaciones bajas siguen sin consultar registro.
- Los ceros se pueden reparar sin regenerar dominios.
