# Etapa 3 Frontend — Inicio, catálogo y categorías

## Objetivo
Permitir al usuario descubrir los minijuegos disponibles y navegar el catálogo por categoría.

## Alcance
- Construir la pantalla de inicio y el catálogo con datos proporcionados por el backend.
- Presentar juegos con la información disponible en el contrato, como nombre, descripción e imagen.
- Consultar y mostrar categorías y aplicar los filtros soportados por la API.
- Proporcionar estados de carga, error con reintento y catálogo vacío.
- Enlazar cada juego a su detalle o punto de entrada, sin simular que un juego ya está integrado.

## Dependencias
- Etapa 1 Frontend y navegación de la Etapa 2 Frontend.
- Endpoints de juegos y categorías de las Etapas 2 y 3 del backend.

## Criterios de aceptación
- Catálogo y categorías se obtienen mediante el cliente HTTP existente.
- Los filtros reflejan las categorías y parámetros que admite el contrato.
- El diseño se adapta a móvil y escritorio y conserva accesibilidad de teclado.
- Los errores de carga no se presentan como un catálogo vacío exitoso.

## Verificación
- Probar catálogo con resultados, sin resultados, error de red y filtro aplicado.
- Confirmar que las tarjetas solo muestran campos definidos por el backend.
