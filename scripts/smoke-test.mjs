import assert from "node:assert/strict";
import { randomBytes } from "node:crypto";

const apiBase = (process.env.SMOKE_API_BASE_URL ?? "http://localhost:8080/api/v1").replace(/\/+$/, "");
const sleep = (milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds));

async function request(path, { token, body, expectedStatus = 200 } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";

  const response = await fetch(`${apiBase}${path}`, {
    method: body === undefined ? "GET" : "POST",
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const payload = await response.json();
  assert.equal(
    response.status,
    expectedStatus,
    `${path}: expected HTTP ${expectedStatus}, received ${response.status}: ${JSON.stringify(payload)}`
  );
  assert.equal(payload.success, true, `${path}: ${payload.error?.message ?? "request failed"}`);
  return payload.data;
}

async function main() {
  const healthResponse = await fetch(apiBase.replace(/\/api\/v1$/, "/health"));
  assert.equal(healthResponse.status, 200, "API health endpoint must be ready");

  const catalog = await request("/games");
  assert.deepEqual(
    new Set(catalog.games.map((game) => game.name_slug)),
    new Set(["trivia", "memory"]),
    "seeded games must be present in the catalog"
  );
  for (const game of catalog.games) {
    assert.ok(game.bundle_url, `${game.name_slug} must have a published bundle`);
    const bundle = await fetch(new URL(game.bundle_url, apiBase));
    assert.equal(bundle.status, 200, `${game.name_slug} bundle must be publicly readable`);
    assert.match(await bundle.text(), /<html/i, `${game.name_slug} bundle must contain HTML`);
  }

  const unique = `${Date.now()}${Math.floor(Math.random() * 1000)}`;
  const auth = await request("/auth/register", {
    expectedStatus: 201,
    body: {
      email: `smoke-${unique}@toby.test`,
      password: randomBytes(24).toString("hex"),
      nickname: `Smoke${unique}`,
    },
  });
  const playerToken = auth.token;
  const scores = [];

  for (const game of catalog.games) {
    const session = await request("/scores/sessions", {
      token: playerToken,
      expectedStatus: 201,
      body: { game_slug: game.name_slug, game_mode: "standard" },
    });
    await sleep(1100);
    const score = await request("/scores", {
      token: playerToken,
      expectedStatus: 201,
      body: {
        game_slug: game.name_slug,
        game_mode: "standard",
        score: 2000,
        duration_seconds: 1,
        match_token: session.match_token,
        client_match_id: session.session_id,
      },
    });
    assert.equal(score.persisted, true, `${game.name_slug} score should be persisted`);
    assert.ok(score.match_id, `${game.name_slug} score should return a match id`);
    scores.push({ game, session, score });

    const replay = await request("/scores", {
      token: playerToken,
      body: {
        game_slug: game.name_slug,
        game_mode: "standard",
        score: 2000,
        duration_seconds: 1,
        match_token: session.match_token,
        client_match_id: session.session_id,
      },
    });
    assert.equal(replay.match_id, score.match_id, "duplicate score submission must be idempotent");
    assert.equal(replay.total_tobycoin, score.total_tobycoin, "idempotent replay must not grant coins twice");
  }

  const history = await request("/users/me/matches?limit=20&offset=0", { token: playerToken });
  assert.equal(history.matches.length, 2, "player history should contain one score per game");

  const rankings = await request("/rankings?period=all&limit=100");
  assert.ok(
    rankings.rankings.some((entry) => entry.player_id === auth.player.player_id),
    "registered player should appear in global rankings"
  );

  const store = await request("/store/items");
  const balance = scores[scores.length - 1].score.total_tobycoin;
  const purchase = store.items.find((item) => item.price <= balance && item.metadata?.available !== false);
  assert.ok(purchase, `store should have an available item affordable with ${balance} coins`);
  await request("/store/purchase", {
    token: playerToken,
    expectedStatus: 201,
    body: { item_id: purchase.item_id },
  });
  const inventory = await request("/users/me/inventory", { token: playerToken });
  assert.ok(inventory.items.some((item) => item.item_id === purchase.item_id), "purchased item should appear in inventory");

  const guest = await request("/auth/guest", { expectedStatus: 201, body: {} });
  const guestSession = await request("/scores/sessions", {
    token: guest.token,
    expectedStatus: 201,
    body: { game_slug: "trivia", game_mode: "standard" },
  });
  await sleep(1100);
  const guestScore = await request("/scores", {
    token: guest.token,
    body: {
      game_slug: "trivia",
      game_mode: "standard",
      score: 100,
      duration_seconds: 1,
      match_token: guestSession.match_token,
      client_match_id: guestSession.session_id,
    },
  });
  assert.equal(guestScore.persisted, false, "guest score must not be persisted");

  console.log("MVP API smoke test passed: catalog, bundles, player scores, idempotency, rankings, purchase, and guest flow.");
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
