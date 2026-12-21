"use strict";

function inspectDrill(report) {
  const d = report.subbatch;
  const hash = x => typeof x === "string" && /^[0-9a-f]{64}$/.test(x);
  if (!d || d.schema !== "inpinity.isbp.drill.v0" || d.group !== 16 ||
      typeof d.network !== "string" || !/^inpinity-drill-[0-9a-f]{12}$/.test(d.network) ||
      report.network !== d.network || d.first !== 2 || d.blocks !== 100 ||
      report.matched_blocks !== d.blocks || !Array.isArray(report.matched_heights) ||
      report.matched_heights.length !== 2 || report.matched_heights[0] !== 2 ||
      report.matched_heights[1] !== 101 || !Array.isArray(d.transactions) ||
      ![d.index_sha256, d.archive_sha256, d.roots_sha256, d.fingerprint].every(hash)) {
    throw Error("Invalid drill context");
  }
  const blocks = new Map();
  let last = 1, occupied = 0;
  for (const tx of d.transactions) {
    const list = blocks.get(tx.height) || [];
    if (!Number.isInteger(tx.height) || tx.height < 2 || tx.height < last || tx.height > 101 ||
        tx.index !== list.length || tx.index >= 8192*16 || !hash(tx.txid) ||
        !Number.isInteger(tx.code) || tx.code < 0 || tx.code > 4294967295) {
      throw Error("Invalid transaction order");
    }
    if (tx.index % 16 === 0) occupied++;
    last = tx.height;
    list.push(tx);
    blocks.set(last, list);
  }
  if (occupied !== d.occupied) throw Error("Incorrect occupancy");
  return blocks;
}

function navigatorView() {
  const el = id => document.getElementById(id);
  let blocks = new Map(), generation = 0;
  function show() {
    const i = el("batch").valueAsNumber;
    const items = el("items");
    items.replaceChildren();
    if (!Number.isInteger(i) || i < 0 || i > 8191) {
      el("offset").textContent = "Choose a whole number from 0 to 8191.";
      return;
    }
    const txs = (blocks.get(Number(el("height").value)) || []).slice(i*16, (i+1)*16);
    const ns = Math.floor(i*6000000000/8192);
    el("offset").textContent = "Virtual offset " + ns + " ns · " +
      (txs.length ? txs.length + " committed" : "Empty position");
    for (const tx of txs) {
      const row = document.createElement("div");
      row.className = "wide";
      const title = document.createElement("dt"), value = document.createElement("dd");
      title.textContent = "TX " + tx.index + " · " + (tx.code ? "Failed · code " + tx.code : "Succeeded");
      value.textContent = tx.txid;
      row.append(title, value);
      items.append(row);
    }
  }
  el("height").onchange = () => { el("batch").value = "0"; show(); };
  el("batch").oninput = show;
  el("report").onchange = async () => {
    const turn = ++generation;
    el("view").hidden = true;
    blocks = new Map();
    for (const id of ["network","range","digest","items","offset","height"]) el(id).replaceChildren();
    el("status").textContent = "Reading…";
    try {
      const file = el("report").files[0];
      if (!file || file.size > 2097152) throw Error();
      const report = JSON.parse(await file.text());
      if (turn !== generation) return;
      blocks = inspectDrill(report);
      const d = report.subbatch;
      el("network").textContent = d.network;
      el("digest").textContent = d.index_sha256;
      el("range").textContent = "2–101 · " + d.occupied + " occupied positions";
      for (let h=2; h<=101; h++) {
        el("height").add(new Option(h + " · " + (blocks.get(h)?.length || 0) + " TX", String(h)));
      }
      el("height").value = String(blocks.keys().next().value || 2);
      el("batch").value = "0";
      show();
      el("status").textContent = d.transactions.length + " reported transactions · local file";
      el("view").hidden = false;
    } catch {
      if (turn === generation) el("status").textContent = "Report rejected. Check size, schema and block order.";
    }
  };
}

navigatorView();

