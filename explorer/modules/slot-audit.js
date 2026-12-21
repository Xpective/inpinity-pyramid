(() => {
  "use strict";
  const network = "inpinity-pyramid-1";
  const root = "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356";
  const manifestHash = "450ae2a6de5f8cad170aeb1f5a80304671507879d4015feec13b181150f79b39";
  const bytes = s => new TextEncoder().encode(s);
  const hex = a => Array.from(a, b => b.toString(16).padStart(2, "0")).join("");
  const hash = async (...parts) => new Uint8Array(await crypto.subtle.digest("SHA-256",
    new Uint8Array(parts.flatMap(p => Array.from(p)))));
  function check(ok, reason) { if (!ok) throw Error(reason); }
  function link(row, position) {
    check(Number.isInteger(row) && row >= 1 && row <= 1000 &&
      Number.isInteger(position) && position >= 1 && position < 2*row, "Invalid coordinates");
    return ["#audit", network, root, row, position].join("/");
  }
  function parse(fragment) {
    const [, , , r, p] = fragment.split("/");
    check(link(+r, +p) === fragment, "Wrong chain, root or coordinates");
    return {row:+r, position:+p};
  }
  async function verify(page, selected, raw) {
    const {row, position, pi, phi} = selected;
    const url = link(row, position);
    check(page.network === network && page.root === root && page.version === 1, "Wrong proof identity");
    check(typeof raw === "string" && raw === page.manifest && hex(await hash(bytes(raw))) === manifestHash,
      "Manifest mismatch");
    check(Array.isArray(page.items) && page.items.length === 1, "Expected one proof");
    const v = page.items[0];
    check(v.row === row && v.position === position && Number.isInteger(v.pi) && Number.isInteger(v.phi) &&
      /^[0-9]$/.test(pi) && /^[0-9]$/.test(phi) && String(v.pi) === pi && String(v.phi) === phi &&
      Array.isArray(v.siblings) && v.siblings.length === 20, "Wrong slot, digits or path length");
    const buf = new DataView(new ArrayBuffer(18));
    buf.setBigUint64(0, BigInt(row));
    buf.setBigUint64(8, BigInt(position));
    buf.setUint8(16, v.pi);
    buf.setUint8(17, v.phi);
    let node = await hash(bytes("inpinity.slot.v1"), new Uint8Array(buf.buffer));
    let index = (row-1)**2 + position-1;
    for (const h of v.siblings) {
      check(typeof h === "string" && /^[a-f0-9]{64}$/.test(h), "Malformed path");
      const other = Uint8Array.from(h.match(/../g), pair => parseInt(pair,16));
      node = await hash(bytes("inpinity.internal.v1"), ...(index & 1 ? [other,node] : [node,other]));
      index >>= 1;
    }
    check(hex(node) === root, "Merkle root mismatch");
    return {schema:"inpinity.slot-audit.v1", network, root, url, version:1,
      manifest:raw, manifest_sha256:manifestHash,
      items:[{row, position, pi:v.pi, phi:v.phi, siblings:[...v.siblings]}],
      events:[{kind:"local_genesis_membership", at:new Date().toISOString()}],
      chain_events_collected:false};
  }
  function compare(index, rpc) {
    check(index.network === network && rpc.network === network && typeof index.height === "string" &&
      /^[1-9][0-9]{0,14}$/.test(index.height) && index.height === rpc.height &&
      typeof index.app_hash === "string" && /^[a-f0-9]{64}$/.test(index.app_hash) &&
      index.app_hash === rpc.app_hash, "Index / RPC mismatch");
  }
  if (typeof document === "undefined") {
    module.exports = {link, parse, verify, compare, network, root};
    return;
  }
  const el = id => document.getElementById(id);
  const say = (id, value, mode="") => {
    el(id).textContent = value;
    el(id).dataset.mode = mode;
  };
  async function read(path, text=false) {
    const response = await fetch(path, {cache:"no-store", signal:AbortSignal.timeout(20000)});
    check(response.ok, "Read failed · HTTP " + response.status);
    const raw = await response.text();
    check(raw.length <= 32768, "Response too large");
    return text ? raw : JSON.parse(raw);
  }
  let current, bundle, generation=0, snapshot;
  function select(data) {
    if (current?.globalIndex === data.globalIndex) return;
    generation++;
    current = data;
    bundle = null;
    el("audit-link").href = location.pathname + link(data.row, data.position);
    el("audit-export").disabled = true;
    el("audit-check").disabled = false;
    say("audit-state", "Local archive · membership unchecked");
  }
  window.slotAudit = {select, parse};
  el("audit-check").onclick = async () => {
    const token = ++generation, selected = current;
    el("audit-check").disabled = el("audit-export").disabled = true;
    bundle = null;
    say("audit-state", "Checking the draft Genesis proof…");
    try {
      const [page, raw] = await Promise.all([
        read("/api/v1/audit/proof/" + (selected.globalIndex+1) + "/1"),
        read("../artifacts/genesis/manifest.json", true)]);
      const verified = await verify(page, selected, raw);
      if (token !== generation) return;
      bundle = verified;
      say("audit-state", "Genesis membership verified locally · draft v1", "ok");
      el("audit-export").disabled = false;
    } catch (e) {
      if (token === generation) say("audit-state", "Unverified · " + e.message, "warn");
    } finally {
      if (token === generation) el("audit-check").disabled = false;
    }
  };
  el("audit-export").onclick = () => {
    if (!bundle) return;
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([JSON.stringify(bundle,null,2)], {type:"application/json"}));
    a.download = "slot-" + (current.globalIndex+1) + ".json";
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  };
  let version=0;
  async function reconcile() {
    const token = ++version;
    if (!snapshot) return;
    try {
      const rpc = await read("/api/v1/audit/checkpoint/" + snapshot.height);
      if (token !== version) return;
      compare(snapshot, rpc);
      say("audit-index", "AppHash match · state " + rpc.height, "ok");
    } catch (e) {
      if (token === version) say("audit-index", "Unconfirmed · " + e.message, "warn");
    }
  }
  el("audit-file").onchange = async event => {
    const token = ++version;
    snapshot = null;
    say("audit-index", "Reading index…");
    try {
      const file = event.target.files[0];
      check(file && file.size <= 4096, "Invalid index file");
      const data = JSON.parse(await file.text());
      if (token !== version) return;
      compare(data, data);
      snapshot = data;
      reconcile();
    } catch {
      if (token === version) say("audit-index", "Invalid index checkpoint", "warn");
    }
  };
  async function monitor() {
    const [peers, manifest] = await Promise.allSettled([
      read("/api/v1/audit/peers"), read("../artifacts/genesis/manifest.json", true).then(s=>hash(bytes(s)))]);
    say("audit-peers", peers.value?.peers ?? "Unavailable");
    const ok = manifest.value && hex(manifest.value) === manifestHash;
    say("audit-manifest", ok ? "Manifest matches" : "Manifest unavailable or changed", ok?"ok":"warn");
    await reconcile();
    setTimeout(monitor, 30000);
  }
  new MutationObserver(() => {
    const value = el("live-root").textContent;
    say("audit-root", value === root ? "RPC profile root matches" : value === "—" ?
      "Root unavailable" : "Genesis root mismatch", value === root ? "ok":"warn");
  }).observe(el("live-root"), {childList:true});
  monitor();
})();
