# Etapa 6 Frontend — Carga de imágenes

## Objetivo
Permitir seleccionar y cargar imágenes de perfil o avatar mediante el contrato de archivos del backend.

## Alcance
- Agregar selección de archivo e indicación de la imagen que se va a cargar.
- Validar en el navegador los formatos y límites documentados para mejorar la experiencia; el servidor sigue siendo la autoridad de validación.
- Enviar el archivo mediante el cliente HTTP existente y `FormData` cuando corresponda.
- Mostrar progreso si está disponible, estado de carga, resultado y posibilidad de reintentar.
- Actualizar la imagen del perfil solo con la URL o dato confirmado por el servidor.

## Dependencias
- Etapas 1, 2 y 5 Frontend.
- Contrato de subida de archivos de la Etapa 6.1 del backend.

## Criterios de aceptación
- El formulario respeta las reglas documentadas por el backend.
- Los errores de tipo, tamaño, red o servidor se comunican con claridad.
- La carga no expone secretos ni codifica la imagen en logs.
- Si la carga falla, la imagen anterior del perfil permanece intacta.

## Verificación
- Probar selección válida, formato o tamaño rechazado y fallo de red.
- Confirmar que la interfaz muestra la imagen final servida por el backend.