function monitorBatches() {
  const el = id => document.getElementById(id);
  const control = el("watch"), groups = el("live-group");
  let active = false, token = 0, timer, request, last;
  function clear(message) {
    for (const id of ["observed-height","included","failed","pending","observed-id","remaining","peer-count","votes","interval","checkpoint","boundary"]) el(id).textContent = "—";
    groups.replaceChildren();
    groups.disabled = true;
    groups.onchange = null;
    el("group-summary").textContent = "";
    el("observation").textContent = message;
  }
  async function poll(turn) {
    let delay = 6000;
    const controller = new AbortController();
    request = controller;
    const timeout = setTimeout(() => controller.abort(), 12000);
    try {
      const endpoint = last ? "/api/v1/subbatch/after/" + last.height : "/api/v1/subbatch";
      const response = await fetch(endpoint, {signal:request.signal, cache:"no-store"});
      if (!response.ok) throw Error();
      const d = await response.json();
      if (turn !== token) return;
      const n = d.transactions, stamp = Date.parse(d.timestamp);
      if (d.network !== "inpinity-pyramid-1" || d.group !== 16 || !Number.isFinite(stamp) ||
          !/^\d+$/.test(d.height) || !/^\d+$/.test(d.pending) || !/^[0-9a-f]{64}$/.test(d.block) ||
          !Number.isInteger(n) || n < 0 || n > 131072 || !Array.isArray(d.failures) ||
          d.failures.length !== Math.ceil(n/16) ||
          d.failures.some((v,i) => !Number.isInteger(v) || v < 0 || v > Math.min(16,n-i*16))) throw Error();
      if (typeof d.height !== "string" || !/^[1-9]\d{0,18}$/.test(d.height) ||
          !/^[0-9a-f]{64}$/.test(d.previous)) throw Error();
      const height = BigInt(d.height);
      const delta = last ? height - last.height : null;
      if (delta !== null && (delta < 0n || (delta === 0n && d.block !== last.block) ||
          (delta === 1n && d.previous !== last.block))) {
        token++;
        clear("Conflicting block history. Stop and restart monitoring to reset.");
        return;
      }
      const history = d.backfill ?? [];
      if (!Array.isArray(history) || history.length > 8) throw Error();
      let cursor = d, recovered = 0, included = 0, failed = 0;
      for (const row of history.slice().reverse()) {
        if (!last || BigInt(cursor.height) <= last.height + 1n) break;
        if (row.network !== d.network || row.block !== cursor.previous ||
            BigInt(row.height) + 1n !== BigInt(cursor.height) ||
            !/^[0-9a-f]{64}$/.test(row.previous) ||
            !Number.isSafeInteger(row.transactions) || row.transactions < 0 ||
            !Array.isArray(row.failures) || row.failures.length !== Math.ceil(row.transactions/16) ||
            row.failures.some((v,i) => !Number.isInteger(v) || v < 0 ||
                v > Math.min(16,row.transactions-i*16))) throw Error();
        recovered++;
        included += row.transactions;
        failed += row.failures.reduce((a,b) => a+b, 0);
        cursor = row;
      }
      if (last && BigInt(cursor.height) === last.height + 1n && cursor.previous !== last.block) {
        token++;
        clear("Conflicting backfill. Stop and restart monitoring to reset.");
        return;
      }
      const missing = (delta ?? 0n) - 1n - BigInt(recovered);
      const gap = (missing > 0n ? missing + (missing === 1n ? " block" : " blocks") + " not sampled · " : "") +
        (recovered ? recovered + " recovered · " + included + " TX · " + failed + " failed · " : "");
      const health = d.health;
      const interval = Date.parse(health.next_time) - stamp;
      if (!/^\d+$/.test(d.remaining) || !/^\d+$/.test(health.peers) ||
          !/^\d+$/.test(health.boundary) || !/^[0-9a-f]{64}$/.test(health.app_hash) ||
          !Number.isInteger(health.signed) || !Number.isInteger(health.total) ||
          health.signed < 0 || health.total < health.signed || !Number.isFinite(interval)) throw Error();
      if (BigInt(d.remaining) > 0n) delay = 2300;
      last = {height, block:d.block};
      const selected = groups.value;
      const age = Date.now()-stamp;
      clear(gap + (age > 60000 || age < -10000 ? "Stale block or clock mismatch · " : "RPC sample · ") + d.timestamp);
      el("observed-height").textContent = d.height;
      el("observed-id").textContent = d.block;
      el("pending").textContent = d.pending;
      el("remaining").textContent = d.remaining;
      el("peer-count").textContent = health.peers;
      el("votes").textContent = health.total ? health.signed + " / " + health.total : "—";
      el("interval").textContent = interval >= 0 ? interval + " ms" : "Clock mismatch";
      el("checkpoint").textContent = health.app_hash;
      el("boundary").textContent = health.boundary === "0" ? "None reached" : health.boundary;
      el("included").textContent = n;
      el("failed").textContent = d.failures.reduce((a,b) => a+b, 0);
      if (n) {
        groups.disabled = false;
        d.failures.forEach((v,i) => groups.add(new Option("Group " + i, String(i))));
        if (selected && Number(selected) < groups.length) groups.value = selected;
        groups.onchange = () => {
          const i = Number(groups.value);
          el("group-summary").textContent = "TX indices " + i*16 + "–" + Math.min(n-1,i*16+15) +
            " · " + d.failures[i] + " failed";
        };
        groups.onchange();
      } else el("group-summary").textContent = "Empty block · 0 occupied groups";
    } catch {
      if (turn === token) clear("Observation unavailable. Retrying…");
    } finally {
      clearTimeout(timeout);
      if (active && turn === token) timer = setTimeout(() => poll(turn), delay);
    }
  }
  control.onclick = () => {
    last = null;
    active = !active;
    token++;
    clearTimeout(timer);
    request?.abort();
    control.setAttribute("aria-pressed", String(active));
    control.textContent = active ? "Stop monitoring" : "Start monitoring";
    clear(active ? "Reading local node…" : "Monitoring off.");
    if (active) poll(token);
  };
}

monitorBatches();
