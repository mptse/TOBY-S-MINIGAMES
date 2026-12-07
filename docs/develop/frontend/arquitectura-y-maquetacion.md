# Arquitectura y maquetación del frontend

## 1. Propósito y alcance

Este documento describe la arquitectura y la interfaz que están implementadas actualmente en `client/web/`. Es una referencia del estado del código, no una propuesta de tecnologías futuras. El cliente temporal `client/mock-client/` es independiente y no forma parte de esta arquitectura.

El frontend ofrece una aplicación de una sola página (SPA): conserva una estructura común y cambia el contenido principal según la ruta. Las vistas consultan el backend para mostrar datos reales; no reemplazan las reglas de negocio ni la autorización del servidor.

## 2. Tecnologías actuales

| Área | Implementación |
| :--- | :--- |
| Lenguaje | TypeScript con módulos ES |
| Herramienta de desarrollo y compilación | Vite |
| Interfaz | HTML semántico generado por módulos TypeScript y CSS propio |
| Navegación | Rutas basadas en el fragmento URL (`#/...`) |
| Comunicación con la API | Fetch API encapsulada en un cliente HTTP común |
| Tipografía | Fredoka para títulos y Nunito para texto; se cargan desde Google Fonts |
| Recursos gráficos | Imágenes locales en `public/assets/` y recursos del backend |

En la configuración actual,los estilos se encuentran en `src/styles.css`. El proyecto requiere Node.js para instalar dependencias y ejecutar los scripts de Vite definidos en `package.json`.

## 3. Estructura y responsabilidades

```text
client/web/
├── index.html                 # Cascarón HTML compartido de la aplicación
├── public/assets/             # Mascotas y recursos gráficos locales
└── src/
    ├── main.ts                # Inicio, rutas, navegación y eventos globales
    ├── config.ts              # URL base de la API
    ├── session.ts             # Identidad y restauración de sesión
    ├── styles.css             # Sistema visual, componentes y responsive
    ├── api/
    │   ├── core/              # Cliente HTTP, errores y tipos comunes
    │   └── modules/           # Acceso, usuarios, juegos, rankings, tienda, etc.
    ├── pages/                 # Renderizado de cada pantalla
    └── lib/
        ├── view.ts            # Escape HTML, formatos, estados y utilidades de vista
        ├── sound.ts           # Efectos de interfaz y música ambiental opcional
        └── game-host.ts       # Integración y ciclo de vida del minijuego
```

### Capas

1. **Cascarón común (`index.html`):** contiene encabezado, navegación de escritorio y móvil, área principal `#app`, pie de página, enlace para saltar al contenido y región accesible para notificaciones.
2. **Aplicación y navegación (`main.ts`):** inicializa servicios y sesión, interpreta la ruta, selecciona la vista, actualiza el encabezado y gestiona eventos mediante delegación (`data-action` y `data-form`).
3. **Vistas (`pages/`):** cada módulo construye el contenido de una pantalla y solicita los datos necesarios usando las funciones de API. El contenido devuelto se inserta en `#app`.
4. **Estado de sesión (`session.ts`):** mantiene la identidad activa (jugador o invitado), restaura la sesión y coordina su limpieza con el cliente HTTP.
5. **Acceso a datos (`api/`):** los módulos por dominio usan el `HttpClient` compartido. Este centraliza URL base, Fetch, token, lectura de respuestas y errores HTTP.
6. **Utilidades e integración (`lib/`):** agrupa comportamiento de presentación reutilizable y el anfitrión que integra los paquetes de minijuegos.
7. **Presentación (`styles.css` y `public/assets/`):** define la identidad visual global, componentes y adaptación a distintos tamaños.

### Flujo de navegación y datos

```text
index.html
    └── main.ts
        ├── interpreta #/ruta y selecciona pages/*
        ├── la vista consulta api/modules/*
        │       └── HttpClient → Fetch API → backend REST
        └── inserta el marcado en #app y actualiza la interfaz
```

Las rutas se expresan como fragmentos URL, por ejemplo `#/games`, `#/game/{slug}` o `#/rankings?period=weekly`. Al cambiar el fragmento, la aplicación vuelve a renderizar la pantalla correspondiente sin recargar el documento. Los formularios y acciones se atienden desde manejadores globales en `main.ts`, evitando registrar listeners por cada elemento vuelto a renderizar.

## 4. Mapa de pantallas

| Ruta | Pantalla y contenido principal |
| :--- | :--- |
| `#/games` | Inicio con bloque de bienvenida, buscador, filtros por categoría y catálogo en tarjetas. |
| `#/access` | Inicio de sesión, registro y acceso de invitado. |
| `#/game/{slug}` | Detalle del minijuego, acción para jugar, contenedor de juego integrado y reseñas. |
| `#/rankings` | Clasificación general o por juego, con periodos histórico, diario y semanal. |
| `#/shop` | Tienda, saldo, categorías, tarjetas de artículos y acciones de canje/equipamiento. |
| `#/profile` | Identidad y estadísticas, progreso por juego, edición de perfil, inventario, partidas recientes y reportes. |
| `#/report` | Formulario para informar un problema asociado opcionalmente a un juego. |
| `#/admin` | Moderación de reportes y, para administradores, herramientas de catálogo y roles. |

