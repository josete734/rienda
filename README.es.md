<p align="center">
  <img src="assets/rienda.png" width="92" alt="">
</p>

<h1 align="center">Rienda</h1>
<p align="center"><strong>Tu agente puede ver la pantalla. Tú decides qué puede hacer.</strong></p>
<p align="center">
  <a href="https://github.com/josete734/rienda/releases/latest">Descargar</a> ·
  <a href="README.md">English</a> ·
  <a href="docs/clients.es.md">Conectar un agente</a> ·
  <a href="SECURITY.es.md">Seguridad</a> ·
  <a href="CONTRIBUTING.es.md">Compilar</a>
</p>

<p align="center">
  <a href="https://github.com/josete734/rienda/actions/workflows/checks.yml"><img alt="Desktop checks" src="https://github.com/josete734/rienda/actions/workflows/checks.yml/badge.svg"></a>
  <a href="https://github.com/josete734/rienda/releases/latest"><img alt="GitHub release" src="https://img.shields.io/github/v/release/josete734/rienda?color=cb481d"></a>
  <a href="LICENSE"><img alt="MIT" src="https://img.shields.io/badge/license-MIT-285846"></a>
</p>

![Vista previa de una captura antes de compartirla con T3 Code](docs/vision-es.png)

**Rienda conecta tu escritorio con un agente [MCP](https://modelcontextprotocol.io/).** Puedes enseñarle un gráfico, pedirle que localice una opción o darle permiso para corregir un campo. Tú eliges la fuente, el tiempo y si puede actuar.

El panel funciona en macOS, Windows y Linux. Conecta T3 Code, Codex, Claude Code u otro cliente por HTTP o stdio. No necesitas una cuenta de Rienda ni una extensión. El cliente de IA puede enviar lo compartido a su proveedor.

## Prueba una tarea

| Pídele al agente | Tú decides | Qué recibe |
| --- | --- | --- |
| «¿Qué día aumentó más la distancia?» | Comparte una foto del gráfico. | Una imagen fija y los recortes que pida. |
| «Compara el diseño antes y después de cambiar el tamaño» | Autoriza capturas en directo de una ventana o pantalla. | Una imagen por petición durante la sesión. |
| «Localiza la opción de exportación» | Elige la ventana y solo lectura. | Los controles accesibles y sus valores. |
| «Enciende la luz y comprueba el resultado» | Concede control en la ventana de prueba. | Puede buscar el interruptor, pulsarlo y verificar el cambio. |

### Lo que recibe el modelo

Estas imágenes salieron de dos llamadas reales a `screenshot` con datos de ejemplo. La primera muestra la semana completa. En la segunda se ve el salto de **14 a 32 km** entre el viernes y el sábado.

| Imagen compartida · 1080 × 520 | Recorte · 412 × 352 |
| --- | --- |
| ![Siete días de trayectos en bici](docs/grafico.jpg) | ![Detalle de viernes a domingo](docs/detalle.jpg) |

En **Ejemplos** hay seis tareas listas para copiar. [Ver el flujo MCP y los argumentos de las diez herramientas](docs/clients.es.md#secuencia-de-herramientas).

## Descargar e instalar

| Sistema | Descarga | Primer inicio |
| --- | --- | --- |
| macOS 14 o superior | [DMG universal para Apple Silicon e Intel](https://github.com/josete734/rienda/releases/latest/download/Rienda-macOS-universal.dmg) | Arrastra Rienda a Aplicaciones y ábrela. Puedes volver al panel desde la barra de menús. |
| Windows 10 y 11 de 64 bits | [ZIP para x64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Windows-x64.zip) | Extrae la carpeta completa y abre `Rienda.exe`. Conserva `Runtime` junto al ejecutable. Esta beta de Windows está sin firmar. |
| Debian y Ubuntu | [DEB x64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.deb) · [DEB ARM64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.deb) | Instala el paquete y abre Rienda desde el menú de aplicaciones. |
| Otras distribuciones | [Archivo x64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-amd64.tar.gz) · [Archivo ARM64](https://github.com/josete734/rienda/releases/latest/download/Rienda-Linux-arm64.tar.gz) | Descomprime y ejecuta `./rienda` desde la carpeta extraída en tu sesión gráfica. |

[Sumas SHA-256](https://github.com/josete734/rienda/releases/latest/download/SHA256SUMS.txt) · [Todas las versiones](https://github.com/josete734/rienda/releases)

En Windows y Linux el panel se abre en el navegador. Si cierras la pestaña, Rienda sigue activa. Para volver, usa la bandeja del sistema en Windows o abre Rienda de nuevo en Linux. Para cerrar el servicio elige **Ajustes → Salir de Rienda**.

## Primera prueba

1. Abre Rienda y pulsa **Probar**. Acepta la solicitud simulada y verás encenderse una luz. En este paso no interviene ningún agente. Pulsa **Terminar prueba**.
2. En **Conectar agente**, elige T3 Code, Codex, Claude Code u otro cliente y crea la conexión. Copia los datos en sus ajustes de MCP. Guarda la clave como secreto en el cliente. Solo podrás copiarla en ese momento.
3. Abre una sesión nueva con tu agente y pídele lo siguiente.

   > Usa Rienda para encender la luz de prueba. Solicita permiso de control, espera a que yo elija la ventana, comprueba que la luz está encendida y finaliza el acceso.

4. En Rienda pulsa **Usar la ventana de prueba → Permitir**. El agente podrá actuar sobre la lámpara sin enumerar tus aplicaciones.

Para probar con una aplicación real, abre una nota sin datos sensibles y pide al agente que la lea. Pulsa **Elegir ventana**, selecciona la nota y deja el permiso en **Solo lectura**.

## Quién puede hacer qué

| Elige una ventana | Sigue la sesión |
| --- | --- |
| ![Notas seleccionada en solo lectura](docs/revisar.png) | ![Actividad, capturas entregadas y botón Detener](docs/sharing-es.png) |

<details>
<summary>Ver el inicio y los seis ejemplos</summary>

![Pantalla de inicio](docs/inicio.png)
![Ejemplos de tareas para copiar](docs/examples-es.png)

</details>

**Las imágenes se autorizan en el ordenador.** Puedes pegar o elegir una imagen, o seleccionar una fuente para previsualizarla. Por defecto se comparte una sola imagen. Si eliges **Capturas en directo**, el agente podrá pedir imágenes nuevas hasta que se cierre la sesión. En pantalla completa se pueden ver avisos, contraseñas y otras ventanas. Cierra el contenido privado antes de compartir.

En modo visual el agente solo recibe imágenes. Para actuar, debe solicitar una ventana en modo de control. En macOS y Windows también puedes marcar la casilla de capturas de esa ventana. El móvil puede detener las sesiones visuales y rechazar solicitudes.

Cada agente tiene una clave revocable que solo funciona en el equipo local o en la red privada, según lo que elijas al crearla. El servidor MCP escucha en `http://127.0.0.1:47822/mcp`. Con la clave, un agente puede solicitar acceso. Tú decides si lo concedes y qué compartes. Solo puede haber una solicitud o sesión a la vez.

- **Solo lectura** impide pulsar botones, desplazar contenido o editar texto. Puedes reducir una petición de control a lectura.
- **Duración máxima** permite elegir 2, 5, 10 o 15 minutos. El acceso termina antes si transcurren dos minutos sin operaciones correctas en la ventana.
- **Detener** cierra el permiso actual. **Pausar** también bloquea nuevas solicitudes. Ninguna de las dos acciones revierte lo que ya se envió a la aplicación.
- **Bloquear el equipo** en macOS o Windows corta el acceso y rechaza solicitudes nuevas. Al desbloquearlo se vuelven a aceptar, salvo que hubieras pausado Rienda tú.
- **Las solicitudes sin respuesta** caducan a los dos minutos. El panel indica qué agente pedía permiso, y Actividad lo registra, para que puedas decirle que lo intente de nuevo. En macOS, el panel se mantiene por encima de las demás ventanas mientras haya una solicitud en espera.
- **Acceso remoto** viene desactivado. Si ya tienes Tailscale, puedes habilitar MCP por HTTPS en tu red privada y vincular el móvil por QR para revisar solicitudes. El panel de administración permanece en el ordenador.
- **Actividad** guarda en memoria los últimos eventos sin los títulos de las ventanas ni el texto de los campos.

## Compatibilidad y límites

Rienda trabaja con los controles que cada aplicación expone a las tecnologías de asistencia. Los juegos, lienzos y algunos componentes personalizados pueden no devolver contenido útil. El modo visual permite inspeccionarlos. El control requiere elementos accesibles. No hay ratón ni teclado global, comandos ni acceso al sistema de archivos.

**Un botón puede producir efectos fuera de la ventana elegida.** Evita compartir terminales, contraseñas, chats privados, compras o ajustes de administrador. Lee el [modelo de seguridad](SECURITY.es.md) antes de conceder control.

- **macOS** usa Accesibilidad. Para compartir ventanas reales, concede tú el permiso en Ajustes del Sistema. Para capturas nativas también necesitas Grabación de pantalla. Compartir una imagen desde un archivo no requiere ese permiso.
- **Windows** usa UI Automation y .NET Framework 4.8 con tu usuario habitual. Las ventanas protegidas o abiertas como administrador pueden no estar disponibles.
- **Linux** usa AT-SPI 2 con Python 3.9 o posterior del sistema, `libatspi.so.0` y `xdg-open`. El resultado depende del escritorio, del bus de accesibilidad y de cada aplicación. Para las capturas usa el selector de pantalla del navegador o pega una imagen.

La aplicación y su documentación están en español e [inglés](README.md). Tu cliente MCP o tu modelo pueden enviar el contenido compartido a su proveedor. Revisa sus condiciones y usa un perfil de escritorio aparte para experimentar.

[Guía de clientes y red privada](docs/clients.es.md) · [Compilar y colaborar](CONTRIBUTING.es.md) · [Licencia MIT](LICENSE) · [Otros proyectos y decisiones de diseño](docs/related-projects.es.md)
