# AI Domain Miner v1.0.51

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.51)

## Novedades

- En Windows el actualizador descarga el instalador; «Ejecutar instalador» abre el asistente y puedes cerrar la app mientras termina.
- Los instaladores llevan firma Ed25519 y se verifican con SHA-256 y firma antes de ejecutarse.

## Correcciones

- Corregido el fallo `api 403 API rate limit exceeded`: la comprobación y descarga usan las URL públicas de Releases y no consumen la cuota de 60 peticiones por hora.
- Corregidos los fallos en IP compartida y NAT de operador.
- Corregida la falta de firma del instalador, que forzaba el archivo portable.

## Mejoras

- Ya no se usa `api.github.com`; solo `SHA256SUMS.txt` y su `.sig`.
- Se prefiere el instalador; si falta firma se usa el portable.
- Los bytes descargados se verifican de nuevo y se borran si fallan.
- La app se cierra al iniciar el instalador.
- Las versiones se comparan segmento a segmento.
