# Colaborar en Rienda

[English](CONTRIBUTING.md)

Empieza por un cambio pequeño que puedas probar con datos ficticios. Informa de los fallos de seguridad [en privado](SECURITY.es.md). Si el error es de la interfaz, indica el sistema, el idioma, el tema, la versión de la aplicación y los pasos mínimos para reproducirlo. Quita claves, datos personales, nombres de equipos y enlaces de vinculación. Puedes escribir en español o en inglés.

## Estructura

- La lógica usa solo la biblioteca estándar de Go. Los permisos están en `access.go`, las claves en `config.go`, el servidor MCP en `mcp.go` y las interfaces web en `http.go`.
- `bridge.go` transmite líneas JSON por tuberías privadas entre procesos. Cada paquete usa un solo adaptador de `native/` para su escritorio. Swift llama a Accesibilidad en macOS, C# a UI Automation en Windows y Python a AT-SPI en Linux. Los identificadores nativos no deben aparecer en las respuestas MCP.
- `ui/` es el panel compartido y se incluye en el ejecutable al compilar. Cada texto necesita español e inglés, y `tests/strings.cjs` lo comprueba. Los textos de la barra de menús y de la bandeja están en `native/`. No hace falta instalar paquetes de JS.
- La documentación de usuario está en los dos idiomas. Los archivos terminados en `.es.md` son la versión en español. Actualiza ambos en el mismo cambio.
- `cmd/rienda-tasks/` contiene la cola de macOS, el servidor MCP por stdio y el generador de PDF. `native/mac/TaskPanel.swift` usa el mismo ejecutable que los clientes de terminal. La cola se gestiona por separado del acceso a ventanas.
- `network.go` gestiona la ruta opcional de Tailscale Serve. `qr.go` genera en local los códigos de vinculación. `scripts/art.go` dibuja el nudo.

## Comprobaciones locales

Usa Go 1.24 o posterior y Node. Desde la raíz del repositorio puedes ejecutar las mismas comprobaciones que GitHub (en Windows, usa Git Bash). El segundo comando requiere un sistema compatible con el detector de carreras de Go.

```sh
./scripts/check.sh
go test -race -count=2 ./...
```

El primer comando incluye `tests/docs.cjs`. Comprueba sin conexión los enlaces internos, las imágenes, los nombres de las descargas, las configuraciones de ejemplo en ambos idiomas y la documentación de las herramientas MCP. GitHub también ejecuta el detector de carreras en macOS y Linux para cubrir la cola y el núcleo.

Si tienes ShellCheck, actionlint y jscpd en tu PATH, `./scripts/check.sh --audit` también revisa los scripts de shell, los flujos de GitHub y los bloques duplicados en el código versionado. Para medir las asignaciones de memoria con 200 controles y un JPEG de prueba a 1080p, ejecuta el siguiente comando en el mismo equipo antes y después de un cambio.

```sh
go test -run '^$' -bench 'ReadControls|PrepareFrame' -benchmem -count=3 .
```

La prueba siguiente es opcional. Crea en memoria un escritorio simulado y un panel local temporal, sin acceso a aplicaciones reales. Abre la primera dirección local en un perfil desechable del navegador. Contiene un código de un solo uso, así que no copies el registro en una incidencia. La prueba termina a los cuatro minutos o al salir desde Ajustes.

```sh
RIENDA_TEST_UI=1 go test -v -run '^TestPanelFixture$' -count=1 .
```

Añade `RIENDA_TEST_COMPANION=1` para probar la página del móvil en otro contexto del navegador del mismo equipo. Recorre los permisos en local y no inicia Tailscale.

## Crear un paquete

Todos los scripts escriben en `dist/`. El flujo público compila y comprueba el protocolo en cada sistema. Las pruebas de interfaz nativa deben hacerse en escritorios desechables, sin ventanas sensibles.

### macOS

Usa Xcode con un SDK de macOS 14 o posterior, Swift, Go y las herramientas de línea de comandos. La aplicación une los binarios arm64 y x86_64. Las compilaciones locales llevan una firma ad hoc.

