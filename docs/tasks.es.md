# Dejar encargos con el Mac bloqueado

[English](tasks.md) · [Volver a Rienda](../README.es.md)

Para trabajar en una ventana de tu sesión, entra desde el otro Mac con [Compartir Pantalla de Apple](https://support.apple.com/es-es/guide/mac-help/-mh14066/mac), inicia sesión y autoriza la ventana en Rienda. En modo [Alto rendimiento](https://support.apple.com/es-es/guide/mac-help/mchl1883115d/mac), con el mismo usuario, los monitores locales se quedan en negro. Bloquear la sesión termina el permiso.

**Rienda Tasks** viene incluida en Rienda para Mac desde la versión 0.4.0. Si te desconectas o bloqueas la pantalla, la cola sigue trabajando mientras el Mac esté despierto y la sesión siga iniciada. No da acceso al escritorio bloqueado.

## Instalar y probar

En el Mac de destino, con macOS 14 o posterior, arrastra Rienda a Aplicaciones desde el [DMG](https://github.com/josete734/rienda/releases/latest/download/Rienda-macOS-universal.dmg). Abre la app y elige **Tareas en segundo plano → Ejecutar pruebas** en la barra de menús. Ahí también puedes crear informes, ver el PDF en Finder y cancelar o pausar encargos.

Para usar la misma cola desde Terminal, ejecuta lo siguiente.

```sh
tasks=/Applications/Rienda.app/Contents/Helpers/rienda-tasks
"$tasks" --version
"$tasks" list
"$tasks" run checks
"$tasks" jobs
```

- **checks** ejecuta las pruebas del núcleo de Rienda incluidas en la app. No lee tu copia del repositorio.
- **report** crea un PDF y una vista previa del principio del documento con WebKit en una sesión privada, sin cargar páginas externas. Escribe un título en la primera línea y el contenido debajo. Admite hasta 8192 bytes de texto sin formato. Un documento demasiado alto puede fallar. Evita información confidencial.
- **Atajos** empieza con una lista vacía. Puedes autorizar nombres concretos como se explica al final.

Si ya tienes acceso por SSH a tu Mac, sustituye `mini` por tu alias. Envía el encargo y conserva el identificador de 24 caracteres que devuelve el comando. Puedes desconectar después de recibirlo.

```sh
printf 'Entrega de hoy\nLas pruebas han pasado.\nRevisar el informe.' | ssh -T mini /Applications/Rienda.app/Contents/Helpers/rienda-tasks run report
ssh -T mini /Applications/Rienda.app/Contents/Helpers/rienda-tasks jobs
ssh -T mini /Applications/Rienda.app/Contents/Helpers/rienda-tasks status ID
ssh -T mini /Applications/Rienda.app/Contents/Helpers/rienda-tasks pdf ID > informe.pdf
```

Sustituye `ID` por el identificador completo. Espera al estado `done` antes de recoger el archivo. Si pierdes la conexión antes de recibir respuesta, revisa `jobs` antes de volver a enviar la tarea.

## Usarlo desde un agente

Añade `rienda_tasks` como servidor **stdio** en tu cliente MCP. Puedes mantener el servidor de ventanas `rienda` en la misma configuración. Elige una de estas dos opciones y conserva las demás entradas de `mcpServers`.

### En el propio Mac

La app incluye el ejecutable. Usa su ruta completa y el argumento `--stdio`.

```json
{
  "mcpServers": {
    "rienda_tasks": {
      "command": "/Applications/Rienda.app/Contents/Helpers/rienda-tasks",
      "args": ["--stdio"]
    }
  }
}
```

### Desde otro equipo

Comprueba primero la identidad del Mac en tu terminal y que puedes entrar por SSH sin una solicitud interactiva. Sustituye `mini` por el alias del Mac de destino.

```json
{
  "mcpServers": {
    "rienda_tasks": {
      "command": "ssh",
      "args": ["-T", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "mini", "/Applications/Rienda.app/Contents/Helpers/rienda-tasks", "--stdio"]
    }
  }
}
```

### Comprobar la conexión

Prueba con «Usa rienda_tasks para ejecutar checks en el mini. Dame el identificador y comprueba el resultado». El agente dispone de `list_tasks`, `start_task`, `list_jobs`, `job_status`, `cancel_job` y `job_preview`. La vista previa muestra el PDF generado, sin capturar el escritorio.

## Detener y limitar

En los ejemplos siguientes, `rienda-tasks` representa la ruta completa del ejecutable.

- `rienda-tasks stop ID` cancela un encargo. **Pausar todo** (`rienda-tasks pause`) detiene la cola y cancela los encargos activos y pendientes. `rienda-tasks resume` admite nuevos encargos. Los antiguos no se repiten. El botón Detener de la app de escritorio, el bloqueo y salir de Rienda solo afectan a las ventanas compartidas.
- Se procesan hasta ocho encargos pendientes o activos de uno en uno. El proceso termina al vaciarse la cola. Cada tarea tiene cinco minutos de ejecución. El equipo debe permanecer despierto y la sesión iniciada. Después de un fallo, los encargos interrumpidos no vuelven a ejecutarse automáticamente.
- La cola no abre puertos ni instala servicios de arranque. Se comparte entre los clientes de la misma cuenta del sistema. Conecta solo agentes de confianza. Cualquiera de ellos puede ver el historial de los últimos 32 encargos, cancelar trabajos, consultar las vistas previas y ejecutar los Atajos autorizados. Los datos se guardan en `~/Library/Application Support/Rienda Tasks`. El texto de entrada se borra al empezar. Los PDF y PNG se eliminan al salir del historial.
- Para autorizar un [Atajo de macOS](https://support.apple.com/es-es/guide/shortcuts-mac/-apd455c82f02/mac), prueba primero que no requiere interacción y revisa sus efectos y permisos. Obtén su identificador con `shortcuts list --show-identifiers`. En el Mac de destino, edita `shortcuts.json` dentro de la carpeta de la cola y deja permisos `0600`. Usa un objeto JSON con un alias en minúsculas y el UUID del Atajo, por ejemplo `{"resumen":"00000000-0000-0000-0000-000000000001"}`. Sustituye el UUID por el real. Elimina la entrada para revocarlo. El agente no puede editar esta lista por MCP.
- Un Atajo se ejecuta con tus permisos. No autorices acciones que envíen datos, acepten avisos o puedan causar pérdidas. Cancelar detiene el proceso que llama al Atajo. macOS puede continuar una acción ya iniciada. Los efectos anteriores no se deshacen.

## Compilar por separado

Para desarrollo, con Go 1.24 o posterior y las herramientas de desarrollo de Apple, ejecuta `./scripts/install-tasks.sh` desde la raíz del proyecto. La instalación independiente usa `~/.local/bin/rienda-tasks` y comparte la cola con la app.