Las vistas muestran también estados de carga, error, falta de datos o acceso restringido cuando corresponde. La visibilidad de controles según sesión o rol es una ayuda de interfaz: el backend sigue siendo responsable de autorizar las operaciones.

## 5. Maquetación

### Estructura global

```text
┌──────────────────────────────────────────────────────────┐
│ Encabezado: marca | navegación | saldo | cuenta/acciones │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ Contenido de la ruta dentro de #app                      │
│ (catálogo, formulario, perfil, juego, tabla, etc.)       │
│                                                          │
├──────────────────────────────────────────────────────────┤
│ Pie: marca | mensaje | informar un problema              │
└──────────────────────────────────────────────────────────┘
                      Región de notificaciones
```

En escritorio, la navegación principal y las acciones de cuenta se muestran en una fila. En móvil, la navegación principal se sustituye por un botón que despliega el menú; el saldo y el acceso a la cuenta permanecen en el encabezado. La navegación administrativa se muestra solo para roles de moderación o administración.

### Composición de las vistas

- **Inicio y catálogo:** un hero ilustrado precede a la búsqueda, los filtros y una cuadrícula de tarjetas. Si no hay sesión de usuario, se incluye una invitación a crear cuenta.
- **Acceso:** tarjeta de dos columnas con formulario y arte; en pantallas estrechas pasa a una sola columna.
- **Detalle del juego:** arte y descripción en una cabecera; el juego integrado y el panel de reseñas aparecen debajo.
- **Perfil:** banner de identidad/estadísticas, tarjetas de progreso y secciones en paneles para edición, inventario, partidas y reportes.
- **Tienda:** encabezado con saldo, filtros y cuadrícula de artículos.
- **Rankings:** filtros de juego y periodo, seguidos de una tabla desplazable horizontalmente si el ancho lo requiere.
- **Administración:** paneles separados para reportes, catálogo y roles según los permisos de la identidad.

### Guía visual implementada

- **Tema:** oscuro, inspirado en una caverna; superficies en tonos violeta y acentos dorados.
- **Colores base CSS:** fondo `#14121f`, panel `#1c192d`, violeta `#5f50ad`, violeta claro `#7b6be6`, acento dorado `#ffd152`, texto `#f8fafc`.
- **Tipografía:** Fredoka en encabezados y elementos de marca; Nunito para el resto de la interfaz.
- **Contenedores:** ancho máximo de contenido de 1240 px, con márgenes laterales fluidos.
- **Componentes visuales:** botones, campos, chips de filtro, tarjetas, paneles, tablas, avisos, estados vacíos, mensajes de formulario y notificaciones tipo toast.
- **Imágenes:** las tarjetas y avatares usan recursos del catálogo con imágenes de reemplazo cuando un recurso no carga.

## 6. Diseño adaptable y accesibilidad

La hoja de estilos define ajustes progresivos en los puntos de corte de 1200, 1000, 760 y 540 px. Las cuadrículas se reducen de tres columnas a dos y después a una; los paneles de varias columnas se apilan y el menú cambia a su versión móvil. La base establece un ancho mínimo de 320 px.

La interfaz implementa:

- HTML semántico, etiquetas asociadas a campos y nombres accesibles para controles.
- Enlace para saltar al contenido y foco visible en enlaces, botones y campos.
- El buscador resalta su contenedor al recibir foco; las tarjetas interactivas destacan cuando se navega hasta uno de sus controles.
- Regiones `aria-live`, estados de carga y mensajes de error/éxito.
- Botón de menú con `aria-expanded` y navegación activa marcada con `aria-current`.
- Respeto a `prefers-reduced-motion` para reducir animaciones y transiciones.

## 7. Integración de minijuegos

La pantalla de detalle utiliza el módulo `lib/game-host.ts` para cargar el paquete publicado del juego dentro de un contenedor de la plataforma. El anfitrión crea una sesión de juego, expone la interfaz `PlatformSDK`, permite solicitar pantalla completa y envía el resultado al módulo de puntuaciones. El módulo de juego se desacopla visualmente del resto de la página mediante un Shadow DOM cerrado.

## 8. Configuración y ejecución

La URL de la API se configura con `VITE_API_BASE_URL`; si no se define, el cliente usa `http://localhost:8080/api/v1`. Los scripts disponibles en `client/web/package.json` son:

```powershell
npm install
npm run dev
npm run typecheck
npm run build
```

Vite sirve el frontend localmente en `http://127.0.0.1:5173`. Para probar operaciones conectadas se requiere que el backend esté disponible y que la URL configurada sea correcta.

## 9. Límites y evolución

- Mantener una sola instancia de `HttpClient` y los módulos API existentes; no duplicar llamadas HTTP en las pantallas.
- Consultar los contratos del backend antes de cambiar rutas, campos o reglas de negocio.
- No tratar la navegación ni la ocultación de controles como mecanismos de seguridad.
- Al ampliar la interfaz, conservar el cascarón común, los estados de carga/error/vacío, el diseño responsive y la navegación accesible.
- La lista de etapas de desarrollo está en [checklist.md](./checklist.md); sus criterios describen alcance y verificación, mientras que este documento resume la arquitectura existente.
