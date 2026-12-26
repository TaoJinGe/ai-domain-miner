# AI Domain Miner v1.0.49

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.49)

## Novedades

- Botón «Sufijo» junto a los requisitos de minería para elegir qué sufijos generar; por defecto solo `.com`.
- La selección manda: si desmarcas `.com` y dejas `.cc`, todos los dominios generados usan `.cc`.
- El selector tiene prioridad sobre el prompt: si el prompt pide `.cc` pero el selector es `.com`, se usa `.com`.
- 22 sufijos disponibles: `.com .net .org .io .ai .co .us .cc .cn .top .xyz .shop .app .dev .info .vip .biz .me .tv .online .store .club`.

## Correcciones

- Corregido generar `.com` cuando el prompt pedía `.cc`; los nombres con sufijo no permitido se descartan.
- Corregida la ambigüedad cuando el sufijo del prompt choca con el del selector.

## Mejoras

- Se conserva al menos un sufijo; al vaciar todo se mantiene la última selección válida.
- Botón «restablecer a .com».
- Cambiar sufijos pausa la tarea en curso para no mezclar dos conjuntos.
- El prompt indica explícitamente «solo estos sufijos; ignora otros sufijos de los requisitos».
- La UI está en `SuffixPicker.vue` y la escritura en `service_suffix.go`, ambos bajo 300 líneas.
