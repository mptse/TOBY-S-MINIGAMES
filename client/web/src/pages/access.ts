import { escapeHtml } from "../lib/view";

export function renderAccess(mode: "login" | "register", message = ""): string {
  const registering = mode === "register";
  return `
    <section class="access-layout">
      <div class="access-card">
        <div class="access-form-side">
          <a class="text-back-link" href="#/games">← Volver a los minijuegos</a>
          <div class="section-kicker">Bienvenido a la manada</div>
          <h1>${registering ? "Crea tu cuenta" : "Qué bueno verte"}</h1>
          <p class="muted-copy">${registering ? "Guarda tu progreso y vuelve a tus juegos favoritos." : "Entra para ver tu progreso y seguir jugando."}</p>

          <form class="stack-form" data-form="access" data-mode="${mode}">
            ${registering ? `
              <label>
                <span>Nombre de jugador</span>
                <input name="nickname" autocomplete="nickname" required minlength="2" placeholder="¿Cómo te llamamos?" />
              </label>
            ` : ""}
            <label>
              <span>Correo electrónico</span>
              <input name="email" type="email" autocomplete="email" required placeholder="tu@correo.com" />
            </label>
            <label>
              <span>Contraseña</span>
              <input name="password" type="password" autocomplete="${registering ? "new-password" : "current-password"}" required minlength="8" placeholder="Al menos 8 caracteres" />
            </label>
            <p class="form-message" role="status">${escapeHtml(message)}</p>
            <button class="button button-gold button-wide" type="submit">${registering ? "Crear cuenta" : "Iniciar sesión"}</button>
          </form>

          <p class="access-switch">
            ${registering ? "¿Ya tienes cuenta?" : "¿Primera vez por aquí?"}
            <a href="#/access?mode=${registering ? "login" : "register"}">${registering ? "Inicia sesión" : "Regístrate"}</a>
          </p>
          <div class="access-divider"><span>o</span></div>
          <button class="button button-quiet button-wide" type="button" data-action="guest-login">Explorar como invitado</button>
          <p class="fine-print">Las partidas de invitado no se guardan en el perfil ni en las clasificaciones.</p>
        </div>
        <div class="access-art">
          <img src="/assets/mascots_banner.png" alt="Toby y sus amigos listos para jugar" />
          <div class="art-caption">
            <span>Un juego más, una historia nueva.</span>
            <strong>¡Vamos, Toby!</strong>
          </div>
        </div>
      </div>
    </section>
  `;
}
