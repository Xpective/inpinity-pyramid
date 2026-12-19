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
  let busy = false;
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
