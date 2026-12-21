(() => {
  "use strict";
  const GENESIS_BASE = "../artifacts/genesis/";
  const MAX_VISIBLE_ROWS = 20;
  const state = { manifest: null, pi: "", phi: "", verified: false, rows: 7, startRow: 1, row: 2, position: 1, layer: "both", mirrorOverlay: true };
  let researchPath=null;
  const researchPoints=new Map();
  let decoderSlots=[],decoderBusy=false;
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
    function openAudit() {
      if (!location.hash.startsWith("#audit")) return;
      try {
        const point = window.slotAudit.parse(location.hash);
        if (point.row > availableRows) throw Error("Row unavailable in this archive");
        Object.assign(state, point, {startRow:point.row});
        byId("audit-link-status").textContent = "";
        updatePageControls(availableRows);
        render();
        el.pyramid.querySelector(".selected")?.scrollIntoView({block:"center",inline:"center"});
      } catch (e) {
        byId("audit-link-status").textContent = "Link rejected · " + e.message;
      }
    }
    window.addEventListener("hashchange", openAudit);
    updatePageControls(availableRows);
    render();
    openAudit();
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
        const chosen=decoderSlots.indexOf(data.globalIndex+1);
        if(chosen>=0){
          button.classList.add("decoder-selected");
          const mark=document.createElement("span");mark.className="decoder-order";mark.textContent=String(chosen+1);button.append(mark);
          button.setAttribute("aria-label",button.getAttribute("aria-label")+", Decoder-Schritt "+(chosen+1));
        }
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
        button.addEventListener("click", () => {
          state.row = row; state.position = position;
          if(byId("decoder-select").checked&&!decoderBusy){
            const slot=data.globalIndex+1;
            const i=decoderSlots.indexOf(slot);
            if(i>=0)decoderSlots.splice(i,1);
            else if(decoderSlots.length<32)decoderSlots.push(slot);
            byId("decoder-results").replaceChildren();
          }
          render();
        });
        rowElement.append(button);
      }
      el.pyramid.append(rowElement);
    }
    renderInspector();
    renderResearchPath();
    renderDecoder();
  }

  function decoderText(tag,value,cls){
    const e=document.createElement(tag);e.textContent=String(value);if(cls)e.className=cls;return e;
  }
  function renderDecoder(){
    const out=byId("decoder-slots"),mode=byId("decoder-mode").value;
    out.replaceChildren();
    let branches=0;
    for(const [i,s] of decoderSlots.entries()){
      const row=Math.floor(Math.sqrt(s-1))+1,pos=s-(row-1)**2;
      const a=digitAt("pi",row,pos),b=digitAt("phi",row,pos);
      if(a!==b)branches++;
      const chip=decoderText("button",(i+1)+". π "+a+" / φ "+b+" · #"+s+" ×","research-step");
      chip.type="button";chip.disabled=decoderBusy;
      chip.setAttribute("aria-label","Slot "+s+" aus Auswahl entfernen");
      chip.addEventListener("click",()=>{decoderSlots.splice(i,1);byId("decoder-results").replaceChildren();render();});out.append(chip);
    }
    byId("decoder-use-path").disabled=decoderBusy||!researchPath||researchPath.points.length>32||!state.verified;
    byId("decoder-run").disabled=decoderBusy||!state.verified||!decoderSlots.length||mode==="hybrid"&&branches>12;
    if(!decoderBusy)byId("decoder-status").textContent=decoderSlots.length+" / 32 Slots · "+branches+" unterschiedliche Paare"+(!state.verified?" · verifizierte Genesis erforderlich":mode==="hybrid"&&branches>12?" · Hybridlimit überschritten: Auswahl kürzen oder Pi/Phi wählen":"");
  }
  byId("decoder-clear").addEventListener("click",()=>{if(decoderBusy)return;decoderSlots=[];byId("decoder-results").replaceChildren();render();});
  byId("decoder-use-path").addEventListener("click",()=>{if(decoderBusy||!researchPath||researchPath.points.length>32||!state.verified)return;decoderSlots=researchPath.points.map(p=>p.slot);byId("decoder-select").checked=true;byId("decoder-results").replaceChildren();render();});
  for(const id of ["decoder-mode","decoder-language"])byId(id).addEventListener("change",()=>{byId("decoder-results").replaceChildren();renderDecoder();});
  byId("decoder-run").addEventListener("click",async()=>{
    if(decoderBusy||byId("decoder-run").disabled)return;
    const out=byId("decoder-results"),slots=decoderSlots.slice(),mode=byId("decoder-mode").value,language=byId("decoder-language").value;
    decoderBusy=true;for(const id of ["decoder-mode","decoder-language","decoder-clear","decoder-select"])byId(id).disabled=true;
    renderDecoder();out.replaceChildren(decoderText("p","Lokaler Wörterbuchabgleich läuft…"));
    try{
      const response=await fetch("/api/v1/ai/research-decoder",{method:"POST",headers:{"X-Inpinity-AI":"1","Content-Type":"application/json"},body:JSON.stringify({slots,source_mode:mode,languages:language==="all"?["de","grc","he"]:[language]}),signal:AbortSignal.timeout(45000),cache:"no-store"});
      if(!response.ok)throw new Error("HTTP "+response.status+" · lokalen Explorer mit --enable-research-review starten und Wörterbuchindex prüfen");
      const r=await response.json();
      if(r.kind!=="inpinity-pyramid-decoder"||r.local_only!==true||r.source_mode!==mode||
         JSON.stringify(r.slots)!==JSON.stringify(slots)||!Array.isArray(r.groups)||
         ["learning_mutated","consensus_mutated","reward_reserved","semantic_evidence","real_payment","source_verified"].some(k=>r[k]!==false))throw new Error("Ungültiger Decoder-Bericht");
      out.replaceChildren(decoderText("p",r.candidate_codes_per_direction+" mögliche vollständige Codes je Leserichtung · manuelle Auswahl · keine Bedeutungsbehauptung"));
      const api=window.InpinityResearchPath;
      for(const g of r.groups){
        const section=decoderText("section","","decoder-group");section.append(decoderText("h4",g.language.toUpperCase()));
        if(!g.available){section.append(decoderText("p","Kein lokaler Index verfügbar."));out.append(section);continue;}
        section.append(decoderText("p",g.index_progress.indexed+" indexierte Einträge · "+(g.index_progress.complete?"vollständig":"Teilindex")));
        for(const d of g.directions){
          const detail=decoderText("details","");detail.open=d.matched_codes>0;
          detail.append(decoderText("summary",(d.reverse?"Rückwärts":"Vorwärts")+" · "+d.matched_codes+" Codes"+(d.truncated?" · erste 8 angezeigt":"")));
          for(const hit of d.results){
            for(const word of hit.words){
              const groups=api.letterGroups(word,hit.code),href=api.link(hit.sample,undefined,groups);
              if(!href||!groups)continue;
              // Revalidate the returned digit path against the browser's loaded Genesis.
              api.decode(new URL(href,location.href).search,Math.floor(Math.sqrt(state.pi.length+1)),digitAt);
              const link=decoderText("a",word.word+" · "+groups.map(g=>g.letter+"="+g.value).join(" | ")+" · Σ "+word.encoding.sum,"decoder-word");
              link.href=href;link.target="_blank";link.rel="noopener";detail.append(link);
              detail.append(decoderText("small",hit.code+" · Wörterbuchzeilen "+word.entry_lines.join(", ")));
            }
          }
          section.append(detail);
        }
        out.append(section);
      }
    }catch(error){out.replaceChildren(decoderText("p",error.message));}
    finally{decoderBusy=false;for(const id of ["decoder-mode","decoder-language","decoder-clear","decoder-select"])byId(id).disabled=false;renderDecoder();}
  });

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
    window.slotAudit?.select(data);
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