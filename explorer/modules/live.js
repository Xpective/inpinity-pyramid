(() => {
  "use strict";
  const el = (id) => document.getElementById(id);
  const put = (id, value) => { el(id).textContent = String(value ?? "—"); };
  const count = (value) => /^\d+$/.test(String(value)) ? BigInt(value).toLocaleString("en-US") : "—";
  const hex = (value) => {
    const bytes = atob(value);
    if (bytes.length !== 32) throw new Error("Invalid digest length");
    return Array.from(bytes, c => c.charCodeAt(0).toString(16).padStart(2, "0")).join("");
  };
  const get = async (path) => {
    const response = await fetch("/api/v1/" + path, {cache: "no-store", signal: AbortSignal.timeout(4500)});
    if (!response.ok) throw new Error("Endpoint unavailable (HTTP " + response.status + ")");
    return response.json();
  };
  const mark = (id, label, mode) => { put(id, label); el(id).dataset.mode = mode; };
  const clear = (ids) => ids.forEach(id => put(id, "—"));
  let busy = false, previous = null;
  async function refresh() {
    if (busy) return;
    busy = true;
    el("live-refresh").disabled = true;
    try {
      const [status, validators, genesis, pi, phi, ref] = await Promise.allSettled([
        get("status"), get("validators"), get("genesis"), get("digits/pi"), get("digits/phi"), get("reference")
      ]);
      let chain = null;
      try {
        if (status.status !== "fulfilled") throw status.reason;
        const {node_info: node, sync_info: sync, validator_info: val} = status.value.result;
        if (typeof node.network !== "string" || !/^\d+$/.test(sync.latest_block_height) || typeof sync.catching_up !== "boolean") throw new Error("Invalid status");
        const time = Date.parse(sync.latest_block_time);
        if (!Number.isFinite(time)) throw new Error("Invalid block time");
        chain = node.network;
        const height = BigInt(sync.latest_block_height);
        const delta = previous && previous.chain === chain ? Number(height - previous.height) : 0;
        if (!previous || previous.chain !== chain || delta !== 0) {
          put("audit-time", delta > 0 && time > previous.time ?
            ((time - previous.time) / delta / 1000).toFixed(3) + " s" : "Sampling…");
          previous = {chain, height, time};
        }
        const age = Date.now() - time;
        const fresh = age >= -10000 && age <= 30000;
        const live = fresh && !sync.catching_up;
        mark("live-status", live ? "RPC online · recent block" : sync.catching_up ? "Node catching up" : "RPC online · block time stale or clock differs", live ? "ok" : "warn");
        put("live-chain", chain);
        put("live-height", count(sync.latest_block_height));
        put("live-time", new Date(time).toISOString());
        put("live-block-hash", sync.latest_block_hash);
        put("live-app-hash", sync.latest_app_hash);
        put("live-voting-power", count(val?.voting_power));
        put("chain-status", `RPC: ${chain} · reported height ${sync.latest_block_height}`);
      } catch (_) {
        previous = null;
        put("audit-time","—");
        mark("live-status", "RPC / local bridge unavailable", "warn");
        clear(["live-chain", "live-height", "live-time", "live-block-hash", "live-app-hash", "live-voting-power"]);
        put("chain-status", "Chain RPC unavailable · no live state claimed");
      }
      try {
        if (validators.status !== "fulfilled" || !chain) throw new Error();
        put("live-validators", count(validators.value.result.total));
        put("live-validator-height", count(validators.value.result.block_height));
      } catch (_) { clear(["live-validators", "live-validator-height"]); }
      try {
        if (genesis.status !== "fulfilled") throw genesis.reason;
        const g = genesis.value;
        const root = hex(g.genesis_slot_root);
        const piHash = hex(g.pi_digits_sha256), phiHash = hex(g.phi_digits_sha256);
        put("live-slots", count(g.slot_count)); put("live-rows", count(g.complete_rows));
        put("live-root", root); put("live-pi-hash", piHash); put("live-phi-hash", phiHash);
        put("live-pi-length", count(g.pi_digits_length)); put("live-phi-length", count(g.phi_digits_length));
        const readDigits = (entry, seq) => {
          if (entry.status !== "fulfilled") return null;
          const d = entry.value;
          return d.sequence === seq && String(d.start_index) === "0" && /^\d{10}$/.test(d.digits) ? d.digits : null;
        };
        const pd = readDigits(pi, "pi"), fd = readDigits(phi, "phi");
        put("live-pi", pd); put("live-phi", fd);
        if (ref.status !== "fulfilled" || !chain) {
          mark("live-integrity", "REST reachable · local reference or RPC unavailable", "warn");
        } else {
          const r = ref.value;
          const match = chain === "inpinity-pyramid-1" && String(g.complete_rows) === r.complete_rows && String(g.slot_count) === r.slot_count &&
            String(g.pi_digits_length) === r.stored_digits_length && String(g.phi_digits_length) === r.stored_digits_length &&
            piHash === r.pi_stored_sha256 && phiHash === r.phi_stored_sha256 && root === r.draft_genesis_slot_root;
          const digitsMatch = pd === r.pi_first_10 && fd === r.phi_first_10;
          if (!match || (pd !== null && pd !== r.pi_first_10) || (fd !== null && fd !== r.phi_first_10)) {
            mark("live-integrity", "Production reference mismatch · inspect before use", "warn");
          } else if (!digitsMatch) {
            mark("live-integrity", "Metadata matches · digit endpoint check incomplete", "warn");
          } else {
            mark("live-integrity", "Reported metadata and samples match local production reference", "ok");
          }
        }
      } catch (_) {
        mark("live-integrity", "Pyramid REST unavailable or invalid", "warn");
        clear(["live-slots", "live-rows", "live-root", "live-pi-hash", "live-phi-hash", "live-pi-length", "live-phi-length", "live-pi", "live-phi"]);
      }
    } finally {
      put("live-checked", new Date().toLocaleTimeString());
      busy = false;
      el("live-refresh").disabled = false;
    }
  }
  el("live-refresh").addEventListener("click", refresh);
  async function poll() { await refresh(); setTimeout(poll, 5000); }
  poll();
})();

