# Cambios incluidos en esta entrega

Este documento resume los cambios preparados para integrar en el repositorio.

## Backend

- Se actualizó la versión de Go declarada a 1.26 y se renovaron dependencias relacionadas.
- Se agregó `PlayerPatch` y `UpdateFields` para modificar únicamente los campos indicados del jugador. Los cambios de perfil, avatar y rol usan esta operación para reducir el riesgo de sobrescribir datos concurrentes de otras partes de la cuenta.
- El repositorio PostgreSQL devuelve `ErrPlayerNotFound` cuando el jugador no existe y conserva el manejo del conflicto de nickname único.
- Se reforzó la emisión y validación de JWT: subject y role obligatorios, expiración requerida y consistencia entre el rol `guest` y el indicador de invitado.
- Se añadieron pruebas para los cambios de persistencia, autenticación, perfiles, avatares y validación de tokens.

## Minijuegos

- Se incorporaron los juegos web de memoria y trivia, con sus archivos HTML, CSS y JavaScript; trivia incluye un banco de preguntas en JSON.
- Se añadieron paquetes ZIP de ambos juegos en `games/bundles/` y el script `games/pack-bundles.mjs` para generarlos.
- Se agregó una prueba de integración de los paquetes que verifica su carga mediante el servicio de archivos de juegos.

## Verificación

La verificación automatizada del repositorio se ejecuta con:

```powershell
python .agents/skills/verify/scripts/verify.py
```
