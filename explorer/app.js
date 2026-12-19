(() => {
  "use strict";
  const GENESIS_BASE = "../artifacts/genesis/";
  const MAX_VISIBLE_ROWS = 20;
  const state = { manifest: null, pi: "", phi: "", verified: false, rows: 7, startRow: 1, row: 2, position: 1, layer: "both", mirrorOverlay: true };
  let researchPath=null;
  const researchPoints=new Map();
  const byId = (id) => document.getElementById(id);
  const el = {
    status: byId("data-status"), source: byId("source-note"), pyramid: byId("pyramid"),
    layer: byId("layer-select"), rows: byId("rows-range"), rowsOutput: byId("rows-output"),
    rowsLabel: byId("row-count-label"), startRows: byId("start-range"), startOutput: byId("start-output"), mirror: byId("mirror-toggle"), coordinate: byId("selected-coordinate"),
    globalIndex: byId("global-index"), decimalIndex: byId("decimal-index"), mirrorPosition: byId("mirror-position"),
    axisPosition: byId("axis-position"), piMirror: byId("pi-mirror-match"), phiMirror: byId("phi-mirror-match"),
    digitMatch: byId("digit-match"), piDigit: byId("digit-pair").querySelector(".pi-card strong"),
    phiDigit: byId("digit-pair").querySelector(".phi-card strong"), copy: byId("copy-json"), copyStatus: byId("copy-status")
  };

  function setStatus(message, mode) {
    el.status.textContent = message;
    el.status.dataset.mode = mode || "info";
  }

  async function sha256Hex(bytes) {
    if (!globalThis.crypto || !globalThis.crypto.subtle) return null;
    const digest = await globalThis.crypto.subtle.digest("SHA-256", bytes);
    return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
  }

  async function fetchJson(url) {
    const response = await fetch(url, { cache: "no-cache" });
    if (!response.ok) throw new Error("HTTP " + response.status + " for " + url);
    return response.json();
  }

  async function fetchDigits(filename, expectedHash, expectedLength) {
    if (typeof DecompressionStream === "undefined") throw new Error("Browser gzip decompression is unavailable.");
    const response = await fetch(GENESIS_BASE + filename, { cache: "no-cache" });
    if (!response.ok) throw new Error("Could not load " + filename + " (HTTP " + response.status + ").");
    const compressed = await response.arrayBuffer();
    const stream = new Blob([compressed]).stream().pipeThrough(new DecompressionStream("gzip"));
    const bytes = await new Response(stream).arrayBuffer();
    const hash = await sha256Hex(bytes);
    const digits = new TextDecoder("ascii", { fatal: true }).decode(bytes);
    if (!/^[0-9]+$/.test(digits)) throw new Error(filename + " contains non-digit data.");
    if (digits.length !== expectedLength) throw new Error(filename + " length does not match the manifest.");
    if (hash && hash !== expectedHash) throw new Error(filename + " SHA-256 does not match the manifest.");
    return { digits, hash };
  }

  async function loadGenesis() {
    try {
      state.manifest = await fetchJson(GENESIS_BASE + "manifest.json");
      const manifest = state.manifest;
      if (manifest.schema_version !== 1 || !Number.isInteger(manifest.N) || manifest.N < 3) throw new Error("Unsupported or invalid genesis manifest.");
      const results = await Promise.all([
        fetchDigits("pi_dec.bin.gz", manifest.pi_dec_sha256, manifest.N),
        fetchDigits("phi_dec.bin.gz", manifest.phi_dec_sha256, manifest.N)
      ]);
      state.pi = results[0].digits;
      state.phi = results[1].digits;
      state.verified = Boolean(results[0].hash && results[1].hash);
      setStatus(state.verified ? "Genesis digits verified · SHA-256" : "Genesis loaded · hash API unavailable", state.verified ? "ok" : "info");
      el.source.textContent = (state.verified ? "Verified genesis dataset" : "Loaded dataset; cryptographic browser verification unavailable") +
        " · N = " + manifest.N.toLocaleString() + " decimal digits each · Pi SHA-256 " +
        manifest.pi_dec_sha256 + " · Phi SHA-256 " + manifest.phi_dec_sha256;
    } catch (error) {
      if (state.manifest && state.manifest.pi_dec_first_10 && state.manifest.phi_dec_first_10) {
        state.pi = state.manifest.pi_dec_first_10;
        state.phi = state.manifest.phi_dec_first_10;
        state.verified = false;
        setStatus("Reference preview only · full data unavailable", "warn");
        el.source.textContent = "Limited preview from manifest first-ten reference digits. Full compressed datasets could not be loaded or verified: " + error.message;
      } else {
        state.pi = "1415926535";
        state.phi = "6180339887";
        state.verified = false;
        setStatus("Unverified built-in reference preview", "warn");
        el.source.textContent = "Only documented first-ten reference digits are shown. Manifest unavailable; no dataset verification is claimed.";
      }
    }
    const availableRows = Math.max(2, Math.floor(Math.sqrt(state.pi.length + 1)));
    const maxRows = Math.min(MAX_VISIBLE_ROWS, availableRows);
    el.rows.max = String(maxRows);
    state.rows = Math.min(state.rows, maxRows);
    el.rows.value = String(state.rows);
    const requested = new URLSearchParams(location.search).get("slot");
    if (requested && /^[1-9][0-9]{0,6}$/.test(requested) && Number(requested)<=availableRows*availableRows) {
      const slot=Number(requested);
      state.row=Math.floor(Math.sqrt(slot-1))+1;
      state.position=slot-(state.row-1)**2;
      state.startRow=Math.max(1,state.row-Math.floor(state.rows/2));
    }
    try {
      researchPath=window.InpinityResearchPath.decode(location.search,availableRows,digitAt);
      if(researchPath){
        for(const p of researchPath.points)researchPoints.set(p.slot,p);
        const first=researchPoints.get(Number(requested))||researchPath.points[0];
        const rows=researchPath.points.map(p=>p.row),min=Math.min(...rows),max=Math.max(...rows);
        state.rows=Math.min(maxRows,Math.max(state.rows,max-min+1));
        el.rows.value=String(state.rows);
        state.startRow=max-min+1<=state.rows?min:Math.max(1,first.row-Math.floor(state.rows/2));
        state.row=first.row;state.position=first.position;
        state.layer="both";el.layer.value="both";
      }
    } catch(error){
      byId("research-path-panel").hidden=false;
      byId("research-path-summary").textContent=error.message+" · Keine Pfadmarkierung.";
    }
    updatePageControls(availableRows);
    render();
    if(requested && Number(requested)===(state.row-1)**2+state.position){
      el.pyramid.querySelector(".selected")?.scrollIntoView({block:"center",inline:"center"});
    }
  }

  function digitAt(constant, row, position) {
    if (row === 1) return constant === "pi" ? (state.manifest?.pi_int || "3") : (state.manifest?.phi_int || "1");
    const index = (row - 1) * (row - 1) + position - 2;
    const digits = constant === "pi" ? state.pi : state.phi;
    return index >= 0 && index < digits.length ? digits[index] : "·";
  }

  function slotData(row, position) {
    const mirror = 2 * row - position;
    const pi = digitAt("pi", row, position);
    const phi = digitAt("phi", row, position);
    const mirrorPi = digitAt("pi", row, mirror);
    const mirrorPhi = digitAt("phi", row, mirror);
    return {
      row, position,
      globalIndex: (row - 1) * (row - 1) + position - 1,
      decimalIndex: row === 1 ? null : (row - 1) * (row - 1) + position - 2,
      mirrorPosition: mirror, pi, phi, mirrorPi, mirrorPhi,
      isAxis: position === row,
      piMirrorMatch: position === row ? null : pi === mirrorPi,
      phiMirrorMatch: position === row ? null : phi === mirrorPhi,
      digitMatch: pi === phi,
      genesisDataHashVerified: state.verified
    };
  }

  function makeDigitSpan(className, value) {
    const span = document.createElement("span");
    span.className = className;
    span.textContent = value;
    return span;
  }

  function updatePageControls(availableRows) {
    const maxStart = Math.max(1, availableRows - state.rows + 1);
    state.startRow = Math.min(state.startRow, maxStart);
    el.startRows.max = String(maxStart);
    el.startRows.value = String(state.startRow);
    el.startOutput.textContent = String(state.startRow);
    const lastRow = Math.min(availableRows, state.startRow + state.rows - 1);
    el.rowsLabel.textContent = "Rows " + state.startRow.toLocaleString() + "–" + lastRow.toLocaleString() + " / " + availableRows.toLocaleString();
  }

  function render() {
    el.pyramid.replaceChildren();
    const availableRows = Math.max(2, Math.floor(Math.sqrt(state.pi.length + 1)));
    el.rowsOutput.textContent = String(state.rows);
    updatePageControls(availableRows);
    for (let row = state.startRow; row < state.startRow + state.rows && row <= availableRows; row += 1) {
      const rowElement = document.createElement("div");
      rowElement.className = "pyramid-row";
      rowElement.setAttribute("role", "group");
      rowElement.setAttribute("aria-label", "Row " + row);
      const label = document.createElement("span");
      label.className = "row-index";
      label.textContent = String(row).padStart(2, "0");
      rowElement.append(label);
      for (let position = 1; position <= 2 * row - 1; position += 1) {
        const data = slotData(row, position);
        const button = document.createElement("button");
        button.type = "button";
        button.className = "slot";
        button.setAttribute("aria-label", "Row " + row + ", position " + position + ", Pi " + data.pi + ", Phi " + data.phi + (data.isAxis ? ", axis" : "") + ", mirror position " + data.mirrorPosition);
        const point=researchPoints.get(data.globalIndex+1);
        if(point){
          button.classList.add("research-hit","research-"+point.source);
          button.setAttribute("aria-label",button.getAttribute("aria-label")+", Pfadschritt "+point.order+", Wert "+point.digit);
          const mark=document.createElement("span");mark.className="research-order";mark.textContent=String(point.order);button.append(mark);
          if(point.letter){
            const l=point.letter;
            button.classList.add("research-letter-hit","research-group-"+(l.group%2));
            const tag=document.createElement("span");tag.className="research-letter-label";tag.textContent=l.letter+(l.length>1?"·"+l.part:"");button.append(tag);
            button.setAttribute("aria-label",button.getAttribute("aria-label")+", Buchstabe "+l.letter+", Wert "+l.value+", Ziffer "+l.part+" von "+l.length);
          }
        }
        if (state.layer === "pi") button.classList.add("pi-only");
        if (state.layer === "phi") button.classList.add("phi-only");
        if (data.isAxis) button.classList.add("axis");
        if (state.mirrorOverlay && position !== row && (data.piMirrorMatch || data.phiMirrorMatch)) button.classList.add("mirror");
        if (row === state.row && position === state.position) button.classList.add("selected");
        if (state.layer !== "phi") button.append(makeDigitSpan("pi-digit", data.pi));
        if (state.layer !== "pi") button.append(makeDigitSpan("phi-digit", data.phi));
        if (data.isAxis) {
          const mark = document.createElement("i");
          mark.className = "axis-mark";
          mark.setAttribute("aria-hidden", "true");
          button.append(mark);
        }
        if (state.mirrorOverlay && position !== row && (data.piMirrorMatch || data.phiMirrorMatch)) {
          const mark = document.createElement("i");
          mark.className = "mirror-mark";
          mark.setAttribute("aria-hidden", "true");
          button.append(mark);
        }
        button.addEventListener("click", () => { state.row = row; state.position = position; render(); });
        rowElement.append(button);
      }
      el.pyramid.append(rowElement);
    }
    renderInspector();
    renderResearchPath();
  }

  function renderResearchPath(){
    if(!researchPath)return;
    const panel=byId("research-path-panel"),steps=byId("research-path-steps");
    panel.hidden=false;
    const visible=researchPath.points.filter(p=>p.row>=state.startRow&&p.row<state.startRow+state.rows).length;
    byId("research-path-summary").textContent="Ziffernfolge "+researchPath.target+" · "+visible+"/"+researchPath.points.length+" Slots sichtbar · "+(state.verified?"Genesis-Hash geprüft":"Genesis-Hash nicht verifiziert");
    steps.replaceChildren();
    if(researchPath.groups){
      const legend=document.createElement("p");legend.className="research-letter-legend";
      legend.textContent="Übergebene Buchstabenaufteilung: "+researchPath.groups.map(g=>g.letter+" = "+g.value).join(" | ")+" · Ziffern geprüft; Wortzuordnung aus dem Suchlink.";
      steps.append(legend);
    }
    for(const point of researchPath.points){
      const b=document.createElement("button");b.type="button";b.className="research-step research-"+point.source;
      b.textContent=point.order+". "+(point.letter?point.letter.letter+" ["+point.letter.part+"/"+point.letter.length+"] · ":"")+point.digit+" · "+({p:"π",f:"φ",b:"π/φ"})[point.source]+" · Slot "+point.slot;
      b.setAttribute("aria-pressed",String(point.row===state.row&&point.position===state.position));
      b.addEventListener("click",()=>{
        state.row=point.row;state.position=point.position;
        if(point.row<state.startRow||point.row>=state.startRow+state.rows)state.startRow=Math.max(1,point.row-Math.floor(state.rows/2));
        render();
        el.pyramid.querySelector(".selected")?.scrollIntoView({block:"center",inline:"center"});
      });
      steps.append(b);
    }
  }

  function renderInspector() {
    const data = slotData(state.row, state.position);
    el.coordinate.textContent = "Row " + data.row + " · Position " + data.position;
    el.piDigit.textContent = data.pi;
    el.phiDigit.textContent = data.phi;
    el.globalIndex.textContent = String(data.globalIndex);
    el.decimalIndex.textContent = data.decimalIndex === null ? "Integer digit" : String(data.decimalIndex);
    el.mirrorPosition.textContent = String(data.mirrorPosition);
    el.axisPosition.textContent = data.isAxis ? "Yes" : "No";
    el.piMirror.textContent = data.piMirrorMatch === null ? "Axis (self)" : (data.piMirrorMatch ? "Yes" : "No");
    el.phiMirror.textContent = data.phiMirrorMatch === null ? "Axis (self)" : (data.phiMirrorMatch ? "Yes" : "No");
    el.digitMatch.textContent = data.digitMatch ? "Yes" : "No";
    el.copyStatus.textContent = "";
  }

  el.layer.addEventListener("change", (event) => { state.layer = event.target.value; render(); });
  el.rows.addEventListener("input", (event) => {
    state.rows = Number(event.target.value);
    const availableRows = Math.max(2, Math.floor(Math.sqrt(state.pi.length + 1)));
    updatePageControls(availableRows);
    if (state.row < state.startRow || state.row >= state.startRow + state.rows) {
      state.row = state.startRow;
      state.position = 1;
    }
    render();
  });
  el.startRows.addEventListener("input", (event) => {
    state.startRow = Number(event.target.value);
    state.row = state.startRow;
    state.position = 1;
    render();
  });
  el.mirror.addEventListener("change", (event) => { state.mirrorOverlay = event.target.checked; render(); });
  el.copy.addEventListener("click", async () => {
    const payload = JSON.stringify(slotData(state.row, state.position), null, 2);
    try {
      await navigator.clipboard.writeText(payload);
      el.copyStatus.textContent = "Slot JSON copied.";
    } catch (error) {
      el.copyStatus.textContent = "Clipboard unavailable in this browser context.";
    }
  });
  loadGenesis();
})();