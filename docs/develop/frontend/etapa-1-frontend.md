# Etapa 1 Frontend — Base visual y estructura

## Objetivo
Preparar la base de la interfaz definitiva para que las pantallas posteriores compartan navegación, estilos y componentes.

## Alcance
- Revisar la estructura y configuración existentes en `client/web/`; conservar el cliente HTTP TypeScript ya creado.
- Acordar la identidad visual, tipografías, colores, espaciado y lineamientos de componentes.
- Crear la estructura común de la aplicación: contenedor, encabezado, navegación y contenido principal.
- Preparar componentes reutilizables para botones, campos, tarjetas, diálogos, alertas, indicadores de carga y estados vacíos.
- Adaptar la navegación y el contenido a móvil, tableta y escritorio.

## Dependencias
- No requiere endpoints nuevos.
- Los lineamientos visuales deben acordarse antes de fijar decisiones que afecten todas las pantallas.

## Criterios de aceptación
- La aplicación inicia con la configuración existente y no duplica el cliente HTTP.
- La estructura común puede alojar las pantallas de las siguientes etapas.
- No hay desplazamiento horizontal en tamaños móviles y la interfaz permite navegación por teclado.
- Los componentes base tienen estados de foco y deshabilitado visibles.

## Verificación
- Revisar las vistas iniciales en tamaños móvil y escritorio.
- Comprobar navegación con teclado, contraste y foco visible.
