# Etapa 2 Frontend — Acceso y sesión

## Objetivo
Implementar los flujos de acceso para que el usuario pueda registrarse, iniciar sesión y cerrar su sesión desde la interfaz.

## Alcance
- Crear vistas de registro e inicio de sesión con etiquetas, validación y mensajes entendibles.
- Conectar los formularios a métodos y tipos disponibles en el cliente HTTP existente.
- Mantener el estado de sesión siguiendo el mecanismo de autenticación acordado con el backend.
- Mostrar navegación y acciones según si hay una sesión activa.
- Proteger vistas que requieran autenticación desde la experiencia de usuario, sin reemplazar la autorización del servidor.
- Mostrar estados de envío, éxito, error de validación, error de credenciales y fallo de red.

## Dependencias
- Etapa 1 Frontend.
- Contratos de autenticación y usuario disponibles en la Etapa 2 del backend.
- Mostrar acceso de invitado solo si el alcance funcional y el contrato vigente lo confirman.

## Criterios de aceptación
- Registro e inicio de sesión presentan el resultado real del backend.
- Cerrar sesión limpia el estado de interfaz de forma coherente.
- Las solicitudes en curso evitan envíos duplicados y muestran feedback.
- Las contraseñas y credenciales sensibles no aparecen en logs ni mensajes de depuración.

## Verificación
- Probar entradas válidas, inválidas, credenciales incorrectas y errores de red.
- Comprobar el comportamiento de las vistas autenticadas y públicas.
