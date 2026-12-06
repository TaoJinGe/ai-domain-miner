# AI Domain Miner / AI 域名挖掘器

<p align="center">
  <a href="README.md">简体中文（predeterminado）</a> ·
  <a href="README.en.md">English</a> ·
  <strong>Español</strong> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

> Idioma predeterminado de la documentación: **chino simplificado**. Las traducciones pueden quedar desactualizadas; el README en chino es la referencia autorizada.

Herramienta de escritorio para Windows / macOS / Linux que genera dominios a partir de una descripción en lenguaje natural, consulta su disponibilidad mediante Alibaba Cloud CheckDomain y evalúa los dominios registrables con IA.

![Ventana principal](docs/screenshot-main.png)

## Características

- Prompt en lenguaje natural → generación por IA → validación/normalización en Go → deduplicación del historial → consulta en Alibaba Cloud → puntuación por IA → ciclo continuo.
- SDK oficial de Alibaba Cloud CheckDomain con grupo de trabajadores, limitador QPS global, tiempos de espera, reintentos y pausa ante errores fatales.
- Solo se puntúan los dominios registrables (0–10), con significado en chino, motivo, puntos débiles y revisión independiente opcional.
- SQLite con paginación, cinco vistas de resultados, búsqueda/filtro/orden, selección múltiple y copia/exportación/consulta/repuntuación por lotes.
- Importación y exportación TXT/CSV/XLSX, copia de seguridad ZIP completa y restauración con copia previa automática.
- Bandeja del sistema, políticas de cierre/minimización, suspensión diferida, inicio automático e instancia única.
- Presets de proveedores: MiniMax, OpenAI, DeepSeek, Qwen, Moonshot y endpoints compatibles personalizados.
- Las claves API solo se guardan en Windows Credential Manager / macOS Keychain; nunca en logs, copias o frontend.
- Actualizaciones desde GitHub Releases con verificación SHA-256 + Ed25519 y conservación de datos.

## Descarga

Última versión estable:

https://github.com/TaoJinGe/ai-domain-miner/releases/latest

- Windows x64: instalador (recomendado; ruta predeterminada `C:\Program Files (x86)\AI Domain Miner`, requiere administrador; chino predeterminado, inglés disponible) o ZIP portátil.
- Windows ARM64: instalador o ZIP portátil.
- macOS Universal: DMG o ZIP.
- Linux x64: extraer el `tar.gz` y ejecutar `ai-domain-miner`.

Requisitos: Windows 10/11 x64 + WebView2; macOS 12+; Linux GTK4 / WebKitGTK 6.0.

## Compilación

```bash
wails3 dev
wails3 build

go test ./...
cd frontend && npm run typecheck && npm run build
```

Consulta [README.md](README.md) (chino simplificado) y [AGENTS.md](AGENTS.md) para las instrucciones completas de desarrollo, publicación, firma e índices.

## Seguridad y limitaciones

- Solo se usa la API CheckDomain de Alibaba Cloud; no se compran ni registran dominios automáticamente.
- Las puntuaciones de IA son evaluaciones subjetivas de marca, no valor de mercado real ni estado de registro.
- Descarga solo desde Releases de este repositorio; los paquetes se verifican con SHA-256 y Ed25519.
- Windows Authenticode y Apple Developer aún no están configurados; pueden aparecer avisos de SmartScreen o Gatekeeper.
- macOS y Linux se compilan en GitHub Actions; falta una regresión completa en dispositivos físicos.

## Licencia

MIT
