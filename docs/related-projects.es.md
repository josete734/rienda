# Acceso al escritorio para agentes de IA

[English](related-projects.md)

Dar herramientas de escritorio a un agente ya es posible. Rienda se centra en una pregunta más pequeña: cuando el agente quiere actuar, ¿puede una persona, desde el equipo o desde un móvil vinculado, tomar una decisión clara y limitada en el tiempo sobre una sola ventana?

Estos proyectos exploran otras partes del problema. Las descripciones siguen su propia documentación. No hemos auditado su seguridad ni probado todas sus funciones.

## Acceso remoto y configuración

- [rdc](https://github.com/bscott/rdc) conecta un cliente MCP con otro equipo a través de Tailscale. Incluye capturas, puntero, atajos de teclado y portapapeles. Es una buena referencia para llegar a un equipo existente por una red privada.
- [PortaMCP](https://github.com/TNLegend/PortaMCP) ofrece un centro de control para Windows y Linux. Reúne en una interfaz la instalación, la autenticación, los permisos de archivos, las conexiones remotas y la supervisión del servidor.

## Automatización multiplataforma

- [UIA-X](https://github.com/doucej/uia-x) usa Windows UI Automation, AT-SPI en Linux y Accesibilidad en macOS para ofrecer controles de escritorio por MCP.
- [Conductor Desktop](https://github.com/yuuko-eth/conductor-desktop) combina referencias de accesibilidad, interacción basada en imágenes y controladores de navegador. También cubre dispositivos móviles.
- [da-mcp](https://github.com/cioinside/da-mcp) incluye capturas, OCR, teclado y puntero en sistemas de escritorio. Consulta sus notas por plataforma para saber qué herramientas hay en cada una.
- [Cua](https://github.com/trycua/cua) ofrece herramientas locales de uso del ordenador y opciones para ejecutar agentes en entornos dedicados. Un entorno aparte es buena idea para experimentos sin supervisión.

## Herramientas para una plataforma

- [Peekaboo](https://github.com/openclaw/Peekaboo) es una aplicación de barra de menús y una herramienta de terminal para macOS, con captura de pantalla, inspección de accesibilidad e integración MCP.
- [Windows-MCP](https://github.com/CursorTouch/Windows-MCP) ofrece herramientas de escritorio para Windows. Su documentación trata el recorrido de UI Automation, la exclusión de aplicaciones y los proveedores lentos.
- [computer-use-linux](https://github.com/agent-sh/computer-use-linux) documenta la compatibilidad con AT-SPI, Wayland y X11 en varios escritorios e incluye una comprobación previa.

## Por qué este diseño

Rienda se queda en seis operaciones MCP y usa una interfaz aparte para aprobar. Al conectarse, un agente no puede listar las ventanas. La persona elige el destino, puede reducir el permiso solicitado y puede detener el acceso. En el primer uso, tanto la prueba simulada como un cliente MCP real recorren los mismos pasos de aprobación con una luz de prueba.

Esta decisión limita la compatibilidad con programas que no ofrecen controles accesibles útiles. También deja fuera la transmisión continua del escritorio y la entrada global sin supervisión. Preferimos que quien concede el acceso vea qué falta. El [modelo de seguridad](../SECURITY.es.md) explica los casos en los que aprobar una ventana no basta.
