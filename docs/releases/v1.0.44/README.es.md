# AI Domain Miner v1.0.44

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.44)

## Novedades

- La puntuación es totalmente del modelo (0–10); no se impone ninguna nota fija.
- Flujo fijo: generar → puntuar → clasificar → consulta de registro → verificación → disponible/no disponible.

## Correcciones

- Eliminado el suelo de 3.5 de v1.0.43, que sobrescribía el criterio del modelo.
- El incumplimiento de reglas estrictas ya no cambia la nota.
- Las dimensiones ausentes no guardan 0; el dominio queda en cola.

## Mejoras

- Clasificación solo por nota: ≥ umbral → consulta de registro, menor → baja puntuación.
- Las verificaciones solo usan dominios de nota alta.
- Los ceros heredados se limpian en la migración v3.
