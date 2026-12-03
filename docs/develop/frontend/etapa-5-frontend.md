# Etapa 5 Frontend — Nickname, economía y tienda

## Objetivo
Permitir al usuario consultar su saldo e inventario, explorar artículos y realizar acciones de compra y equipamiento.

## Alcance
- Incorporar el nickname en el perfil y las pantallas que lo requieran, respetando la validación del backend.
- Mostrar saldo de monedas y catálogo de artículos.
- Crear el flujo de compra con confirmación, progreso y resultado.
- Mostrar inventario y permitir equipar artículos compatibles.
- Refrescar saldo e inventario a partir de respuestas confirmadas por el servidor.
- Manejar fallos como saldo insuficiente, artículo no disponible o sesión vencida, según el contrato.

## Dependencias
- Etapas 1, 2 y 4 Frontend.
- Contrato de nickname de la Etapa 5.1 del backend y contratos de tienda/inventario de la Etapa 5.

## Criterios de aceptación
- La compra y el equipamiento reflejan únicamente resultados confirmados por el backend.
- Se previenen envíos duplicados mientras una operación está en curso.
- El usuario recibe feedback claro al completar o fallar una operación.
- Los artículos y sus campos provienen del contrato de la API.

## Verificación
- Probar catálogo vacío, compra exitosa, compra rechazada y fallo de red.
- Probar inventario vacío y equipamiento exitoso o rechazado.
