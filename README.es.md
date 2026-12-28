<h1 align="center"><img src="assets/rienda.png" width="48" height="48" align="center" alt=""> Rienda</h1>

<p align="center">
  <strong>Deja los clics a tu agente de IA.</strong><br>
  Elige una ventana. Tu agente puede escribir, pulsar botones, desplazarse y comprobar el resultado por MCP.
</p>

<p align="center">
  <a href="#instalar"><strong>Descargar</strong></a> &nbsp;·&nbsp;
  <a href="docs/clients.es.md">Conectar un agente</a> &nbsp;·&nbsp;
  <a href="#trabajar-desde-otro-equipo">Acceso remoto</a> &nbsp;·&nbsp;
  <a href="docs/tasks.es.md">Tareas en Mac</a> &nbsp;·&nbsp;
  <a href="README.md"><strong>English</strong></a>
</p>

![Rienda en macOS. Un cliente MCP escribe «Revisar el presupuesto» en Faro, pulsa Añadir y comprueba que la lista tiene tres tareas.](docs/rienda-es.gif)

<p align="center"><sub>Sesión MCP real en un Mac mini. Faro es una <a href="tests/Faro.swift">app de ejemplo</a> con datos ficticios. <a href="docs/clients.es.md#reproducir-la-demo">Reproducir la demo</a></sub></p>

