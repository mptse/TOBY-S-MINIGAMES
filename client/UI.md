# Tobi's Minigames - Especificaciones de Cliente y Mock-Client

Documento de especificaciones para las interfaces que interactúan con el backend de **TOBY'S MINI GAMES** dentro del directorio `client/`.

---

## 1. Contexto y Estrategia del Área `client/`

El directorio `client/` albergará las interfaces de usuario que consumen los servicios del servidor. Para mantener un desarrollo ordenado y progresivo, el área se divide en dos etapas:

```text
client/
├── UI.md            # Este documento de especificaciones
├── mock-client/     # Cliente de prueba temporal (fase actual)
└── web/             # Frontend definitivo (fase futura)
```

---

## 2. Mock-Client (`client/mock-client/`)

### 2.1. Propósito
El `mock-client` es un cliente temporal y ligero desarrollado exclusivamente para probar y validar los endpoints reales del backend durante su construcción, sin bloquear el avance a la espera del diseño visual final.

### 2.2. Tecnologías del Mock-Client
- **HTML5:** Estructura básica de formularios y paneles de respuesta.
- **CSS3:** Estilos mínimos y utilitarios para legibilidad.
- **JavaScript Vanilla (ES6+):** Lógica de interacción y llamadas HTTP mediante la **Fetch API** nativa.
- **Sin dependencias pesadas:** No utiliza frameworks (React, Vue, Angular) ni empaquetadores complejos.

### 2.3. Estructura Prevista
```text
client/mock-client/
├── index.html       # Interfaz con formularios para cada endpoint
├── css/             # Estilos básicos
└── js/              # Módulos JS con llamadas fetch a la API
```

### 2.4. Funcionalidades a Validar con el Mock-Client
1. **Autenticación:**
   - Registro de usuario.
   - Login y recepción de token JWT (almacenado temporalmente en memoria o `sessionStorage`).
2. **Perfil de Usuario:**
   - Consulta de datos personales y subperfiles.
3. **Simulación de Minijuegos:**
   - Obtención del catálogo de juegos disponibles.
   - Envío de puntuación simulada (`POST /api/v1/scores`) con duración y metadatos.
4. **Rankings:**
   - Consulta de tablas de clasificación generales y por juego.
5. **Economía:**
   - Visualización de saldo de monedas y catálogo de recompensas.
   - Simulación de canje de artículos.

### 2.5. Reglas del Mock-Client
- Mantenerlo sincronizado con los contratos de endpoints documentados en [BACKEND.md](../server/BACKEND.md).
- Visualizar siempre el código de estado HTTP recibido (200, 201, 400, 401, 500) y el cuerpo JSON de respuesta para facilitar la depuración.

---

## 3. Frontend Definitivo (`client/web/`)

El frontend definitivo es la interfaz de la plataforma para jugar minijuegos y acceder a las funciones de cuenta, progreso y comunidad. Debe ser fácil de entender, atractiva sin recargar la pantalla, adaptable a móviles y equipos de escritorio, y ligera para funcionar correctamente en dispositivos con recursos limitados.

### 3.1. Tecnologías y límites

La tecnología propuesta para la interfaz es:

- **HTML5** para la estructura semántica.
- **CSS3** y **Tailwind CSS** para estilos y diseño adaptable.
- **JavaScript (ES6+)** para interacciones y consumo de la API mediante la **Fetch API**.
- **Font Awesome** para iconos, **Google Fonts** para tipografía y **AOS** para animaciones de entrada, únicamente cuando aporten valor y no afecten el rendimiento ni la accesibilidad.

Antes de añadir una dependencia, verificar los archivos de configuración existentes en `client/web/` y justificar el cambio. No introducir un framework, empaquetador ni librería adicional sin acordarlo primero. Mantener el código modular y reutilizar componentes visuales en lugar de duplicar estructura y estilos.

### 3.2. Experiencia visual y adaptación

- Mantener una identidad visual consistente en navegación, botones, formularios, tarjetas y mensajes.
- Priorizar una navegación clara y acciones principales visibles; evitar saturar las pantallas con elementos decorativos.
- Diseñar primero para pantallas pequeñas y adaptar el contenido a tabletas y escritorio. Evitar desplazamiento horizontal y controles difíciles de usar con el tacto.
- Usar textos legibles, contraste suficiente, estados de foco visibles y etiquetas asociadas a los campos.
- Respetar las preferencias de movimiento reducido del usuario; las animaciones deben ser breves y nunca bloquear una acción.
- Mostrar el estado del sistema de forma comprensible: carga, contenido vacío, éxito, error y opción de reintento cuando corresponda.