```sh
./scripts/package-macos.sh
```

Para probar las seis herramientas de Tasks desde el DMG montado, sustituye la ruta si el volumen se llama de otra manera. La prueba usa una carpeta de usuario temporal. Crea y cancela encargos, vuelve a conectar por MCP, ejecuta las pruebas del núcleo y compara la vista previa con el PNG guardado.

```sh
python3 tests/tasks_smoke.py /Volumes/Rienda/Rienda.app/Contents/Helpers/rienda-tasks
```

Para una distribución firmada, quien mantiene el proyecto puede poner en `RIENDA_SIGN_IDENTITY` una identidad Developer ID Application. Envía la imagen de disco firmada al servicio de notarización de Apple con tus propias credenciales. Antes de publicarla, adjunta y valida el resultado, verifica la aplicación montada y comprueba el DMG con Gatekeeper. Consulta la [guía de distribución de Apple](https://developer.apple.com/documentation/xcode/packaging-mac-software-for-distribution). No guardes credenciales ni certificados en Git.

### Windows

Usa Windows x64 con Go, PowerShell y .NET Framework 4.8. Este script crea la aplicación de bandeja y el ZIP portátil:

```powershell
./scripts/package-windows.ps1
```

Define `RIENDA_TEST_WINDOWS=1` solo en una sesión interactiva dedicada a pruebas. Con esa variable se usa una ventana ficticia de Windows Forms. Si Windows indica que el escritorio está bloqueado, la prueba comprueba el rechazo e informa de las acciones omitidas.

### Linux

Compila en Linux con Go. Si está disponible `dpkg-deb`, el script crea un DEB además del archivo portátil. Para la prueba nativa, usa un sistema desechable con GTK 3, AT-SPI, D-Bus, Xvfb y Python 3.

```sh
./scripts/package-linux.sh amd64
./scripts/package-linux.sh arm64
dbus-run-session -- xvfb-run -a /usr/bin/python3 tests/linux_smoke.py
```

## Antes de proponer un cambio

Prueba permisos de lectura y de control, solicitudes rechazadas y caducadas, la reutilización de referencias, la pausa, la revocación y la salida. Confirma que Actividad no guarda claves, títulos ni textos. La elección de la ventana debe quedar siempre en manos de una persona. No añadas alternativas basadas en entrada directa, comandos arbitrarios o un servidor sin autenticación. Indica los sistemas que no hayas podido probar.

## Preparar una versión

1. Actualiza la versión en `config.go`, `cmd/rienda-tasks/main.go`, `native/mac/Info.plist` y `native/windows/rienda.manifest`. Incrementa también `CFBundleVersion`. Las pruebas del núcleo y el empaquetado de macOS comprueban que las versiones coinciden.
2. Crea un borrador de GitHub para el commit exacto de `main` que haya pasado las pruebas. Ejecuta **Attach desktop packages** con la etiqueta del borrador para añadir los paquetes de Windows y Linux.
3. Añade el DMG de Mac firmado y notarizado. Descarga los seis paquetes del borrador y verifícalos. Genera `SHA256SUMS.txt` a partir de esos archivos, conserva una copia local y adjúntalo al borrador antes de publicar.

## Verificar las descargas públicas

Una vez publicada la versión, se puede ejecutar **Verify public downloads** en la rama principal con la etiqueta publicada y el SHA-256 del archivo de sumas local. La prueba descarga los paquetes públicos sin credenciales, valida las sumas antes de usarlos, contrasta la versión de cada ejecutable del núcleo con la etiqueta y los ejecuta en cinco máquinas desechables de GitHub.

En macOS también se evalúa la imagen firmada y se abre el panel incluido en una vista WebKit de prueba, sin pedir Accesibilidad. En Windows se inicia la aplicación de bandeja. En Linux solo se maneja una ventana GTK aislada a través del servidor MCP publicado. Estas pruebas no activan Tailscale ni tocan un escritorio personal.
