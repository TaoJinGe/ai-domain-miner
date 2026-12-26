# AI Domain Miner v1.0.33

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Volver a la versión oficial](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.33)

## Novedades

- Las llamadas a la IA y a Alibaba Cloud reintentan un número limitado de veces ante errores de cuota o frecuencia.
- Tras el umbral configurado de errores consecutivos, la tarea se pausa automáticamente para que una ejecución desatendida no siga consumiendo cuota.
- El motivo se muestra en la barra de estado.
- La pausa no se reanuda sola; al pulsar «Continuar» se retoma el progreso guardado.

## Correcciones

- Corregido el bucle infinito cuando las API seguían fallando.
- Corregido: una puntuación correcta reiniciaba el contador de fallos de Alibaba Cloud y ocultaba errores repetidos.

## Mejoras

- El contador de fallos es común a todas las fases y solo se reinicia tras una ronda limpia.
- Los fallos transitorios siguen reintentando con espera.
- Se mantiene puntuar antes de consultar y no consultar dominios de baja calidad.