Rienda es un servidor [MCP](https://modelcontextprotocol.io/) de código abierto para **macOS, Windows y Linux**. Conecta [Codex](docs/clients.es.md#codex), [Claude Code](docs/clients.es.md#claude-code), [T3 Code](docs/clients.es.md#t3-code) u otro cliente compatible por HTTP o stdio. Funciona en tu equipo sin cuenta de Rienda.

## Qué puedes encargarle

- **Organizar un proyecto.** «Añade “Revisar el presupuesto” si falta. Comprueba que no se ha duplicado».
- **Corregir un borrador.** «Corrige la errata del título, deja el resto como está y léeme cómo queda».
- **Revisar una lista larga.** «Recorre las tareas de la lista y dime cuáles no tienen fecha de entrega».

Elige una ventana y concede **Solo lectura** o **Leer y controlar**. El agente trabaja con los controles accesibles de la aplicación y puede comprobar cada cambio antes de continuar. Pulsa **Detener** en cualquier momento para cortar el acceso.

## Instalar

| Sistema | Descarga | Primer inicio |
| --- | --- | --- |
| macOS 14 o superior | [DMG universal para Apple Silicon e Intel](https://github.com/josete734/rienda/releases/latest/download/Rienda-macOS-universal.dmg) | Con firma de desarrollador y notarización de Apple. Arrastra Rienda a Aplicaciones y ábrela desde allí. |
| Windows 10 y 11 de 64 bits | [ZIP para x64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Windows-x64.zip) | Extrae la carpeta completa y abre `Rienda.exe`. Conserva `Runtime` junto al ejecutable. Esta beta de Windows está sin firmar. |
| Debian y Ubuntu | [DEB x64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.deb) · [DEB ARM64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.deb) | Instala el paquete y abre Rienda desde el menú de aplicaciones. |
| Otras distribuciones | [Archivo x64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.tar.gz) · [Archivo ARM64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.tar.gz) | Descomprime y ejecuta `./rienda` desde la carpeta extraída en tu sesión gráfica. |

[Sumas SHA-256](https://github.com/josete734/rienda/releases/latest/download/SHA256SUMS.txt) · [Todas las versiones](https://github.com/josete734/rienda/releases)

En Windows y Linux el panel se abre en el navegador. Si cierras la pestaña, Rienda sigue activa. Para volver, usa la bandeja del sistema en Windows o abre Rienda de nuevo en Linux. Para cerrar el servicio elige **Ajustes → Salir de Rienda**.

## Pruébalo con tu agente

1. Abre **Conectar agente**, elige tu cliente y [configura MCP](docs/clients.es.md). Guarda la clave como secreto en el cliente. Rienda solo la muestra una vez.
2. Abre una sesión nueva con tu agente y pega este encargo.

   > Usa Rienda para pedir control de la ventana de prueba. Escribe «Todo listo» en Note, vuelve a leer y pulsa Light si está apagada. Comprueba el texto y la luz y cierra el acceso.

3. Pulsa **Usar la ventana de prueba → Permitir**. La nota y la luz son parte de Rienda. Tus ventanas reales quedan fuera de la prueba.

| Tú autorizas una ventana | El agente hace el trabajo |
| --- | --- |
| ![Permiso de lectura y control de la ventana de prueba](docs/revisar.png) | ![Luz encendida, nota Todo listo, botón Detener y actividad reciente](docs/sharing-es.png) |

<details>
<summary>Ver el inicio y los seis encargos que puedes copiar</summary>

![Conexión, duración y permisos de solo lectura](docs/inicio.png)
![Encargos para copiar en el agente](docs/examples-es.png)

</details>

## Trabajar desde otro equipo

Abre Rienda donde tienes las aplicaciones y conecta el agente del otro ordenador por [HTTPS en tu red privada de Tailscale](docs/clients.es.md#desde-otro-equipo-o-desde-el-móvil). Si vinculas el móvil, puedes elegir ventanas, aprobar solicitudes y detener el acceso a distancia.

- **Duración de la ventana.** Por defecto son 5 minutos, con cierre tras 2 minutos de inactividad. Antes de autorizar, elige **∞ → Hasta que lo detengas** para quitar ambos límites en las próximas ventanas. El agente puede cerrar el acceso al terminar.
- **Vinculación del móvil.** Dura 8 horas por defecto. Marca **Hasta desvincular** antes de generar el QR para mantenerla. Cerrar la pestaña conserva el vínculo. Las solicitudes y los QR sin usar caducan en 2 minutos.
- **Bloqueo del equipo.** En macOS y Windows corta el acceso a la ventana y la vinculación sin límite. Salir de Rienda también cierra ambos. En Linux la detección de bloqueo depende del escritorio. Detén el acceso antes de ausentarte.

### Dejar tareas en el Mac bloqueado

Abre **Rienda → Tareas en segundo plano** en la barra de menús. [Conecta el servidor MCP de Rienda Tasks](docs/tasks.es.md#usarlo-desde-un-agente) para crear informes PDF, ejecutar las pruebas de Rienda o lanzar Atajos autorizados. Prueba con este encargo.

> Convierte mis notas en un PDF, dame el identificador y enséñame la vista previa cuando termine.

La cola sigue trabajando con la pantalla bloqueada mientras el Mac esté despierto y la sesión iniciada. **Pausar todo** cancela los encargos. Para trabajar en una ventana, desbloquea el equipo y vuelve a autorizarla.

## Compatibilidad

Rienda usa Accesibilidad en macOS, UI Automation en Windows y AT-SPI en Linux. La app tiene que exponer los controles que quieres usar. Algunos juegos, lienzos y ventanas con privilegios pueden quedar fuera. El agente carece de ratón y teclado globales y de acceso a la terminal a través de Rienda.

**Las imágenes son opcionales.** En macOS y Windows puedes permitir también capturas de la ventana elegida. El modo independiente Solo imágenes conserva su límite de tiempo y permite compartir una imagen revisada o una fuente en directo sin dar control. Consulta [las diez herramientas MCP](docs/clients.es.md#secuencia-de-herramientas).

<details>
<summary>Requisitos del sistema y privacidad</summary>

- **macOS** requiere Accesibilidad para ventanas reales y Grabación de pantalla para capturas nativas. Concede tú los permisos en Ajustes del Sistema.
- **Windows** usa .NET Framework 4.8 como usuario normal.
- **Linux** necesita un escritorio gráfico con AT-SPI 2, Python 3.9+ del sistema, `libatspi.so.0` y `xdg-open`. Para tareas visuales, usa el selector del navegador o pega una imagen.

Cada agente tiene una clave revocable para acceso local o de red privada. La dirección MCP local es `http://127.0.0.1:47822/mcp`. Mantén las claves y las ventanas sensibles fuera del alcance del agente. Una acción puede tener efectos fuera de la ventana. Detener no deshace un clic ya enviado. El cliente puede enviar al proveedor del modelo la información compartida.

</details>

[Seguridad](SECURITY.es.md) · [Compilar y probar](CONTRIBUTING.es.md) · [Decisiones de diseño](docs/related-projects.es.md) · [Licencia MIT](LICENSE)
