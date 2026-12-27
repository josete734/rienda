<p align="center">
  <img src="assets/rienda.png" width="92" alt="">
</p>

<h1 align="center">Rienda</h1>
<p align="center"><strong>Una ventana para tu agente. Tú eliges cuál y por cuánto tiempo.</strong></p>
<p align="center">
  <a href="https://github.com/josete734/rienda/releases/latest">Descargar</a> ·
  <a href="README.md">English</a> ·
  <a href="docs/clients.md">Conexión MCP</a> ·
  <a href="SECURITY.md">Seguridad</a>
</p>

![Inicio de Rienda sin ventanas compartidas y con el límite de cinco minutos](docs/inicio.png)

Rienda permite que un agente de IA lea texto, pulse botones o sustituya el contenido de un campo en una ventana de tu ordenador. Funciona con clientes compatibles con [MCP](https://modelcontextprotocol.io/) por HTTP. Tú revisas la tarea, eliges la ventana y decides qué puede hacer.

Todo el panel funciona en tu equipo, sin cuenta de Rienda, telemetría ni extensiones. Necesitas tu propio cliente de IA. **Es una beta. Empieza por la ventana de prueba.**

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

1. Pulsa **Probar**, acepta la solicitud simulada y verás encenderse una luz. Pulsa **Terminar prueba**.
2. En **Conectar agente**, elige T3 Code, Codex, Claude Code u otro cliente y crea la conexión. Copia los datos en sus ajustes de MCP. Guarda la clave como secreto en el cliente. Solo podrás copiarla en ese momento.
3. Abre una sesión nueva con tu agente y pídele lo siguiente.

   > Usa Rienda para encender la luz de prueba. Solicita permiso de control, espera a que yo elija la ventana, comprueba que la luz está encendida y finaliza el acceso.

4. En Rienda pulsa **Usar la ventana de prueba → Permitir**. El agente podrá actuar sobre la lámpara sin enumerar tus aplicaciones.

Para probar con una aplicación real, abre una nota sin datos sensibles y pide al agente que la lea. Pulsa **Elegir ventana**, selecciona la nota y deja el permiso en **Solo lectura**.

## Quién puede hacer qué

Cada agente tiene una clave revocable que solo funciona en el equipo local o en la red privada, según lo que elijas al crearla. El servidor MCP escucha en `http://127.0.0.1:47822/mcp`. Con la clave, un agente puede solicitar acceso. Tú decides si lo concedes y eliges la ventana. Solo puede haber una solicitud o sesión a la vez.

- **Solo lectura** impide pulsar botones o editar texto. Puedes reducir una petición de control a lectura.
- **Duración máxima** permite elegir 2, 5, 10 o 15 minutos. El acceso termina antes si transcurren dos minutos sin operaciones correctas en la ventana.
- **Detener** cierra el permiso actual. **Pausar** también bloquea nuevas solicitudes. Ninguna de las dos acciones revierte lo que ya se envió a la aplicación.
- **Acceso remoto** viene desactivado. Si ya tienes Tailscale, puedes habilitar MCP por HTTPS en tu red privada y vincular el móvil por QR para revisar solicitudes. El panel de administración permanece en el ordenador.
- **Actividad** guarda en memoria los últimos eventos sin los títulos de las ventanas ni el texto de los campos.

## Compatibilidad y límites

En macOS, concede tú mismo el permiso de Accesibilidad para utilizar ventanas reales. No hace falta grabar la pantalla. En Windows, Rienda usa UI Automation y .NET Framework 4.8 con tu usuario habitual. En Linux hace falta un escritorio con AT-SPI 2 operativo, `/usr/bin/python3` 3.9 o posterior, `libatspi.so.0` y `xdg-open`.

Rienda trabaja con los controles que cada aplicación expone a las tecnologías de asistencia. Los juegos, lienzos y algunos componentes personalizados pueden no devolver contenido útil. No ofrece ratón global, pulsaciones de teclado, comandos, lectura de archivos ni capturas de pantalla.

**Un botón puede producir efectos fuera de la ventana elegida.** Evita compartir terminales, contraseñas, chats privados, compras o ajustes de administrador. Tu cliente de IA puede enviar el contenido compartido a su proveedor. Revisa sus condiciones y la [guía de seguridad](SECURITY.md).

[Guía de clientes y red privada](docs/clients.md) · [Compilar y colaborar](CONTRIBUTING.md) · [Licencia MIT](LICENSE) · [Otros proyectos y decisiones de diseño](docs/related-projects.md)
