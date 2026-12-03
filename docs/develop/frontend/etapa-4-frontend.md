# Etapa 4 Frontend — Perfil, partidas y rankings

## Objetivo
Mostrar el perfil del jugador, su actividad en los minijuegos y las tablas de clasificación disponibles.

## Alcance
- Crear la vista de perfil con la información disponible para el usuario autenticado.
- Presentar el historial de partidas y permitir los filtros definidos por el contrato.
- Crear rankings globales y por periodo o juego cuando esos filtros estén soportados.
- Mostrar puntuación y resumen de partida al recibir el resultado del flujo disponible.
- Diferenciar carga, falta de datos, error y acceso no autorizado.

## Dependencias
- Etapas 1 y 2 Frontend.
- Contratos de puntuaciones, partidas, perfil y rankings de la Etapa 4 del backend.

## Criterios de aceptación
- Los datos se cargan desde el cliente HTTP existente y se ajustan a los modelos definidos.
- Los filtros no inventan parámetros o periodos no soportados.
- Solo usuarios registrados participan en rankings y acumulan puntos, conforme a las reglas del producto.
- No se confía en valores calculados exclusivamente por el navegador para establecer puntuaciones.

## Verificación
- Probar perfil con y sin historial, filtros válidos, rankings vacíos y fallos de API.
- Verificar estados de sesión expirada y acceso denegado.