(() => {
  "use strict";
  const input = document.getElementById("profile-file");
  if (!input) return;
  const output = document.getElementById("profile-output");
  const status = document.getElementById("profile-state");
  const field = (tag, text, css) => {
    const node = document.createElement(tag);
    node.textContent = text;
    if (css) node.className = css;
    return node;
  };
  const units = value => {
    if (typeof value !== "string" || !/^\d{1,78}$/.test(value)) throw Error();
    return BigInt(value).toLocaleString("en-US");
  };
  document.getElementById("profile-open").addEventListener("click", () => input.click());
  input.addEventListener("change", async () => {
    const file = input.files[0];
    if (!file) return;
    input.value = "";
    output.replaceChildren();
    status.textContent = "Reading local report…";
    try {
      if (file.size > 8388608) throw Error();
      const p = JSON.parse(await file.text());
      const rows = Object.entries(p.validators);
      if (p.schema !== "inpinity.validator-profile.v1" || p.network !== "inpinity-pyramid-1" ||
          !Number.isSafeInteger(p.sdk_height) || p.sdk_height < 1 || p.sdk_height + 2 !== p.comet_height ||
          p.window.heights[1] !== p.comet_height || rows.length < 1 || rows.length > 1000 ||
          rows.length !== p.window.last_set.size) throw Error();
      const fragment = document.createDocumentFragment();
      const grid = field("div", "", "live-grid");
      for (const [label, value] of [["Bonded · " + p.denom, units(p.bonded_units)],
        ["Supply · " + p.denom, units(p.supply_units)], ["Validators", rows.length],
        ["Largest power share", p.window.last_set.largest_share]]) {
        const card = field("div", "", "live-metric");
        card.append(field("span", label), field("strong", value));
        grid.append(card);
      }
      fragment.append(grid);
      for (const [address, v] of rows) {
        if (!/^[0-9A-F]{40}$/.test(address)) throw Error();
        const votes = p.window.participation[address];
        const details = field("dl", "", "live-detail");
        const line = (name, value) => {
          const item = field("div", "", "wide");
          item.append(field("dt", name), field("dd", value));
          details.append(item);
        };
        line("Operator", v.operator);
        line("Commits / active heights", votes.commit + " / " + votes.active + " · absent " + votes.absent + " · nil " + votes.nil);
        line("Power · self · delegated · rounding", [v.power, v.self_units, v.external_units, v.rounding_units].map(units).join(" · "));
        const coins = Object.entries(v.rewards);
        if (!coins.length) line("Outstanding rewards", "None reported");
        for (const [denom, coin] of coins) {
          line(denom + " · outstanding / included commission / remaining",
            [coin.outstanding, coin.commission_included, coin.remaining].join(" / "));
        }
        fragment.append(details);
      }
      output.replaceChildren(fragment);
      status.textContent = "Local snapshot · unverified · SDK " + p.sdk_height + " · CometBFT " + p.comet_height +
        " · participation " + p.window.heights.join("–") + " · base units";
    } catch {
      status.textContent = "Could not read this profile. Choose a validator-profile.v1 JSON file up to 8 MiB.";
    }
  });
})();
