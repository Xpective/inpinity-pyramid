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
