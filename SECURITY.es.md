# Modelo de seguridad de Rienda

[English](SECURITY.md)

Rienda es una beta temprana para un equipo de confianza con un solo usuario. Mantén al día el sistema, el agente y el navegador. Para evaluar un agente, usa una cuenta de usuario desechable y documentos sin datos sensibles. Los límites de los permisos los aplica la propia Rienda, con los privilegios de tu sesión.

## Informar en privado

Usa el [formulario privado de GitHub](https://github.com/josete734/rienda/security/advisories/new). Indica la versión, el sistema, qué esperabas y los pasos mínimos para reproducirlo con datos ficticios. No incluyas claves reales, códigos QR, nombres de equipos, capturas de ventanas privadas ni archivos personales. No publiques fallos de seguridad en las incidencias abiertas.

## Límites de los permisos

- Cada cliente se identifica en `/mcp` con una clave propia. Puede solicitar una tarea cada vez. No puede listar tus ventanas, elegir una, concederse acceso, vincular un móvil ni administrar agentes.
- Tú revisas la tarea en el equipo o en un móvil vinculado. Solo tu interfaz recibe el código necesario para aprobar. El agente recibe un identificador distinto. Elegir la ventana de prueba no obliga a listar las ventanas reales.
- Cada permiso corresponde a una fuente y un nivel de acceso. Las solicitudes caducan en dos minutos. Las sesiones con límite duran 2, 5 (por defecto), 10 o 15 minutos. Cada operación correcta reinicia el contador de dos minutos de inactividad. Consultar el estado no lo reinicia.
- **Hasta que lo detengas** se activa en el ordenador para futuras sesiones de lectura o control. Elimina ambos límites para la ventana elegida, incluidas las capturas que autorices por separado. Se guarda la preferencia. Cada sesión sigue requiriendo aprobación y termina al detener, pausar, revocar la clave, finalizar la tarea con el agente o salir de Rienda. Volver a una duración fija cierra un permiso sin límite. El modo Solo imágenes mantiene su límite.
- En solo lectura, los resultados no incluyen referencias que permitan actuar. En modo de control, el agente recibe referencias temporales a los botones, zonas de desplazamiento y campos compatibles. Una lectura nueva o un cambio enviado invalida las anteriores. Los identificadores nativos no salen del equipo y el destino se vuelve a comprobar antes de cada acción.
- **Detener**, **Pausar**, revocar una clave y las caducidades bloquean las acciones siguientes y descartan los resultados que lleguen tarde. El sistema puede haber enviado ya una operación. Rienda no puede deshacer un clic ni garantizar que otra aplicación lo cancele. Comprueba el resultado antes de repetir.
- En macOS y Windows, bloquear el equipo, suspenderlo o cambiar de usuario cierra el permiso en curso y rechaza solicitudes nuevas. Al desbloquearlo se vuelven a aceptar, pero no se recupera ningún permiso. Si habías pausado Rienda tú, sigue en pausa.
- La prueba incluida no usa ningún agente ni ninguna ventana real. Termina en cuanto un agente real solicita acceso.
- El texto de la tarea es lo que el agente dice que va a hacer. Rienda no lo interpreta ni demuestra que sus acciones se ajusten a él. No des por buena una solicitud ni el contenido compartido sin revisarlos. Un documento puede contener instrucciones pensadas para engañar a un modelo.


## Capturas

- Solo el panel local puede aprobar imágenes. El móvil puede rechazar la solicitud o detener el acceso. El modo visual no concede acceso a los controles. En una sesión de ventana, las capturas requieren una casilla adicional.
- **Los píxeles no se censuran.** El filtrado de accesibilidad no protege el contenido de una foto. Una pantalla puede mostrar avisos, otras ventanas y datos privados. Elige una imagen fija siempre que sea suficiente. Revisa toda la fuente y evita mostrar claves mientras compartes.
- El modo en directo permite capturas sucesivas hasta que vence el permiso. En Windows y Linux el navegador mantiene una pista local de vídeo mientras eliges o compartes la fuente. Solo se entrega una imagen por petición del agente. En macOS se usa ScreenCaptureKit. Las capturas de ventana con control en Windows usan PrintWindow.
- La foto fija queda en memoria durante la sesión. Rienda vuelve a codificar los píxeles en JPEG y no guarda un archivo ni adjunta la imagen a Actividad. El cliente y el proveedor del modelo pueden conservar su propia copia. Detener no borra lo ya entregado.

## Dónde van los datos

Rienda no tiene telemetría, cuentas ni servidor intermediario. Tu cliente MCP, el proveedor del modelo, las extensiones del navegador, el gestor del portapapeles y el software de red son decisiones de confianza aparte.

| Datos | Dónde están y cuánto duran |
| --- | --- |
| Nombre del agente, huella de la clave y preferencias | `Rienda/settings.json`, en la carpeta de configuración del usuario. La clave se muestra una vez y debe guardarse en el almacén de secretos del cliente. |
| Panel del propietario | Un código de apertura de un solo uso, válido un minuto, en el fragmento de la dirección. Se cambia por una sesión en la vista local o en la pestaña. Abrir otro panel sustituye al anterior. |
| Selector de ventanas | El equipo o el móvil que revisa la solicitud ve los nombres de las aplicaciones y los títulos de las ventanas disponibles. Los adaptadores nativos pueden conservar en memoria identificadores y etiquetas. |
| Ventana compartida | El cliente MCP autorizado recibe los valores y controles accesibles, y puede enviarlos a un modelo remoto. Los datos de accesibilidad pueden incluir contenido que no se ve en pantalla. |
| Actividad | Hasta 100 eventos en memoria con la hora, la operación, el agente y la aplicación. Sin títulos de ventanas, contenido, textos enviados ni claves. Un móvil vinculado también ve hasta cinco operaciones recientes del permiso en curso. |
| Móvil | El QR y su enlace son de un solo uso y caducan en dos minutos. El navegador guarda una clave válida por ocho horas de forma predeterminada. Elige **Hasta desvincular** antes de generar el QR para quitar el límite. Cerrar la pestaña conserva el vínculo. Desvincular el móvil, desconectar el acceso remoto o salir de Rienda lo invalida. Si Rienda detecta un bloqueo del ordenador, también cancela los enlaces pendientes y los vínculos sin límite. |

La configuración está en `~/Library/Application Support` en macOS, en `%AppData%` en Windows y en `$XDG_CONFIG_HOME` o `~/.config` en Linux. Al salir se descartan los permisos, las solicitudes pendientes y el acceso remoto. Para quitar un agente, revoca su clave en Rienda y bórrala del cliente. Para empezar de cero, sal de Rienda, borra su archivo de configuración y elimina las claves de los clientes.

## Red

- El panel usa `127.0.0.1:47821` si está libre. Si no, el sistema elige otro puerto local. El servidor MCP local se queda en `127.0.0.1:47822`. Si abres Rienda por segunda vez, encuentra el puerto del panel con una petición HEAD que no devuelve claves ni códigos de apertura. Ambos servicios se ejecutan en tu sesión y comprueban la clave y las cabeceras Host y Origin. Quien controle tu cuenta, tu navegador o tus procesos puede controlar también el panel.
- El acceso remoto viene desactivado y requiere Tailscale Serve con HTTPS. Rienda publica un servicio aparte y temporal en el puerto 8443 de tu red de Tailscale. Solo ofrece MCP y la página limitada del móvil, nunca los ajustes locales. Las ACL o los permisos de Tailscale deciden qué dispositivos llegan a él. Limítalo a los de confianza.
- El asistente vincula cada clave nueva al servidor local o al de la red privada. Activar el acceso remoto no cambia las claves locales. Las de la versión 0.1.0 se tratan como locales al actualizar. Crea una clave por cliente. Mantén el móvil bloqueado, vincula solo el tuyo y no compartas los enlaces de vinculación.
- Un móvil vinculado puede ver la tarea, los detalles de la solicitud, los títulos de las ventanas disponibles y la actividad. También puede aprobar o rechazar una solicitud y detener el acceso. No puede crear claves, cambiar preferencias ni activar la red. Aprobar desde el móvil concede acceso real. Si lo pierdes, desvincúlalo cuanto antes en el equipo.
- No expongas estos puertos con redirecciones en el router, túneles públicos, Tailscale Funnel ni un proxy inverso público. Los certificados HTTPS de Tailscale pueden hacer visible el nombre DNS del dispositivo en los registros públicos de certificados. Consulta [HTTPS en Tailscale](https://tailscale.com/kb/1153/enabling-https).

## Límites conocidos

- El permiso de accesibilidad del sistema puede ser amplio. Lo que limita al agente son las comprobaciones de Rienda. No es un aislamiento del sistema ni protege frente a software local malicioso, un cliente comprometido o una aplicación que engañe a propósito.
- Se filtran los campos de contraseña reconocibles y algunas aplicaciones sensibles. Las etiquetas, los títulos y los demás datos de los controles los aporta cada aplicación, cambian según el idioma y pueden faltar o ser incorrectos. Un texto normal que contenga un secreto se puede leer. No compartas aplicaciones sensibles.
- Una ventana puede mostrar otro documento con el mismo título, cambiar de pestaña o de contenido. Un control puede tener efectos externos, como enviar, borrar o comprar. No te alejes, usa solo lectura siempre que puedas y detén el acceso antes de cambiar el contenido de una ventana compartida.
- Detectar el bloqueo depende del sistema y de la sesión gráfica. En Linux, logind puede no estar o no informar del bloqueo. En ese caso, pausa Rienda o sal de ella antes de dejar el equipo. No ejecutes nunca Rienda con privilegios de administrador.

## Tareas en segundo plano en macOS

[Rienda Tasks](docs/tasks.es.md) usa un servidor MCP por stdio independiente. Cada cliente con acceso a la cola de tu cuenta puede consultar y cancelar encargos, ver las vistas previas de informes e iniciar Atajos que hayas autorizado. La lista de Atajos está vacía de inicio. Comprueba los permisos y efectos de cada Atajo antes de añadirlo. Bloquear la pantalla, detener el acceso a ventanas o salir de Rienda deja la cola activa. Para cancelar los encargos y detener la cola, elige **Tareas en segundo plano → Pausar todo**.
