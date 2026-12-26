# AI Domain Miner v1.0.50

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.50)

## Novedades

- Campo «Longitud» junto a los requisitos: mín–máx, por ejemplo 4–4 obliga prefijos de 4 caracteres.
- «Cuatro caracteres», «4 位» o «4 letras» en el prompt se convierten en longitud fija.
- Si ajustas la longitud a mano, manda sobre la longitud escrita en el prompt.

## Correcciones

- Corregido generar nombres de 10–13 caracteres cuando se pedían prefijos de 4.
- Corregida la regla de longitud meramente informativa; las propuestas fuera de rango se descartan.

## Mejoras

- Con longitud fija el prompt indica «exactamente N caracteres».
- Cambiar la longitud pausa la tarea en curso.
- El analizador acepta números arábigos y chinos (四、十、十四、二十) y vive en `length_hint.go`.
- La lógica se movió a `useGenerationLimits`, manteniendo el archivo principal bajo 300 líneas.
