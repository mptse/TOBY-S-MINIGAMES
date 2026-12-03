# Etapa 7 Frontend — Reseñas, reportes y administración

## Objetivo
Integrar las funciones de reseñas y reportes, además de las vistas administrativas habilitadas por los roles del usuario.

## Alcance
- Mostrar y enviar reseñas de juegos usando campos y validaciones del contrato.
- Permitir al usuario crear y consultar sus reportes cuando la API lo soporte.
- Crear vistas de moderación de reseñas, reportes y gestión del catálogo para roles autorizados.
- Permitir filtros y actualizaciones administrativas únicamente según los endpoints disponibles.
- Mostrar errores de autorización y ocultar acciones que el rol actual no puede ejecutar.
- Mantener la comprobación de permisos en el backend; ocultar un botón no es una medida de seguridad.

## Dependencias
- Etapas 1, 2 y 3 Frontend.
- Etapa 6 del backend y contratos de reseñas, reportes, roles y administración.

## Criterios de aceptación
- Las operaciones presentan el resultado real del servidor y no duplican reglas de moderación.
- Las vistas responden correctamente ante errores `401` y `403`.
- No se muestran controles administrativos a usuarios sin el rol correspondiente.
- Formularios accesibles comunican validaciones, envío y resultado.

## Verificación
- Probar envío válido e inválido de reseña o reporte.
- Revisar acceso con roles permitidos y denegados, y fallos de red.
