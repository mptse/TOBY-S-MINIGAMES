# Etapa 8 Frontend — Integración de minijuegos y validación final

## Objetivo
Completar la integración entre el frontend de la plataforma, los minijuegos web y `PlatformSDK`, y validar los recorridos principales de usuario.

## Alcance
- Integrar el inicio y cierre de minijuegos publicados mediante los assets y URLs que entrega el backend.
- Conectar el minijuego con `PlatformSDK` según el contrato documentado en `games/GAMES.md`.
- Mantener credenciales y llamadas autenticadas dentro del host de la plataforma; el minijuego no debe recibir secretos.
- Presentar resultados y actualizar perfil, historial o rankings después de una respuesta confirmada.
- Manejar fallos al cargar el bundle, perder conectividad, terminar una partida o enviar el resultado.
- Validar flujos principales en móvil y escritorio, con teclado y en dispositivos de recursos limitados.

## Dependencias
- Etapas 1 a 7 Frontend, según los flujos integrados.
- Etapa 7 del backend: assets, cliente HTTP y contratos de integración.
- Disponibilidad de `PlatformSDK` y de los minijuegos correspondientes.

## Criterios de aceptación
- El juego se carga desde la ubicación publicada y puede terminar sin bloquear la plataforma.
- Los resultados se envían mediante el puente aprobado y no se aceptan como confiables por provenir del cliente.
- Errores de carga o envío se notifican sin mostrar un resultado exitoso falso.
- Los flujos de acceso, catálogo, partida, resultado, perfil, ranking y tienda funcionan de extremo a extremo donde sus contratos estén disponibles.
- Se reutilizan el cliente HTTP y sus tipos existentes; no se introduce una segunda implementación de red.

## Verificación
- Ejecutar verificaciones disponibles en `client/web/` y pruebas de integración de los flujos conectados.
- Probar carga exitosa y fallida de juego, envío de resultado y sesión expirada.
- Revisar diseño adaptable, navegación por teclado y rendimiento básico.