### 3.3. Funcionalidades y pantallas

Organizar la interfaz alrededor de estas áreas, según las capacidades disponibles en el backend:

1. **Inicio y navegación:** acceso al catálogo, perfil, rankings y tienda, con navegación coherente en móvil y escritorio.
2. **Registro e inicio de sesión:** formularios con validación y mensajes claros; mostrar u ocultar opciones según el estado de autenticación.
3. **Catálogo y detalle de juegos:** presentar los juegos disponibles y permitir abrir su experiencia de juego.
4. **Juego y resultados:** integrar los minijuegos independientes; ofrecer pantalla completa cuando el juego y el navegador lo permitan y mostrar el resultado al terminar.
5. **Perfil y progreso:** consultar y presentar avatar, estadísticas, logros y progreso asociado a los juegos.
6. **Rankings:** mostrar clasificaciones globales, periódicas o por juego solo cuando esos datos estén disponibles en el contrato de la API.
7. **Monedas y tienda:** mostrar saldo, artículos o recompensas disponibles y el resultado de cada canje.
8. **Reseñas e informes:** permitir enviar reseñas de juegos e informar problemas, con confirmación o error visible.
9. **Administración por rol:** mostrar acciones administrativas únicamente a usuarios autorizados; la autorización real siempre corresponde al backend. El panel web usa `GET /api/v1/admin/players` (solo `admin`) para buscar jugadores y actualizar roles, y `GET /api/v1/admin/reviews` (moderador o administrador) para revisar reseñas; debe respetar la paginación y filtros descritos en [BACKEND.md](../server/BACKEND.md).

Los usuarios registrados son quienes acumulan puntos y participan en rankings. El acceso de invitados se considera una posibilidad futura y no debe darse por implementado salvo que se acuerde y el backend lo soporte.

### 3.4. Integración con el backend

- Consumir los endpoints REST y los modelos definidos por el backend; consultar [BACKEND.md](../server/BACKEND.md) antes de integrar o cambiar una operación.
- No inventar rutas, campos, roles ni reglas de negocio en el cliente. Si falta un contrato necesario, solicitar su definición antes de implementarlo.
- Centralizar las llamadas HTTP y el tratamiento común de respuestas para evitar lógica de red repetida en las pantallas.
- Comprobar el estado HTTP y validar los datos recibidos antes de mostrarlos. Manejar de forma diferenciada errores de validación, sesión/autorización, red y servidor.
- Informar al usuario cuando una operación no se complete y permitir reintentar cuando sea apropiado; no presentar una acción fallida como exitosa.
- No guardar ni imprimir contraseñas, tokens u otros datos sensibles en mensajes de depuración. Seguir el mecanismo de autenticación y las reglas de sesión acordadas con el backend.

### 3.5. Accesibilidad, rendimiento y calidad

- Usar elementos HTML semánticos, controles operables con teclado, nombres accesibles para iconos y campos, y mensajes de error asociados al elemento correspondiente.
- Optimizar imágenes y recursos; evitar animaciones, solicitudes y dependencias innecesarias. La interfaz debe seguir siendo usable si una animación no se ejecuta.
- Verificar como mínimo el flujo de registro/inicio de sesión, navegación del catálogo, visualización de perfil y rankings, canje de tienda y estados de error/carga de las operaciones conectadas.
- Probar las pantallas en tamaños móviles y de escritorio, así como con navegación por teclado.
- Mantener sincronizados los contratos del frontend con [BACKEND.md](../server/BACKEND.md) y usar el `mock-client` para validar endpoints, no como sustituto de las pruebas de la interfaz final.

### 3.6. Trabajo asistido por IA

Al pedir a una IA cambios en `client/web/`, indicar la pantalla o flujo, el comportamiento esperado, los datos del contrato de API involucrados y los estados de carga/error que deben cubrirse. Solicitar cambios acotados, coherentes con las tecnologías de esta guía y con el código existente; después revisar el diff y ejecutar las verificaciones disponibles antes de integrar el cambio.
