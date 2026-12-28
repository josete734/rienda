# Dejar encargos con el Mac bloqueado

[English](tasks.md) · [Volver a Rienda](../README.es.md)

Para trabajar en una ventana de tu sesión, entra desde el otro Mac con [Compartir Pantalla de Apple](https://support.apple.com/es-es/guide/mac-help/-mh14066/mac), inicia sesión y autoriza la ventana en Rienda. En modo [Alto rendimiento](https://support.apple.com/es-es/guide/mac-help/mchl1883115d/mac), con el mismo usuario, los monitores locales se quedan en negro. Bloquear la sesión termina el permiso.

**Rienda Tasks** mantiene una cola independiente cuando cierras la conexión y dejas el Mac encendido, con la sesión iniciada y bloqueada. Necesita macOS 14 o posterior, Go 1.24 o posterior y las herramientas de desarrollo de Apple. Es opcional y se instala desde el repositorio. La imagen DMG 0.3.1 solo incluye la app de escritorio.

## Instalar y probar

Revisa el código antes de compilar. Desde la raíz del proyecto en el Mac que va a trabajar, ejecuta lo siguiente.

```sh
./scripts/install-tasks.sh
~/.local/bin/rienda-tasks list
~/.local/bin/rienda-tasks run checks
~/.local/bin/rienda-tasks jobs
```

- **checks** ejecuta la batería de pruebas de Go del núcleo que compilaste al instalar. No ejecuta archivos que hayan cambiado en tu copia desde entonces. Repite la instalación para actualizar las pruebas.
- **report** crea un PDF y una vista previa del principio del documento con WebKit en una sesión privada, sin cargar páginas externas. Escribe un título en la primera línea y el contenido debajo. Admite hasta 8192 bytes de texto sin formato. Un documento demasiado alto puede fallar. Evita información confidencial.
- **Atajos** empieza con una lista vacía. Puedes autorizar nombres concretos como se explica al final.

Si ya tienes acceso por SSH a tu Mac, sustituye `mini` por tu alias. Envía el encargo y conserva el identificador de 24 caracteres que devuelve el comando. Puedes desconectar después de recibirlo.

```sh
printf 'Entrega de hoy\nLas pruebas han pasado.\nRevisar el informe.' | ssh -T mini .local/bin/rienda-tasks run report
ssh -T mini .local/bin/rienda-tasks jobs
ssh -T mini .local/bin/rienda-tasks status ID
ssh -T mini .local/bin/rienda-tasks pdf ID > informe.pdf
```

Sustituye `ID` por el identificador completo. Espera al estado `done` antes de recoger el archivo. Si pierdes la conexión antes de recibir respuesta, revisa `jobs` antes de volver a enviar la tarea.

## Usarlo desde un agente

Configura un servidor MCP de tipo stdio con la ruta absoluta de `~/.local/bin/rienda-tasks` y el argumento `--stdio`. Desde otro ordenador con SSH ya configurado, usa esta entrada en el cliente. Comprueba primero la identidad del host en tu terminal.

```json
{
  "mcpServers": {
    "rienda_tasks": {
      "command": "ssh",
      "args": ["-T", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "mini", ".local/bin/rienda-tasks", "--stdio"]
    }
  }
}
```

Prueba con «Usa rienda_tasks para ejecutar checks en el mini. Dame el identificador y comprueba el resultado». El agente dispone de `list_tasks`, `start_task`, `list_jobs`, `job_status`, `cancel_job` y `job_preview`. La vista previa muestra el PDF generado, sin capturar el escritorio.

## Detener y limitar

- `rienda-tasks stop ID` cancela un encargo. **`rienda-tasks pause`** detiene la cola y cancela los encargos activos y pendientes. `rienda-tasks resume` admite nuevos encargos. Los antiguos no se repiten. El botón Detener de la app de escritorio, el bloqueo y salir de Rienda solo afectan a las ventanas compartidas.
- Se procesan hasta ocho encargos pendientes o activos de uno en uno. El proceso termina al vaciarse la cola. Cada tarea tiene cinco minutos de ejecución. El equipo debe permanecer despierto y la sesión iniciada. Después de un fallo, los encargos interrumpidos no vuelven a ejecutarse automáticamente.
- La cola no abre puertos ni instala servicios de arranque. Se comparte entre los clientes de la misma cuenta del sistema. Conecta solo agentes de confianza. Cualquiera de ellos puede ver el historial de los últimos 32 encargos, cancelar trabajos, consultar las vistas previas y ejecutar los Atajos autorizados. Los datos se guardan en `~/Library/Application Support/Rienda Tasks`. El texto de entrada se borra al empezar. Los PDF y PNG se eliminan al salir del historial.
- Para autorizar un [Atajo de macOS](https://support.apple.com/es-es/guide/shortcuts-mac/-apd455c82f02/mac), prueba primero que no requiere interacción y revisa sus efectos y permisos. Obtén su identificador con `shortcuts list --show-identifiers`. En el Mac de destino, edita `shortcuts.json` dentro de la carpeta de la cola y deja permisos `0600`. Usa un objeto JSON con un alias en minúsculas y el UUID del Atajo, por ejemplo `{"resumen":"00000000-0000-0000-0000-000000000001"}`. Sustituye el UUID por el real. Elimina la entrada para revocarlo. El agente no puede editar esta lista por MCP.
- Un Atajo se ejecuta con tus permisos. No autorices acciones que envíen datos, acepten avisos o puedan causar pérdidas. Cancelar detiene el proceso que llama al Atajo. macOS puede continuar una acción ya iniciada. Los efectos anteriores no se deshacen.
