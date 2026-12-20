(() => {
  'use strict';
  const el = id => document.getElementById(id);
  const text = (id, value) => { el(id).textContent = String(value ?? '—'); };
  const status = (id, message, mode) => { text(id, message); el(id).dataset.mode = mode; };
  const make = (tag, value, cls) => { const n = document.createElement(tag); n.textContent = String(value ?? '—'); if (cls) n.className = cls; return n; };
  async function request(op, body) {
    const headers = {'X-Inpinity-AI':'1'};
    const options = {headers, cache:'no-store', signal:AbortSignal.timeout(45000)};
    if (body !== undefined) { headers['Content-Type']='application/json'; options.method='POST'; options.body=JSON.stringify(body); }
    const r = await fetch('/api/v1/ai/'+op, options);
    if (!r.ok) throw new Error('KI-Abfrage fehlgeschlagen · HTTP '+r.status);
    return r.json();
  }
  const links=[...document.querySelectorAll('#studio-nav a')];
  const panels=links.map(a=>el(a.hash.slice(1)));
  const menu=el("studio-mobile");
  menu.onclick=()=>menu.setAttribute("aria-expanded",String(menu.getAttribute("aria-expanded")!=="true"));
  el("studio-nav").onclick=()=>menu.setAttribute("aria-expanded","false");
  function route(){
    const target=el(location.hash.slice(1))?.closest('.desk > section')||el('word-coach');
    menu.setAttribute("aria-expanded","false");
    menu.textContent="☰   "+links[panels.indexOf(target)].textContent+"   ·   Bereich wählen";
    panels.forEach((p,i)=>{
      p.hidden=p!==target;
      if(p===target)links[i].setAttribute('aria-current','page');
      else links[i].removeAttribute('aria-current');
    });
    if(location.hash) window.scrollTo(0,0);
  }
  window.addEventListener('hashchange',route);
  route();
  function openPanel(id){
    location.hash=id;
    route();
  }
  const action=(title,run)=>{
    const button=make('button',title,'live-refresh');
    button.type='button';
    button.onclick=()=>{if(!busy)run();};
    return button;
  };
  function transfer(card,data,r){
    const row=make('div','','actions');
    const {word,language,sentence}=data;
    row.append(action('Lernkern vergleichen',()=>{
      el('ai-language').value=language;
      el('ai-word').value=word;
      el('ai-sentence').value=sentence;
      openPanel('ai-ask');
      el('ai-form').requestSubmit();
    }));
    if([...el('ai-network-language').options].some(o=>o.value===language)){
      row.append(action('Wortnetz öffnen',()=>{
        el('ai-network-language').value=language;
        el('ai-network-word').value=word;
        openPanel('ai-word-network');
        el('ai-network-form').requestSubmit();
      }));
    }
    if(r.measurement)row.append(action('Zahlencode prüfen',()=>digitsLab(r.measurement.digits)));
    row.append(action('In InpImage öffnen',()=>{
      openPanel('ai-generate');
      el('generate-language').value=language;
      el('generate-language').dispatchEvent(new Event('change'));
      el('generate-word').value=word;
      el('generate-form').requestSubmit();
    }));
    row.append(action('Mit Bild verbinden',()=>{
      document.dispatchEvent(new CustomEvent('studio-word',{detail:{word,language,digits:r.measurement?.digits??null}}));
      openPanel('ai-image');
    }));
    card.append(row);
  }
  function digitsLab(digits){
    if(busy)return;
    el('ai-pyramid-system').value='digits';
    el('ai-pyramid-input').value=digits;
    openPanel('ai-pyramid-lab');
    el('ai-pyramid-form').requestSubmit();
  }
  document.addEventListener('studio-pixel',e=>digitsLab(e.detail));
  async function checkChain(){
    text('studio-chain','Prüfung läuft …');
    try{
      const c=await request('chain-check');
      text('studio-chain','Block '+Number(c.height).toLocaleString('de-DE'));
      el('studio-chain').title=c.slots.toLocaleString('de-DE')+' Slots · Validatoren '+c.validators+' · Referenz geprüft';
    }catch(e){
      el('studio-chain').title='Diagnose im Explorer öffnen';
      text('studio-chain',e.message.includes('409')?'Abgleich fehlgeschlagen':'Nicht erreichbar');
    }
  }
  const studio=request('studio');
  window.readingService=studio.then(f=>f.coach?body=>request('coach-reading',body):null,()=>null);
  window.visualService=studio.then(f=>f.visual?body=>request('visual-memory',body):null,()=>null);
  async function flags(){
    try{
      const f=await studio;
      text('studio-flags',[['Lerndialog',f.coach],['Bildgedächtnis',f.visual],['Forschungsprüfung',f.research],['Posteingang',f.inbox]]
        .map(([name,on])=>name+(on?' aktiv':' aus')).join('   ·   '));
    }catch{ text('studio-flags','Serveroptionen nicht abrufbar. Prüfe die Explorer-Version.'); }
  }
  const modules={memory:'Gedächtnis',counter:'Gegenprüfung',curiosity:'Lernfragen',dream:'Reflexion',
    evolution:'Entwicklungsstand',immune:'Quellenprüfung',watchdog:'Regelprüfung'};
  async function integrate(memory,audit){
    const report=await request('integrate');
    const {lesson,link}=report.checkpoint;
    const checks=Object.values(report.binding_checks);
    if(report.kind!=='inpinity-aic-integration'||report.scope!=='local_consistency_only'||
      report.authorization!=='none'||report.activated!==false||report.executed!==false||
      lesson.head!==audit.head||lesson.version!==audit.version||link.head!==memory.link_head||
      link.version!==memory.link_version||!checks.length||checks.some(v=>v!==true)||
      !['memory','counter','curiosity','dream','evolution'].every(k=>report.components[k]?.status==='evaluated'))
      throw Error('Abweichende Modulstände');
    const good=report.decision==='snapshot_consistent'&&!report.warnings.length;
    text('studio-check',good?checks.length+' Verbindungen geprüft':'Prüfung nötig');
    text('studio-queue',report.review.selected_count+' von '+report.review.candidate_count+' ausgewählt');
    el('modules').replaceChildren(...Object.entries(modules).map(([id,label])=>{
      const state=report.components[id]?.status;
      const msg=state==='evaluated'?'Ausgewertet':state==='not_evaluated_no_candidate'?
        'Kein Prüfkandidat':state==='not_evaluated_no_scenario'?'Kein Szenario':'Offen';
      const row=make('div','','module-row');
      row.append(make('strong',label),make('span',msg));
      return row;
    }),make('p','Blockierte Schlüsse · '+report.inference_counts.blocked+
      '   /   Zur Prüfung · '+report.inference_counts.needs_review+
      '   /   Zurückgestellte Aufgaben · '+report.review.deferred_count),
      action('Fragen der KI laden',()=>{openPanel('ai-curiosity');loadCuriosity();}));
    text('ai-memory-json',JSON.stringify({memory,audit,report},null,2));
  }
  let busy = false;
  let discoveryCursor=null, discoveryLanguage=null;
  function lock(value) { busy=value;
    el('studio-refresh').disabled=value;
    el('pixel-lab').disabled=value;
    document.querySelectorAll('.actions button.live-refresh:not(#ai-image button)').forEach(b=>b.disabled=value);
     el('ai-refresh').disabled=value; el('ai-submit').disabled=value; el('ai-curiosity-refresh').disabled=value; el('ai-vault-run').disabled=value; el('ai-contribution-refresh').disabled=value; el('ai-control-refresh').disabled=value; el('ai-pyramid-run').disabled=value; el('ai-pyramid-discover').disabled=value; el('ai-research-refresh').disabled=value; el('ai-discovery-start').disabled=value; el('ai-discovery-language').disabled=value; el('ai-discovery-next').disabled=value||!discoveryCursor; el('ai-network-load').disabled=value; el('ai-network-word').disabled=value; el('ai-network-language').disabled=value; }
  // Optional private dialogue. Use the same single-flight lock as research.
  const coachForm = el('coach-form');
  const results = el('coach-results');
  const picks = el('coach-picks');
  const coachStatus = (s, level='info') => status('coach-status', s, level);
  const fields = info => Object.entries(info).map(([field, cues]) =>
    field+' ('+cues.join(', ')+')').join(' · ');
  function coachInput() {
    return {language:el('coach-language').value, word:el('coach-word').value.trim(),
      sentence:el('coach-sentence').value.trim()};
  }
  function focusCoach(language, word, sentence='') {
    if (busy) return;
    el('coach-language').value=language;
    el('coach-language').dispatchEvent(new Event('change'));
    el('coach-word').value=word;
    el('coach-sentence').value=sentence===word?'':sentence;
    document.dispatchEvent(new Event('studio-recall'));
    picks.replaceChildren();
    results.replaceChildren();
    coachStatus(sentence?'Prüfe den übernommenen Begriff und wähle „Wort erklären“.':'Schreibe einen Beispielsatz mit „'+word+'“.');
    openPanel('word-coach');
    el('coach-sentence').focus({preventScroll:true});
  }
  document.addEventListener('studio-shape',({detail})=>{
    if(!busy&&detail&&typeof detail.word==='string'&&
       [...el('coach-language').options].some(o=>o.value===detail.language))
      focusCoach(detail.language,detail.word,detail.word);
  });
  function canLookup(word){
    return typeof word==='string'&&Array.from(word).length<=64&&word.trim()===word&&
      /[\p{L}\p{N}]/u.test(word)&&!/[\p{C}\p{Zl}\p{Zp}]/u.test(word);
  }
  function lookupTerm(language,word){
    if(busy||!canLookup(word))return;
    focusCoach(language,word,word);
    coachForm.requestSubmit();
  }
  const lookupBar=el('selection-lookup'),lookupLang=el('selection-lang');
  for(const opt of el('coach-language').options)lookupLang.append(opt.cloneNode(true));
  function closeLookup(){lookupBar.hidden=true;}
  document.addEventListener('selectionchange',()=>{
    const s=window.getSelection();
    if(!s||s.isCollapsed)return;
    const container=s.getRangeAt(0).commonAncestorContainer;
    const area=container.nodeType===1?container:container.parentElement;
    if(area.closest('#selection-lookup'))return;
    if(!area.closest('.desk > section')||area.closest('pre,button,input,textarea,select,form'))return closeLookup();
    const word=s.toString().trim().normalize('NFC');
    if(!canLookup(word))return closeLookup();
    el('selection-text').textContent=word;
    lookupLang.value=el('coach-language').value;
    lookupBar.hidden=false;
  });
  lookupBar.onsubmit=e=>{
    e.preventDefault();
    if(busy)return;
    closeLookup();
    lookupTerm(lookupLang.value,el('selection-text').textContent);
  };
  el('selection-close').onclick=closeLookup;
  window.addEventListener('hashchange',closeLookup);
  document.addEventListener('keydown',e=>{if(e.key==='Escape')closeLookup();});
  document.addEventListener('pointerdown',e=>{if(!lookupBar.contains(e.target))closeLookup();});
  function linkedWord(word,language){
    if(!canLookup(word))return make('span',word);
    return action(word,()=>lookupTerm(language,word));
  }
  let speaking;
  function stopCoachVoice(){
    if(!speaking)return;
    speaking.button.textContent='Antwort vorlesen';
    speaking.note.textContent='';
    speaking=null;
    window.speechSynthesis.cancel();
  }
  window.addEventListener('pagehide',stopCoachVoice);
  window.addEventListener('hashchange',stopCoachVoice);
  new MutationObserver(()=>{
    if(speaking&&!speaking.button.isConnected)stopCoachVoice();
  }).observe(results,{childList:true});
  function coachReview(card,r){
    const review=r.review;
    if(!review)return;
    const box=make('details','','family-panel');
    box.append(make('summary','Nächster Schritt · '+review.decision),
      make('p','Lektüren · '+review.examined+' Treffer geprüft, '+review.sources+' verschiedene Dateien in der Auswahl.'),
      make('p','Wissensnetz · '+review.disputed+' umstrittene Verweise in der Auswahl.'),
      make('p','Lernkern und persönliche Erfahrung prüfen bis zu drei Buchbeispiele. Beide können dieselbe Quelle verwenden.'));
    if(review.probes.length){
      box.append(make('p','Probe mit verändertem Satz. Das Entfernen eines Wortes kann auch die Bedeutung verändern.'));
      for(const p of review.probes)box.append(make('p',p.worker+' · ohne „'+p.cue+'“ · '+p.outcome));
    }
    if(review.focus!==null){
      const example=r.reading_review.examples[review.focus];
      box.open=true;
      box.append(make('p',example.sentence),action('Abweichung prüfen',()=>{
        focusCoach(r.language,r.word,example.sentence);
        coachForm.requestSubmit();
      }));
    }
    card.append(box);
    const line=make('div','','actions');
    const note=make('small');
    note.setAttribute('role','status');
    const button=action('Antwort vorlesen',()=>{
      if(speaking){
        stopCoachVoice();
        button.textContent='Antwort vorlesen';
        note.textContent='Gestoppt.';
        return;
      }
      const voice=window.speechSynthesis?.getVoices().find(v=>v.localService===true&&/^de(-|$)/i.test(v.lang));
      if(!voice||!window.SpeechSynthesisUtterance){
        note.textContent='Keine lokale deutsche Stimme verfügbar. Prüfe die installierten Systemstimmen.';
        return;
      }
      const message=new SpeechSynthesisUtterance([r.explanation,r.question].filter(Boolean).join(' '));
      message.voice=voice;
      message.lang=voice.lang;
      const finish=error=>{
        if(speaking?.message!==message)return;
        speaking=null;
        button.textContent='Antwort vorlesen';
        note.textContent=error?'Vorlesen fehlgeschlagen.':'';
      };
      message.onend=()=>finish(false);
      message.onerror=()=>finish(true);
      speaking={message,button,note};
      button.textContent='Vorlesen stoppen';
      note.textContent='Lokale Stimme · '+voice.name;
      try{window.speechSynthesis.speak(message);}catch{finish(true);}
    });
    line.append(button,note);
    card.append(line);
  }
  function readingPanel(r){
    const panel=make('div','','family-panel');
    const review=r.reading_review;
    if(!review?.examined)return panel;
    const section=make('details','','reading-context');
    section.append(make('summary','Beispiele aus Lektüren · '+review.examples.length),
      make('p',review.examined+' lokale Treffer geprüft'+(review.limited?' · weitere vorhanden':'')+
        '. Aus den angezeigten Buchstellen stammen diese Ausschnitte. Wortüberschneidungen sind Hinweise.','live-note'));
    if(!review.examples.length)section.append(make('p','Kein weiterer geeigneter Ausschnitt mit genau einem Vorkommen. Gib einen eigenen Satz ein.'));
    for(const [index,example] of review.examples.entries()){
      const row=make('article','','word-branch');
      row.append(make('small',example.source+' · '+example.location),make('p',example.sentence));
      if(r.review)row.append(make('p','Gegenprüfung · '+r.review.examples[index].result));
      if(example.sense)row.append(make('p','Gemeinsame Wörter „'+example.cues.join(' · ')+'“ – passt die Lesart „'+example.sense+'“?'));
      else if(example.ambiguous)row.append(make('p','Mehrere Lesarten haben gemeinsame Wörter. Welche passt hier?'));
      else row.append(make('p','Wie verstehst du „'+r.word+'“ in diesem Ausschnitt?'));
      row.append(action('Im Satz prüfen',()=>{
        if(busy)return;
        focusCoach(r.language,r.word,example.sentence);
        coachForm.requestSubmit();
      }));
      section.append(row);
    }
    panel.append(section);
    return panel;
  }
  function familyPanel(r){
    const wrapper=make('div','','family-panel');
    const family=r.lexical?.family;
    if(!family)return wrapper;
    const rows=family.rows;
    if(rows.length){
      const section=make('details','','family-map');
      const indirect=rows.filter(row=>row.depth===2).length;
      section.append(make('summary','Wortumfeld · '+(rows.length-indirect)+' direkt · '+indirect+' über ein weiteres Wort'));
      section.append(make('p','Wähle einen Begriff zum Nachschlagen. Jeder Pfeil zeigt einen einzelnen Wörterbuchverweis. Die Verbindung belegt keine gemeinsame Herkunft.','live-note'));
      for(const row of rows.filter(row=>row.depth===1)){
        const branch=make('div','','word-branch');
        for(const target of [row,...rows.filter(child=>child.depth===2&&child.parent===row.word)]){
          const line=make('div','',target.depth===2?'word-child':'word-parent');
          const heading=make('div','','network-tags');
          heading.append(make('span',target.parent+' → '+target.relation),linkedWord(target.word,r.language));
          line.append(heading);
          if(target.definition)line.append(make('p',target.definition.text));
          if(!target.definition&&!target.book)line.append(make('small','Keine Definition oder Buchstelle im geprüften Ausschnitt.'));
          const source=make('details');
          source.append(make('summary',target.book?'Quelle und Buchstelle':'Quellennachweis'),
            make('p','Verweis · '+target.origin.source+' · Zeile '+target.origin.line));
          if(target.definition)source.append(make('p','Definition · '+target.definition.word+' · '+target.definition.source+' · Zeile '+target.definition.line));
          if(target.book)source.append(make('p',target.book.text),make('small',target.book.source+' · '+target.book.location));
          line.append(source);branch.append(line);
        }
        section.append(branch);
      }
      if(family.limited)section.append(make('p','Weitere Verweise vorhanden. Folge einem Begriff, um dort weiterzusuchen.'));
      wrapper.append(section);
    }
    if(r.followups?.length){
      const prompts=make('details');
      prompts.append(make('summary','Offene Fragen · '+r.followups.length));
      for(const q of r.followups){
        prompts.append(make('p',q.text),action('Beispiel für „'+q.word+'“ eingeben',()=>{
          focusCoach(r.language,q.word);
          coachStatus(q.text+' Trage einen Satz ein und wähle „Wort erklären“.');
        }));
      }
      wrapper.append(prompts);
    }
    return wrapper;
  }
  function changes(delta){
    const box=make('details','','family-panel');
    const total=delta.added.count+delta.removed.count;
    box.open=total>0;
    box.append(make('summary','Seit Eintrag Nr. '+delta.number+' · '+(total?
      delta.added.count+' neu · '+delta.removed.count+' entfallen':'gleiche Belegauswahl')));
    box.append(make('p',delta.created+' UTC · Vergleich für denselben Satz. Änderungen betreffen die angezeigte Auswahl. Auch eine andere Reihenfolge der Treffer kann die Auswahl ändern.','live-note'));
    if(delta.previous_schema===1)box.append(make('p','Dieser ältere Stand enthielt noch keine vertiefte Wortforschung.'));
    for(const [name,group] of [['Neu',delta.added],['Entfallen',delta.removed]]){
      for(const item of group.items)box.append(make('p',name+' · '+item.kind+' · '+item.text),make('small',item.source));
      if(group.count>group.items.length)box.append(make('small','Weitere Änderungen in dieser Gruppe · '+(group.count-group.items.length)));
    }
    return box;
  }
  function origins(r){
    const box=make('details','','ai-candidate');
    const lex=r.lexical;
    box.append(make('summary','Wortstamm, Herkunft und Beziehungen · '+lex.entries.length+' Einträge'));
    if(!lex.entries.length)box.append(make('p','Keine Wörterbuchquelle zur Herkunft vorhanden.'));
    for(const entry of lex.entries){
      const o=entry.origin;
      box.append(make('h4',o.word+' · '+o.source+' · Zeile '+o.line));
      if(entry.etymology)box.append(make('p',entry.etymology));
      else box.append(make('p','Herkunft in diesem Eintrag offen.'));
      if(entry.stem_hint)box.append(make('p','Möglicher Stamm „'+entry.stem_hint+'“ aus dem gemeinsamen Anfang von Wortformen. Sprachlich ungeprüft.'));
      const groups=new Map([['Grundform',entry.bases],['Stamm laut Quelle',entry.stems],
        ['Wurzel laut Quelle',entry.roots],['Wortformen',entry.forms]]);
      for(const link of entry.relations){
        if(!groups.has(link.kind))groups.set(link.kind,[]);
        groups.get(link.kind).push(link.word);
      }
      for(const [name,words] of groups){
        if(!words.length)continue;
        const row=make('div','','network-tags');
        row.append(make('strong',name));
        for(const word of words)row.append(name==='Wurzel laut Quelle'?make('span',word):linkedWord(word,r.language));
        box.append(row);
      }
    }
    if(lex.historical.length){
      box.append(make('h4','Historische Texttreffer · keine gesicherte Abstammung'));
      for(const h of lex.historical)box.append(make('p',h.text),make('small',h.source+' · Scanseite '+h.page));
    }else box.append(make('small',lex.history_available?'Kein historischer Texttreffer.':'Historischer Seitenindex nicht installiert.'));
    return box;
  }
  const register=body=>request('coach-archive',body);
  function archiveView(p){
    const card=make('article','','ai-candidate');
    card.append(make('h3',p.word+' · '+p.language),make('p',p.sentence),make('p',p.explanation),readingPanel(p),familyPanel(p),origins(p));
    if(p.local)card.append(make('p','Persönliche Erklärung · '+p.local));
    if(p.question)card.append(make('p','Rückfrage · '+p.question));
    for(const sense of p.senses)card.append(make('p',sense.text),make('small',sense.origin.source+' · Zeile '+sense.origin.line));
    for(const b of p.books)card.append(make('p',b.text),make('small',b.source+' · '+b.location));
    for(const link of p.links)card.append(make('p',[link.subject,link.predicate,link.value].join(' ')));
    const words=make('div','','network-tags');
    for(const t of p.translations)words.append(make('span',t.language),linkedWord(t.word,t.language));
    card.append(words);
    if(p.measurement.digits)card.append(action('π / φ · '+p.measurement.digits,()=>digitsLab(p.measurement.digits)));
    card.append(action('Mit heutigen Quellen prüfen',()=>{
      focusCoach(p.language,p.word,p.sentence);coachForm.requestSubmit();
    }));
    return card;
  }
  function registerRows(rows){
    const box=make('div');
    for(const row of rows){
      const d=make('details');
      d.append(make('summary',row.word+' · '+row.language+' · Nr. '+row.number+' · '+row.created+' UTC · '+row.match));
      d.ontoggle=async()=>{
        if(!d.open||d.childElementCount>1)return;
        const slot=make('div','Lade gespeicherten Stand …');d.append(slot);
        try{
          const saved=await register({op:'open',id:row.id});
          slot.replaceChildren(archiveView(saved.profile));
        }catch{slot.textContent='Eintrag nicht lesbar. Bitte Suche wiederholen.';}
      };
      box.append(d);
    }
    return box;
  }
  for(const form of document.querySelectorAll('.word-register')){
    const output=form.nextElementSibling;
    let version=0;
    form.onsubmit=async event=>{
      event.preventDefault();
      const token=++version;
      output.textContent='Suche im lokalen Register …';
      try{
        const {rows}=await register({op:'search',query:form.querySelector('input').value.trim()});
        if(token!==version)return;
        output.replaceChildren(rows.length?registerRows(rows):make('p','Kein gespeicherter Eintrag. Im Lerndialog ein Wort nachschlagen und aufnehmen.'));
      }catch{if(token===version)output.textContent='Wortregister nicht erreichbar. Lerndialog im Explorer aktivieren.';}
    };
  }
  function profileControls(r){
    const box=make('div','','profile-actions');
    const status=make('p','','live-note');status.setAttribute('role','status');
    const button=action('Ins Wortregister aufnehmen',async()=>{
      if(!confirm('„'+r.word+'“ mit Satz, persönlichen Angaben, Quellen und Zahlencode lokal im Klartext archivieren?'))return;
      button.disabled=true;
      status.textContent='Quellen werden erneut geprüft …';
      try{
        const result=await register({op:'save',word:r.word,language:r.language,sentence:r.sentence,id:r.profile_id,confirm:true});
        if(result.id!==r.profile_id||result.learning_mutated!==false)throw Error();
        status.textContent=result.added?'Im lokalen Wortregister gespeichert.':'Dieser Stand ist bereits gespeichert.';
        button.textContent='Im Register';
      }catch{
        status.textContent='Speicherung nicht bestätigt. Bitte das Wort erneut nachschlagen und die Quellen prüfen.';
        button.disabled=false;
      }
    });
    if(r.indexed.some(row=>row.id===r.profile_id)){button.disabled=true;button.textContent='Bereits im Wortregister';}
    box.append(button,status);
    if(r.indexed.length){
      const saved=make('details');
      saved.append(make('summary','Passende Registereinträge · '+r.indexed.length),registerRows(r.indexed));
      box.append(saved);
    }
    return box;
  }
  function showCoach(r, data) {
    if(r.kind!=='word-coach'||r.word!==data.word||r.sentence!==data.sentence||
       r.language!==data.language||r.main_ledger_changed!==false||r.learning_mutated!==Boolean(data.confirm)||r.real_payment!==false||
       r.consensus_mutated!==false||r.experience_changed!==Boolean(data.confirm)) {
      throw new Error('Unerwartete Antwort');
    }
    const card=make('article','','ai-candidate');
    card.append(make('h3',r.word_only?r.word:r.word+' · '+r.sentence));
    card.append(make('p',r.explanation));
    if(r.word_only)card.append(make('p','Ohne Beispielsatz bleibt offen, welche Bedeutung im Kontext passt.'));
    for(const [name,value,reason] of [['Lernkern',r.learned,r.reason],['Deine Erfahrung',r.local,r.personal_reason]]){
      if(value)card.append(make('p',name+(reason==='recall'?' · gleicher Kontext':' · Vermutung aus ähnlichen Sätzen')+' — '+value));
    }
    if(r.support.length){
      const reason=make('details');
      reason.append(make('summary','Welche Wörter stimmen mit bekannten Beispielen überein?'));
      for(const row of r.support)reason.append(make('p',row.sentence+' · Gemeinsam: '+row.cues.join(', ')+(row.missing.length?' · Nicht abgedeckt: '+row.missing.join(', '):'')));
      card.append(reason);
    }
    if(fields(r.fields))card.append(make('p','Fachhinweise im Satz · '+fields(r.fields)));
    for(const edge of r.links){
      card.append(make('p','Wissensnetz · '+edge.subject+' '+edge.predicate+' '+edge.value+
        (edge.contested?' (umstritten)':edge.stance==='supports'?' (gestützt)':' (Gegenbeleg)')));
    }
    coachReview(card,r);
    card.append(readingPanel(r));
    if(r.lexical){
      card.append(profileControls(r));
      if(r.comparison)card.append(changes(r.comparison));
      card.append(familyPanel(r),origins(r));
    }
    if(r.index_unavailable)card.append(make('p','Wortregister oder historische Quellen nicht lesbar. Keine Archivierung möglich.'));
    transfer(card,data,r);
    window.visualService.then(async api=>{
      if(!api)return;
      const result=await api({op:'word',word:r.word,language:r.language});
      if(!result.examples.length)return;
      card.append(make('h4','Bestätigte Bildbeispiele · persönliche Zuordnungen'));
      for(const row of result.examples)card.append(make('p',row.id.slice(0,10)+' · '+(row.note||'Ohne Notiz')));
    }).catch(()=>card.append(make('p','Bildbeispiele derzeit nicht abrufbar.')));
    results.replaceChildren(card);
    if(r.measurement){
      const fact=r.measurement;
      const location=x=>x?'Reihe '+x.row+', Position '+x.position:'kein Treffer';
      const box=make('details');
      box.append(make('summary','Pyramide · '+fact.digits+' · Summe '+fact.total+
        (fact.added?' · neu gespeichert':' · erneut geprüft')),
        make('p','Erster Startpunkt im vorwärts gelesenen Ziffernstrom über 1.000.000 Slots. π · '+
        location(fact.first.pi)+' / φ · '+location(fact.first.phi)+'. Andere Pfade im Pyramidenlabor.'));
      card.append(box);
    }else card.append(make('p','Für diese Schreibweise gibt es hier keine Zahlenkodierung.'));
    const archive=r.archive;
    if(archive){
      const section=make('details','','research-language');
      section.open=archive.status==='found';
      section.append(make('summary','Archivierte Pyramidenfundstelle'));
      const profile=archive.profile;
      if(archive.status==='found'&&profile&&profile.word===data.word&&profile.language===data.language&&
         profile.code===r.measurement?.digits&&archive.source_verified===false&&archive.semantic_evidence===false){
        section.append(make('p','Archivpfad · '+profile.sample.mode+
          (profile.sample.reverse?' · rückwärts':' · vorwärts')+' · '+profile.code+
          ' · '+archive.examined_pages+' von '+archive.saved_pages+' Archivseiten geprüft.'),
          pathView(profile.sample,[profile]));
      }else{
        const labels={unavailable:'Aktueller Archivindex nicht verfügbar.',
          unsupported:'Keine unterstützte Archivkodierung.',
          missing_or_ambiguous:'Kein eindeutiger Treffer im aktuellen Archivbereich.',
          spelling_differs:'Nur eine abweichende archivierte Schreibweise gefunden.'};
        section.append(make('p',labels[archive.status]||'Keine bestätigte Archivfundstelle angezeigt.'));
      }
      section.append(make('small','Archivpfad und Vorwärtsstrom sind getrennte Suchbereiche. Zahlen sind kein Bedeutungsnachweis.'));
      card.append(section);
    }
    const books=make('details','','ai-candidate');
    if(r.books.length){books.append(make('summary','Buchstellen · '+r.books.length));results.append(books);}
    for(const book of r.books){
      const box=make('article','','ai-candidate');
      box.append(make('h3',book.source+' · '+book.location),make('p',book.text));
      const wiki=/^Wikipedia · .+ · ([0-9]+)$/.exec(book.source);
      if(wiki){
        const link=make('a','Wikipedia · Artikelversion und Autoren');
        link.href='https://de.wikipedia.org/w/index.php?oldid='+wiki[1];
        link.target='_blank';link.rel='noopener noreferrer';box.append(link);
      }
      if(book.matches.length)box.append(make('p','Gemeinsame Wörter · '+book.matches.join(', ')));
      if(fields(book.fields))box.append(make('p','Fachhinweise · '+fields(book.fields)));
      if(r.preview){
        const cite=make('button','Diese Stelle als Beleg merken','live-refresh');
        cite.onclick=()=>confirmLesson({choice:book.id});
        box.append(cite);
      }
      books.append(box);
    }
    function confirmLesson(answer) {
      if(busy||!r.preview)return;
      if(window.confirm('Als persönliche Lektion zu „'+r.sentence+'“ speichern? Eine frühere eigene Auswahl für diesen Kontext wird abgelöst.')){
        coachRequest('coach-confirm',{...data,...answer,preview:r.preview,confirm:true});
      }
    }
    const lexical=r.dictionary_data;
    if(lexical){
      const section=make('details','','ai-candidate');
      section.append(make('summary','Wörterbuch · Wortformen und Übersetzungen'));
      if(lexical.status!=='found')section.append(make('p',lexical.status==='not_installed'?
        'Lokale Wörterbuchdatei fehlt.':'Kein Eintrag für diese Schreibweise in dieser Sprache.'));
      for(const entry of lexical.entries){
        section.append(make('h3',entry.origin.word+(entry.pos?' · '+entry.pos:'')));
        if(entry.forms.length)section.append(make('p','Wortformen: '+entry.forms.join(' · ')));
        if(entry.pronunciations.length)section.append(make('p','IPA: '+entry.pronunciations.join(' · ')));
        if(entry.etymology)section.append(make('p','Wortherkunft: '+entry.etymology));
        section.append(make('small',entry.origin.source+' · Zeile '+entry.origin.line+' · '+entry.origin.attribution));
      }
      for(const t of lexical.translations){
        const row=make('div','','ai-candidate');
        row.append(make('strong',t.word+' ('+t.language+')'+(t.sense?' · '+t.sense:'')),
          make('p','Im Ausgangswörterbuch aufgeführte Übersetzung · '+t.origin.source+' · Zeile '+t.origin.line));
        for(const d of t.definitions)row.append(make('p',d.text),make('small',d.origin.source+' · Zeile '+d.origin.line));
        const button=make('button','Dieses Wort nachschlagen','live-refresh');
        button.onclick=()=>{
          if(busy)return;
          lookupTerm(t.language,t.word);
        };
        if(t.lookup_available)row.append(button);
        section.append(row);
      }
      section.append(make('small','Übersetzungen sind Quellenangaben, keine automatisch bestätigte Gleichheit aller Bedeutungen.'));
      results.append(section);
    }
    if(r.question)results.append(make('strong',r.question));
    const senses=make('details','','ai-candidate');
    if(r.options.length){
      senses.append(make('summary','Bedeutungen und Beispiele · '+r.options.length));
      senses.open=r.options.length<=3||Boolean(r.options[0]?.cues?.length);
      results.append(senses);
    }
    for(const item of r.options){
      const option=make('article','','ai-candidate');
      option.append(make('h3',item.text+(item.truncated?' …':'')),
                    make('p','Wörterbuch · '+item.origin.source+' · Zeile '+item.origin.line+(item.pos?' · '+item.pos:'')));
      if(item.cues?.length)option.append(make('p','Unterscheidende Wörter im Satz · '+item.cues.join(' · ')));
      for(const example of item.examples||[])option.append(make('p','Quellenbeispiel: '+example));
      if(r.preview&&!item.truncated){
        const select=make('button','Diese Lesart bestätigen','live-refresh');
        select.onclick=()=>confirmLesson({choice:item.id});
        option.append(select);
      }
      senses.append(option);
    }
    if(r.preview){
      const feedback=make('form','','ai-form');
      const label=make('label','Meine Erklärung oder Korrektur (max. 120 Zeichen)','ai-wide');
      const input=document.createElement('input');
      input.required=true; input.maxLength=120; input.dir='auto'; label.append(input);
      feedback.append(label,make('button','Persönlich lernen','primary-button'));
      feedback.onsubmit=e=>{e.preventDefault();if(input.value.trim())confirmLesson({experience:input.value.trim()});};
      results.append(feedback);
    }
    coachStatus((r.experience_changed?'Gelernt und erneut abgefragt. ':'')+
      r.experience_count+' persönliche Lernschritte · '+r.books.length+' Buchstellen · bis zu 32 Lesarten','ok');
  }
  async function coachRequest(op, data){
    if(busy){coachStatus('Eine andere Prüfung läuft. Bitte kurz warten.');return;}
    lock(true);
    for(const control of coachForm.elements)control.disabled=true;
    coachStatus('Ich prüfe die lokalen Quellen …');
    if(op!=='coach-confirm')results.replaceChildren();
    if(op==='coach-discover')picks.replaceChildren();
    try{
      const r=await request(op,data);
      if(op==='coach-discover'){
        if(r.kind!=='word-coach-discovery'||r.language!==data.language)throw new Error();
        for(const item of r.items){
          const button=make('button',item.word+' · '+item.senses+' Lesarten','live-refresh');
          button.onclick=()=>lookupTerm(data.language,item.word);
          picks.append(button,wordActions(data.language,item.word,item.code));
        }
        coachStatus(r.examined+' Wörter auf '+r.pages+' Archivseiten geprüft. '+r.items.length+
          ' mehrdeutige Vorschläge. Wähle ein Wort für ein Beispiel.','ok');
      }else showCoach(r,data);
    }catch(error){
      coachStatus(error.message?.includes('405')?'Bitte Server mit --enable-word-coach starten.':
        error.message?.includes('429')?'KI beschäftigt. Bitte erneut versuchen.':
        op==='coach-discover'?'Prüfe das Wörterbuch und gespeicherte Suchseiten für diese Sprache.':
        op==='coach-confirm'?'Speicherung nicht bestätigt. Bitte erneut abfragen und die Auswahl prüfen.':
        'Bitte prüfe, ob der Begriff im Satz genau einmal in dieser Schreibweise vorkommt und die lokalen Daten verfügbar sind.','warn');
    }finally{
      for(const control of coachForm.elements)control.disabled=false;
      lock(false);
    }
  }
  coachForm.oninput=()=>{results.replaceChildren();coachStatus('Bereit für eine neue Abfrage.');};
  el('coach-language').onchange=()=>{
    picks.replaceChildren();
    const available=['de','en','la','ru','el','grc','he'].includes(coachInput().language);
    el('coach-discover').hidden=!available;
    if(!available)coachStatus('Für diese Sprache kannst du ein Wort und einen Satz direkt eingeben.');
  };
  coachForm.onsubmit=e=>{
    e.preventDefault();
    const data=coachInput();
    if(!data.sentence)data.sentence=data.word;
    coachRequest('coach',data);
  };
  el('coach-lookup').onclick=()=>{
    if(busy||!el('coach-word').value.trim())return;
    el('coach-sentence').value='';
    coachForm.requestSubmit();
  };
  el('coach-discover').onclick=()=>coachRequest('coach-discover',{language:coachInput().language});
  function metric(label, value) { const d=make('div','','live-metric'); d.append(make('span',label),make('strong',value)); return d; }
  let chainPending;
  async function refresh() {
    if (busy) return; lock(true);
    flags();
    if(!chainPending)chainPending=checkChain().finally(()=>{chainPending=null;});
    for(const id of ['studio-memory','studio-check','studio-queue'])text(id,'Offen');
    el('modules').replaceChildren();
    status('ai-memory-status','Prüfe lokale Speicherstände …','info');
    el('ai-metrics').replaceChildren(); text('ai-memory-json','—');
    try {
      const memory=await request('memory'); const audit=await request('audit');
      const l=memory.layers;
      if (String(memory.lesson_head)!==String(audit.head) || Number(memory.lesson_version)!==Number(audit.version) || (audit.network && memory.link_head!==audit.network.head)) throw new Error('Ledger changed between reads; refresh again');
      el('ai-metrics').replaceChildren(metric('Lektionsversion',memory.lesson_version),metric('Netzversion',memory.link_version),metric('Erfahrungen',l.experiences.count),metric('Aktive lokale Einträge',l.long_term_memory.count),metric('Gelernte Kontexte',audit.contexts),metric('Konflikte',audit.conflicts),metric('Quellenverweise',l.raw_sources.count),metric('Unabhängige Erkenntnisse',l.insights.count));
      text('ai-memory-json',JSON.stringify({memory,audit},null,2));
      text('studio-memory',audit.contexts+(audit.contexts===1?' Kontext':' Kontexte'));
      status('ai-memory-status','Lernkern und Gedächtnis stimmen überein.','ok');
      try{await integrate(memory,audit);}
      catch{
        text('studio-check','Nicht bestätigt');
        text('modules','Modulabgleich nicht bestätigt. Bitte erneut prüfen oder ai_core.py integrate ausführen.');
      }
    } catch(e) { status('ai-memory-status','Lernkern nicht bestätigt. Prüfe den lokalen Speicher und starte die Prüfung erneut.','warn'); }
    finally { lock(false); }
  }
  el('ai-form').addEventListener('submit',async event=>{
    event.preventDefault(); if(busy)return; lock(true);
    const answer=el('ai-answer'); answer.hidden=true; answer.replaceChildren(); el('ai-candidates').replaceChildren(); text('ai-answer-json','—');
    status('ai-answer-status','Lokale Analyse läuft …','info');
    try {
      const submitted={language:el('ai-language').value,word:el('ai-word').value,sentence:el('ai-sentence').value};
      const r=await request('ask',submitted);
      const candidates=r.dictionary?.candidates ?? [];
      const known=r.answer!==null && r.answer!==undefined;
      answer.append(make('strong',known?'Gelernte Antwort':'Keine bestätigte Vorhersage'),make('p',known?(r.learned_candidate?.glosses?.join(' · ') || readableAnswer(r.answer)):'Die Wörterbuchvorschläge sind noch nicht gelernt.'),make('p','Grund · '+String(r.reason ?? 'unbekannt')+' · Belege · '+String(r.support_count ?? '—')));
      const input=submitted;
      if(input.word.length<=64&&input.sentence.length<=512)
        answer.append(action('Im Lerndialog prüfen',()=>focusCoach(input.language,input.word,input.sentence)));
      answer.hidden=false;
      for(const c of candidates){const d=make('article','','ai-candidate'); d.append(make('h3',(c.glosses ?? []).join(' · ') || 'Unbenannte Lesart'),make('p','Wortart · '+(c.pos ?? '—')+' · Hinweise · '+((c.overlap ?? []).join(', ') || 'keine')),make('p','Quelle · '+(c.origin?.source ?? '—')+' · Zeile '+(c.origin?.line ?? '—')));el('ai-candidates').append(d);}
      text('ai-answer-json',JSON.stringify(r,null,2));
      status('ai-answer-status',candidates.length+' Wörterbuchvorschläge · nur gelesen','ok');
    }catch(e){status('ai-answer-status',e.message,'warn');}finally{lock(false);}
  });
  function reviewControl(record) {
    const panel=make('div','','ai-candidate');
    const btn=make('button','Antwort analysieren · Rückfragen','live-refresh'); btn.type='button';
    const result=make('div',''); result.setAttribute('role','status');
    panel.append(btn,result);
    btn.addEventListener('click',async()=>{
      if(busy)return; lock(true); btn.disabled=true; result.textContent='Prüfe den lokalen Wissensstand…';
      try {
        const r=await request('answer-review',{answer_id:record.id});
        if(r.kind!=='inpinity-answer-review'||r.answer_id!==record.id||r.admitted!==false||r.learning_mutated!==false||r.reward_reserved!==false||r.real_payment!==false||!Array.isArray(r.followups)) throw new Error('Invalid review report');
        result.replaceChildren(make('h3',r.decision==='stale_question'?'Wissensstand geändert':'AI · Rückfragen'));
        const saved=new Map((r.replies||[]).map(reply=>[reply.index,reply]));
        for(const [index,q] of r.followups.entries()){
          const section=make('div','','ai-candidate'); section.append(make('p',q));
          const old=saved.get(index);
          if(old) section.append(make('p','Deine Antwort: '+old.answer),make('p','Gespeichert · wartet auf Prüfung'));
          else if(r.can_reply===true){
            const form=document.createElement('form'); form.className='ai-form';
            const a=document.createElement('textarea'); a.required=true; a.maxLength=800; a.rows=4;
            const s=document.createElement('input'); s.maxLength=200;
            const al=make('label','Antwort auf diese Rückfrage','ai-wide'); al.append(a);
            const sl=make('label','Quelle oder Begründung (optional)','ai-wide'); sl.append(s);
            const send=make('button','Rückfrage beantworten','primary-button ai-wide');send.type='submit';
            const msg=make('p','','live-status ai-wide');msg.setAttribute('role','status');
            form.append(al,sl,send,msg);
            form.addEventListener('submit',async event=>{
              event.preventDefault();if(busy||send.disabled)return;
              lock(true);send.disabled=true;msg.textContent='Saving locally…';
              try{
                const reply=await request('followup-reply',{answer_id:record.id,review_sha256:r.review_sha256,index,answer:a.value,source:s.value});
                if(reply.status!=='pending_review'||reply.learning_mutated!==false||reply.reward_reserved!==false||reply.real_payment!==false)throw new Error('Invalid follow-up receipt');
                a.readOnly=true;s.readOnly=true;msg.textContent='Gespeichert · keine Freigabe oder Vergütung. Analyse erneut laden für Gesamtstatus.';
              }catch(e){msg.textContent=e.message+' · Analyse erneut laden';send.disabled=false;}
              finally{lock(false);}
            });
            section.append(form);
          }
          result.append(section);
        }
        for(const old of (r.historical_replies||[])) result.append(make('p','Frühere Rückfrage: '+old.question),make('p','Frühere Antwort: '+old.answer));
        if(r.dialogue_complete===true) result.append(make('p','Alle Rückfragen beantwortet · menschliche Prüfung weiterhin erforderlich'));

        result.append(make('p','Regelbasierte Hinweise · Quellen nicht unabhängig geprüft · keine Freigabe oder Vergütung'));
        const details=document.createElement('details');
        details.append(make('summary','Prüfdetails'),make('pre',JSON.stringify(r,null,2),'ai-json')); result.append(details);
      }catch(e){result.textContent=e.message;}finally{btn.disabled=false;lock(false);}
    });
    return panel;
  }
  async function loadCuriosity() {
    if (busy) return; lock(true);
    status('ai-curiosity-status','Lernfragen werden zusammengestellt …','info');
    el('ai-curiosity-metrics').replaceChildren();
    el('ai-curiosity-tasks').replaceChildren();
    text('ai-curiosity-json','—');
    try {
      const report=await request('contextual-questions');
      if(report.kind!=='inpinity-contextual-questions' || report.local_only!==true || report.learning_mutated!==false || report.reward_reserved!==false || !Array.isArray(report.questions)) throw new Error('Ungültiger Kontextbericht');
      const r=report.queue;
      const inbox=await request('answer-inbox');
      const saved=new Map(inbox.answers.map(a=>[a.task_id,a]));
      const questions=new Map(report.questions.map(q=>[q.id,q]));
      if (r.kind !== 'inpinity-curiosity' || r.schema !== 1 || r.executed !== false || r.activated !== false || r.promoted !== false || !Array.isArray(r.tasks) || r.tasks.length > 10 || !r.budget || r.budget.max_tasks !== 10 || r.budget.max_review_minutes !== 60) throw new Error('Ungültiger Fragenbericht');
      const cards = r.tasks.map(task => {
        if (typeof task.question !== 'string' || typeof task.kind !== 'string' || typeof task.id !== 'string' || task.requires_human_review !== true || !Number.isInteger(task.estimated_review_minutes)) throw new Error('Ungültiger Prüfvorschlag');
        const d=make('article','','ai-candidate');
        const q=questions.get(task.id);
        if(!q || q.resolved!==true || typeof q.question!=='string' || !q.context || !Array.isArray(q.evidence)) throw new Error('Kontext der Frage fehlt');
        d.append(make('h3',q.question),make('p',task.kind.replaceAll('_',' ')+' · Priorität '+task.priority+' · '+task.estimated_review_minutes+' Minuten Prüfzeit'));
        const c=q.context;
        if(c.task==='sense'&&c.word&&c.sentence&&c.word.length<=64&&c.sentence.length<=512&&
           [...el('coach-language').options].some(o=>o.value===c.language))
          d.append(action('Im Lerndialog prüfen',()=>focusCoach(c.language,c.word,c.sentence)));
        if(c.sentence) d.append(make('p','Satz: '+c.sentence));
        if(c.subject) d.append(make('p','Aussage: '+c.subject+' '+c.predicate+' '+c.value));
        if(Array.isArray(c.learned_labels)) for(const label of c.learned_labels) d.append(make('p','Bisher gespeichert: '+label.text));
        for(const e of q.evidence) {
          const note=make('div','','ai-candidate');
          note.append(make('p','Beleg '+e.version+' · '+e.stance+': '+e.subject+' '+e.predicate+' '+e.value),make('p','Quelle: '+e.source+' · '+e.locator));
          if(e.sentence) note.append(make('p','Kontext: '+e.sentence));
          d.append(note);
        }
        if(q.evidence_total>q.evidence.length) d.append(make('p','Weitere Belege nicht angezeigt: '+(q.evidence_total-q.evidence.length)));
        d.append(make('p','Human review required · no reward reserved'));
        const details=document.createElement('details');
        details.append(make('summary','Local references'),make('pre',JSON.stringify({task_id:task.id,references:task.references,flags:task.flags},null,2),'ai-json'));
        d.append(details);
        const previous=saved.get(task.id);
        if(previous){
          d.append(make('p','Gespeicherte Antwort: '+previous.answer),make('p','Status: wartet auf Prüfung · keine Vergütung'),reviewControl(previous));
        }else if(inbox.enabled===true){
          const form=document.createElement('form'); form.className='ai-form';
          const answer=document.createElement('textarea'); answer.required=true; answer.maxLength=1000; answer.rows=4;
          const source=document.createElement('input'); source.maxLength=300;
          const aLabel=make('label','Deine Antwort (lokal gespeichert)','ai-wide'); aLabel.append(answer);
          const sLabel=make('label','Quelle oder Begründung (optional)','ai-wide'); sLabel.append(source);
          const send=make('button','Zur Prüfung einreichen','primary-button ai-wide'); send.type='submit';
          const result=make('p','','live-status ai-wide'); result.setAttribute('role','status');
          form.append(aLabel,sLabel,send,result);
          form.addEventListener('submit',async event=>{
            event.preventDefault(); if(busy||send.disabled)return;
            lock(true); send.disabled=true; result.textContent='Saving locally…';
            try{
              const rec=await request('answer-inbox',{task_id:task.id,snapshot_sha256:q.snapshot_sha256,answer:answer.value,source:source.value});
              if(rec.status!=='pending_review'||rec.learning_mutated!==false||rec.reward_reserved!==false) throw new Error('Ungültige Eingangsbestätigung');
              result.textContent='Gespeichert · wartet auf Prüfung · keine Vergütung';
              answer.readOnly=true; source.readOnly=true;
              d.append(reviewControl(rec));
            }catch(e){result.textContent=e.message+' · Frage ggf. neu laden';send.disabled=false;}
            finally{lock(false);}
          });
          d.append(form);
        }else d.append(make('p','Posteingang aus · starte den Explorer mit --enable-answer-inbox'));
        return d;
      });
      el('ai-curiosity-metrics').replaceChildren(metric('Ausgewählte Fragen',r.tasks.length),metric('Prüfzeit in Minuten',r.budget.estimated_minutes_selected),metric('Zurückgestellt',r.deferred_count));
      el('ai-curiosity-tasks').replaceChildren(...cards);
      text('ai-curiosity-json',JSON.stringify(report,null,2));
      status('ai-curiosity-status',r.tasks.length ? 'Lokale Vorschläge · keine Ausführung oder Vergütung' : 'Keine Fragen ausgewählt · '+r.decision,'ok');
    }catch(e){status('ai-curiosity-status',e.message+' · bitte später erneut versuchen','warn');}
    finally{lock(false);}
  }
  el('ai-curiosity-refresh').addEventListener('click',loadCuriosity);
  async function simulateVault() {
    if (busy) return; lock(true);
    status('ai-vault-status','Simulation läuft …','info');
    el('ai-vault-metrics').replaceChildren(); el('ai-vault-stages').replaceChildren(); text('ai-vault-json','—');
    try {
      const r=await request('vault-demo');
      if (r.mode !== 'SIMULATED INPI' || r.fixture_only !== true || r.real_payment !== false || r.learning_mutated !== false || r.replay_verified !== true || !Array.isArray(r.stages) || r.available+r.reserved+r.paid !== r.initial) throw new Error('Ungültiger Simulationsbericht');
      el('ai-vault-metrics').replaceChildren(metric('Verfügbare Test-INPI',r.available),metric('Reservierte Test-INPI',r.reserved),metric('Ausgezahlte Test-INPI',r.paid),metric('Tageslimit im Test',r.daily_limit));
      for (const stage of r.stages) {
        const d=make('article','','ai-candidate');
        d.append(make('h3',stage.stage),make('p','Verfügbar '+stage.available+' · Reserviert '+stage.reserved+' · Ausgezahlt '+stage.paid+' Test-INPI'));
        el('ai-vault-stages').append(d);
      }
      text('ai-vault-json',JSON.stringify(r,null,2));
      status('ai-vault-status','Simulation geprüft · keine echte Zahlung oder Lernänderung','ok');
    }catch(e){status('ai-vault-status',e.message,'warn');}finally{lock(false);}
  }
  el('ai-vault-run').addEventListener('click',simulateVault);
  el('ai-contribution-refresh').addEventListener('click',contributionVault);
  el('ai-control-refresh').addEventListener('click',loadControl);
  el('ai-control-filter').addEventListener('change',renderControl);
  const familyLabel = {row:'Reihe',vertical:'Spalte',left:'Linksdiagonale',right:'Rechtsdiagonale',stream:'Fortlaufend',zigzag_plus:'Zickzack rechts',zigzag_minus:'Zickzack links'};
  function pathView(m,words=[],selected=0) {
    const wrap=make('div','','research-path');
    if(!Array.isArray(m.coordinates)||!m.coordinates.length)return wrap;
    const api=window.InpinityResearchPath;
    const choices=api.wordChoices(m.target,words);
    const chosen=choices[selected]||choices[0];
    const groups=chosen?.groups||null;
    const labels=groups?api.annotate(m.target,groups):null;
    if(chosen){
      wrap.append(make('h4',chosen.word+' · '+groups.map(g=>g.value).join(' | ')));
      if(choices.length>1){
        const label=make('label','Buchstabenaufteilung: ');
        const select=make('select','');
        choices.forEach((choice,i)=>{const o=make('option',choice.word+' · '+choice.groups.map(g=>g.value).join(' | '));o.value=String(i);select.append(o);});
        select.value=String(selected);select.addEventListener('change',()=>wrap.replaceWith(pathView(m,words,Number(select.value))));
        label.append(select);wrap.append(label);
      }
    }
    const fullLink=api.link(m,undefined,groups);
    if(fullLink){const a=make('a','Gesamten Pfad in der Pyramide öffnen','live-refresh');a.href=fullLink;a.target='_blank';a.rel='noopener';wrap.append(a);}
    const points=make('div','','research-slots');
    const rows=m.coordinates.map(c=>c.row), cols=m.coordinates.map(c=>c.column);
    const minRow=Math.min(...rows), minCol=Math.min(...cols);
    const height=Math.max(...rows)-minRow+1, width=Math.max(...cols)-minCol+1;
    const spatial=height<=12&&width<=12&&m.coordinates.every(c=>Number.isInteger(c.row)&&Number.isInteger(c.column));
    if(spatial){points.classList.add('research-spatial');points.style.gridTemplateColumns='repeat('+width+',minmax(96px,1fr))';}
    for(const [i,c] of m.coordinates.entries()){
      if(!Number.isInteger(c.slot)||c.slot<1||c.slot>1000000)continue;
      const a=make('a','','research-slot');a.href=api.link(m,c.slot,groups)||'./?slot='+c.slot+'#pyramid-view';a.target='_blank';a.rel='noopener';
      const source=m.sources?.[i];
      if(spatial){a.style.gridRow=String(c.row-minRow+1);a.style.gridColumn=String(c.column-minCol+1);}
      const letter=labels?.[i];
      if(letter){
        a.classList.add('research-group-'+(letter.group%2));
        const tag=make('span','','research-letter-tag');
        tag.append(make('b',letter.letter),make('small',letter.value+' · '+letter.part+'/'+letter.length));
        a.append(tag);
      }
      a.append(make('small',(i+1)+'. Slot '+c.slot+' · R'+c.row+'/P'+c.position),
        make('strong',source==='phi'?c.phi:c.pi,source==='phi'?'phi-text':'pi-text'),
        make('small','π '+c.pi+' / φ '+c.phi+' · '+(source||'Paar')));
      points.append(a);
    }
    wrap.append(make('p',(spatial?'Geometrischer Ausschnitt · Nummern zeigen die Leserichtung.':'Leserichtung →')+(labels?' Gleiche Gruppenfarbe innerhalb eines Buchstabenwerts; 1/2 und 2/2 kennzeichnen seine Ziffern.':'')+' Slot anklicken.'),points);
    return wrap;
  }
  async function wordContext(target,out,provided=null) {
    out.replaceChildren(make('p','Wörterbuchindex wird gelesen…'));
    try{
      const r=provided||await request('research-words',{digits:target});
      if(r.kind!=='inpinity-pyramid-word-context'||r.target!==target||r.local_only!==true||
        ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence'].some(k=>r[k]!==false)||!Array.isArray(r.groups))throw new Error('Ungültiger Wortkontext');
      out.replaceChildren(make('h4','Welche Wörter passen zur Zahl '+target+'?'),
        make('p','Summengleichheit ist keine vollständige Buchstabenfolge und kein Bedeutungsnachweis.'));
      const names={de:'Deutsch',grc:'Altgriechisch',he:'Hebräisch'};
      for(const g of r.groups){
        const section=make('details','','research-language');
        section.open=g.language==='grc'&&target==='888'||g.language==='he'&&target==='45'||g.language==='de'&&target==='74';
        section.append(make('summary',(names[g.language]||g.language)+' · '+(g.available?g.displayed_words.length+' angezeigte Schreibweisen':'nicht indexiert')));
        if(!g.available){section.append(make('p','Kein verfügbarer lokaler Index.'));out.append(section);continue;}
        section.append(make('p',g.index_progress.indexed+' indexierte Einträge · '+(g.index_progress.complete?'vollständig':'Teilindex')+(g.truncated?' · weitere Treffer möglich':'')));
        if(!g.displayed_words.length)section.append(make('p','Keine Übereinstimmung im aktuellen Indexausschnitt.'));
        for(const w of g.displayed_words){
          const d=make('details','','research-word');
          d.append(make('summary',w.word+' · '+w.fields.map(f=>f==='sum'?'Summe '+w.encoding.sum:'Code '+w.code).join(' · ')));
          d.append(wordActions(g.language,w.word,w.encoding.digits));
          d.append(make('p',w.fields.map(f=>f==='sum'?'Gleiche Summe':'Gleiche vollständige Ziffernfolge').join(' · ')));
          const chips=make('div','','research-letters');
          for(const l of w.letters){const chip=make('span','','research-letter');chip.append(make('b',l.letter),make('small',l.value));chips.append(chip);}
          d.append(chips,make('p','Summe '+w.encoding.sum+' · vollständiger Code '+w.code));
          const go=make('button','Vollständigen Wortpfad suchen','live-refresh');go.type='button';
          go.addEventListener('click',()=>{if(busy)return;el('ai-pyramid-input').value=w.word;el('ai-pyramid-system').value=w.system;openPanel('ai-pyramid-lab');pyramidLab({word:w.word,system:w.system});});
          const ref=make('details','');ref.append(make('summary','Wörterbuchquelle'),make('p',g.source+' · Zeilen '+w.entry_lines.join(', ')),make('p',g.attribution));d.append(go,ref);section.append(d);
        }
        out.append(section);
      }
      return r;
    }catch(e){out.replaceChildren(make('p','Wortkontext nicht verfügbar: '+e.message+' · lokalen numerischen Index und Explorer prüfen.'));return null;}
  }
  function contextWords(r){
    return (r?.groups||[]).flatMap(g=>(g.displayed_words||[]).filter(w=>w.fields.includes('digits')));
  }
  function renderScanPaths(out,target,paths,words=[]) {
    const hits=paths.filter(p=>p.hits>0);
    out.append(make('p',hits.length?hits.length+' Pfadvarianten mit Treffern (überlappende Varianten möglich).':'Kein exakter Treffer in den untersuchten Pfadfamilien.'));
    for(const p of hits){
      const detail=make('details','');
      detail.append(make('summary',(familyLabel[p.mode]||p.mode)+' · '+p.source+' · '+(p.reverse?'rückwärts':'vorwärts')+' · '+p.hits+' Treffer'));
      for(const m of p.sample)detail.append(pathView(m,words));
      out.append(detail);
    }
  }
  async function fullScan(target,out,words=[]){
    if(busy)return;lock(true);
    out.replaceChildren(make('p','Suche in allen 1.000 Genesis-Reihen…'));
    try{
      const r=await request('research-scan',{digits:target});
      if(r.kind!=='inpinity-pyramid-scan'||r.target!==target||r.slots!==1000000||r.query_count!==42||
        ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence'].some(k=>r[k]!==false))throw new Error('Ungültiger Suchbericht');
      out.replaceChildren(make('h4','Gesamte Genesis · 1.000.000 Slots · 42 Varianten'));
      renderScanPaths(out,target,r.paths,[...words,...r.known_words.filter(w=>w.fields.includes('digits')),...contextWords(r.word_context)]);
      for(const w of r.known_words)out.append(make('p','Bekannter Wortschatz: '+w.word+' · '+w.fields.map(f=>f==='digits'?'vollständiger Code':'Buchstabensumme').join(' / ')));
      if(r.word_context){const words=make('div','');out.append(words);await wordContext(target,words,r.word_context);}
      else out.append(make('p','Kein lokaler Wörterbuchindex verfügbar.'));
      out.append(make('p','Exakte Ziffernfolge; keine statistische oder semantische Bestätigung. Je Variante eine Beispielfundstelle.'));
    }catch(e){out.replaceChildren(make('p','Gesamtsuche nicht verfügbar: '+e.message+' · Explorer mit --enable-research-review prüfen.'));}
    finally{lock(false);}
  }
  async function pyramidLab(data) {
    if(busy)return;lock(true);
    status('ai-pyramid-status','Suche in der Genesis-Pyramide…','info');
    el('ai-pyramid-results').replaceChildren();text('ai-pyramid-json','—');
    try{
      const r=await request('pyramid-lab',data);
      if(r.kind!=='inpinity-pyramid-lab'||r.learning_mutated!==false||r.consensus_mutated!==false||r.reward_reserved!==false||!Array.isArray(r.results))throw new Error('Ungültiger Pyramidenbericht');
      const out=el('ai-pyramid-results');
      for(const w of r.words){
        if(w.language)out.append(linkedWord(w.word,w.language));
        out.append(make('p',w.word+' · '+w.system+' · '+w.encoding.values.join(' + ')+' = '+w.encoding.sum+' · Ziffernfolge '+w.encoding.digits));
      }
      for(const t of r.results){
        const d=make('article','','ai-candidate');
        d.append(make('h3',t.digits),make('p',t.origins.map(o=>o.word+' ('+(o.field==='sum'?'Buchstabensumme':'vollständige Buchstabenwertfolge')+')').join(' · ')||'Kein exakt passendes bekanntes Wort'));
        const wordPanel=make('div','','research-word-context');
        const context=data.digits?await wordContext(t.digits,wordPanel):null;
        const words=[...r.words.filter(w=>w.encoding.digits===t.digits),...contextWords(context)];
        const hits=t.paths.filter(p=>p.hits>0);
        if(!hits.length)d.append(make('p','Keine Treffer im untersuchten Bereich.'));
        const paths=make('details','');paths.append(make('summary',hits.length+' Pfadvarianten mit Treffern · anklicken'));
        paths.open=hits.length>0;
        for(const p of hits){
          const detail=make('details','');detail.append(make('summary',(familyLabel[p.mode]||p.mode)+' · '+p.source+' · '+(p.reverse?'rückwärts':'vorwärts')+' · '+p.hits+' Treffer'));
          for(const m of p.sample)detail.append(pathView(m,words));
          paths.append(detail);
        }
        if(hits.length)d.append(paths);
        if(t.digits.length<=128){
          const scanButton=make('button','Gesamte Genesis nach '+t.digits+' durchsuchen','live-refresh');scanButton.type='button';
          const scanResult=make('div','','research-word-context');
          scanButton.addEventListener('click',()=>fullScan(t.digits,scanResult,words));d.append(scanButton,scanResult);
        }
        if(data.digits)d.append(wordPanel);
        out.append(d);
      }
      text('ai-pyramid-json',JSON.stringify(r,null,2));
      status('ai-pyramid-status',r.slots+' Slots · '+r.known_vocabulary_count+' bekannte Wörter · '+r.candidate_count+' Kandidaten'+(r.discovery_truncated?' (Auswahl begrenzt)':'')+' · rein explorativ, keine Lernänderung','ok');
    }catch(e){status('ai-pyramid-status',e.message,'warn');}finally{lock(false);}
  }
  el('ai-pyramid-form').addEventListener('submit',e=>{e.preventDefault();const v=el('ai-pyramid-input').value.trim(),s=el('ai-pyramid-system').value;pyramidLab(s==='digits'||/^[0-9]+$/.test(v)?{digits:v}:{word:v,system:s});});
  el('ai-pyramid-discover').addEventListener('click',()=>pyramidLab({}));
  function registerResult(r,action,language){
    if(r.kind!=='inpinity-pyramid-register'||r.action!==action||r.language!==language||r.local_only!==true||
       ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence','real_payment'].some(k=>r[k]!==false))throw new Error('Ungültiger Registerbericht');
    return r;
  }
  function displayDiscovery(r){
    const out=el('ai-discovery-results');
    if(r.kind!=='inpinity-pyramid-discovery'||r.slots!==1000000||!Array.isArray(r.results)||
       ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence'].some(k=>r[k]!==false))throw new Error('Ungültiger Entdeckungsbericht');
      out.replaceChildren(make('p',r.scanned_codes+' Codes geprüft · '+r.matched_codes+' vollständige Codes gefunden · '+r.path_queries+' Suchvarianten · '+(r.index_progress.complete?'Index vollständig':'Teilindex')));
      out.append(make('p','Seite: '+(r.after_code||'Anfang')+' → '+(r.next_after_code||'Ende des aktuellen Indexbereichs')+' · Trefferzahlen können dieselben physischen Pfade enthalten.'));
      for(const hit of r.results){
        const d=make('details','','research-word');
        d.append(make('summary',hit.words.map(w=>w.word).join(' / ')+' · '+hit.code+' · '+hit.positive_queries+' positive Varianten'));
        for(const w of hit.words){
          d.append(make('h4',w.word),wordActions(r.language,w.word,hit.code,r));
          const chips=make('div','','research-letters');
          for(const l of w.letters){const chip=make('span','','research-letter');chip.append(make('b',l.letter),make('small',l.value));chips.append(chip);}
          d.append(chips,make('p','Vollständiger Code '+w.encoding.digits+' · Buchstabensumme '+w.encoding.sum+' · Wörterbuchzeilen '+w.entry_lines.join(', ')));
        }
        d.append(pathView(hit.sample,hit.words));
        const meta=make('details','');meta.append(make('summary','Weitere Trefferzahlen und Quelle'),make('p',r.source+' · '+r.attribution+(hit.references_truncated?' · weitere Wörterbuchzeilen vorhanden':'')),make('pre',JSON.stringify(hit.paths,null,2),'ai-json'));d.append(meta);
        out.append(d);
      }
  }
  async function savedPage(language,snapshot,cursor){
    const r=registerResult(await request('research-register-show',{language,snapshot,after_code:cursor}),'show',language);
    if(r.report?.index_snapshot!==snapshot||r.report?.after_code!==cursor||r.report?.language!==language)throw new Error('Falsche gespeicherte Seite');
    displayDiscovery(r.report);
  }
  async function registerStatus(language,openLatest=true){
    const r=registerResult(await request('research-register-status',{language}),'status',language);
    const p=r.progress;
    discoveryLanguage=language;
    discoveryCursor=p.complete?null:{snapshot:r.index_snapshot,after_code:p.next_after_code};
    el('ai-discovery-progress').replaceChildren(metric('Gespeicherte Seiten',p.pages),metric('Geprüfte Codes',p.scanned_codes),
      metric('Gefundene Codes',p.matched_codes),metric('Indexierte Einträge',r.index_progress.indexed),
      metric('Index',r.index_progress.complete?'Vollständig':'Teilindex'));
    const history=el('ai-discovery-history');history.replaceChildren();
    const snapshotSelect=make('select','');
    for(const s of [{index_snapshot:r.index_snapshot,pages:p.pages},...r.previous_snapshots]){
      const option=make('option',(s.index_snapshot===r.index_snapshot?'Aktueller Indexstand':'Früherer Indexstand')+' · '+s.pages+' Seiten · '+s.index_snapshot.slice(0,10));
      option.value=s.index_snapshot;snapshotSelect.append(option);
    }
    const pageSelect=make('select',''),open=make('button','Gespeicherte Seite öffnen','live-refresh');open.type='button';
    function pages(items){
      pageSelect.replaceChildren();
      for(const item of items){const option=make('option','Seite '+item.page+' · '+item.matched_codes+'/'+item.scanned_codes+' Treffer');option.value=item.after_code;pageSelect.append(option);}
      if(items.length)pageSelect.selectedIndex=items.length-1;
      open.disabled=!items.length;
    }
    pages(r.page_catalog);
    const label=make('label','Indexstand: ');label.append(snapshotSelect);
    const pageLabel=make('label','Suchseite: ');pageLabel.append(pageSelect);
    history.append(label,pageLabel,open);
    snapshotSelect.addEventListener('change',async()=>{
      if(busy)return;lock(true);open.disabled=true;
      try{
        const cat=registerResult(await request('research-register-catalog',{language,snapshot:snapshotSelect.value}),'catalog',language);
        if(cat.index_snapshot!==snapshotSelect.value)throw new Error('Falscher Indexstand');
        pages(cat.page_catalog);
      }catch(e){pageSelect.replaceChildren();status('ai-discovery-status',e.message,'warn');}
      finally{lock(false);}
    });
    open.addEventListener('click',async()=>{
      if(busy||pageSelect.selectedIndex<0)return;lock(true);
      try{await savedPage(language,snapshotSelect.value,pageSelect.value);status('ai-discovery-status','Gespeicherte Seite geladen · keine Neuberechnung','ok');}
      catch(e){status('ai-discovery-status',e.message,'warn');}
      finally{lock(false);}
    });
    if(openLatest&&r.page_catalog.length)await savedPage(language,r.index_snapshot,r.page_catalog[r.page_catalog.length-1].after_code);
    else if(openLatest)el('ai-discovery-results').replaceChildren(make('p','Noch keine Suchseite gespeichert. Nächste 64 Codes suchen & speichern.'));
    status('ai-discovery-status',p.complete?'Aktueller Indexbereich abgeschlossen':'Register geladen · bereit zum Fortsetzen','ok');
  }
  async function discoverWords(resume){
    if(busy||resume&&!discoveryCursor)return;
    const language=el('ai-discovery-language').value;
    if(resume&&language!==discoveryLanguage)return;
    lock(true);
    try{
      if(!resume){await registerStatus(language);return;}
      status('ai-discovery-status','Nächste Suchseite wird berechnet und lokal gespeichert…','info');
      const r=registerResult(await request('research-register-next',{language,...discoveryCursor}),'next',language);
      if(r.report)displayDiscovery(r.report);
      await registerStatus(language,false);
    }catch(e){discoveryCursor=null;status('ai-discovery-status',e.message+' · Register erneut laden (auch nach Verbindungsfehler)','warn');}
    finally{lock(false);}
  }
  el('ai-discovery-start').addEventListener('click',()=>discoverWords(false));
  el('ai-discovery-next').addEventListener('click',()=>discoverWords(true));
  el('ai-discovery-language').addEventListener('change',()=>{discoveryCursor=null;el('ai-discovery-next').disabled=true;for(const id of ['ai-discovery-results','ai-discovery-progress','ai-discovery-history'])el(id).replaceChildren();status('ai-discovery-status','Register für gewähltes Wörterbuch laden.','info');});
  let networkReport=null;
  const networkLabels={identical:'Identisch',contained:'Enthalten',partial:'Teilweise überlappend',reversed:'Umgekehrt',reverse_contained:'Umgekehrt enthalten'};
  const networkLanguages={de:'Deutsch',grc:'Altgriechisch',he:'Hebräisch',en:'Englisch',la:'Lateinisch',el:'Griechisch',ru:'Russisch'};
  const dnaLayerNames={senses:'Bedeutungen',morphology:'Wortformen',phonetics:'Aussprache',roots:'Herkunft',relations:'Übersetzungsbeziehungen',diagnostics:'Diagnostik',inventory:'Quelleninventar',review:'Prüfung',context:'Kontext',numeric:'Zahlenwerte'};
  function dnaProfile(p){
    const card=make('article','','network-word dna-profile');
    const heading=make('h4',p.word);heading.dir='auto';
    card.append(heading,make('p',(networkLanguages[p.language]||p.language)+' · Σ '+p.encoding.sum+' · Code '+p.code));
    const teach=make('button','Im Lerndialog erklären','live-refresh');
    teach.onclick=()=>lookupTerm(p.language,p.word);
    card.append(teach);
    const letters=make('div','','research-letters');
    for(const l of p.letters){
      const chip=make('span','','research-letter');chip.append(make('b',l.letter),make('small',l.value));letters.append(chip);
    }
    card.append(letters);
    for(const s of p.source_records){
      const source=make('section','','dna-source');
      source.append(make('h5','Wörterbucheintrag · Zeile '+s.line),make('p','Wortart: '+(s.pos||'nicht angegeben')));
      const glosses=s.senses.flatMap(sense=>sense.glosses);
      source.append(make('strong','Bedeutungen laut Quelle'));
      if(glosses.length){const list=make('ul','');for(const g of glosses){const item=make('li',g);item.dir='auto';list.append(item);}source.append(list);}
      else source.append(make('p','Keine Bedeutung im Auszug vorhanden.'));
      const forms=[...new Set([...s.forms,...s.senses.flatMap(sense=>sense.form_of)])];
      if(forms.length)source.append(make('p','Wortformen / Grundformen: '+forms.join(' · ')));
      source.append(make('strong','Herkunft laut Quelle'),make('p',s.etymology||'Keine Herkunftsangabe im Eintrag.'));
      if(s.translations.length){
        const translations=make('details','');translations.append(make('summary','Übersetzungen im Auszug'));
        for(const t of s.translations)translations.append(make('p',t.language+': '+t.word+(t.sense?' · '+t.sense:'')));
        source.append(translations);
      }
      const ref=make('details','');ref.append(make('summary','Quellennachweis'),make('p',s.source),make('p','Zeile '+s.line+' · '+s.attribution),make('p','Quellendigest: '+s.source_sha256),make('p','Eintragsdigest: '+s.payload_sha256));source.append(ref);
      card.append(source);
    }
    const path=make('details','');path.append(make('summary','Buchstabenblöcke & Fundstelle'),pathView(p.sample,[p]));card.append(path);
    const layers=make('section','','dna-knowledge');
    layers.append(make('h4','Word DNA · 10 Wissensschichten'),make('p','Lesbare Inhalte aus der vorhandenen Sprachengine. Originaltexte der Quellen bleiben erhalten; die Vorschau ist begrenzt.'));
    for(const [key,name] of Object.entries(dnaLayerNames)){
      const view=p.layer_view?.[key];
      const section=make('section','','dna-layer');
      section.append(make('h5',name));
      if(!view){section.append(make('p','Lesbare Daten fehlen. Explorer und AI Engine aktualisieren.'));layers.append(section);continue;}
      section.append(make('p',view.summary));
      if(view.items.length){
        const detail=make('details','');
        detail.open=true;
        detail.append(make('summary','Inhalte ('+view.items.length+'/'+view.item_count+')'));
        for(const entry of view.items){
          const line=make('div','','dna-layer-item');
          const body=make('p',entry.text);body.dir='auto';
          line.append(make('strong',entry.label),body);
          if(entry.source&&Number.isInteger(entry.line)){
            const ref=make('details','');ref.append(make('summary','Quelle · Zeile '+entry.line),make('p',entry.source));line.append(ref);
          }
          detail.append(line);
        }
        if(view.truncated)detail.append(make('small','Weitere Inhalte im vollständigen Datenbestand; hier höchstens sechs Einträge.'));
        section.append(detail);
      }
      layers.append(section);
    }
    const integrity=make('details','');
    integrity.append(make('summary','Technische Prüfsummen (Hashes)'));
    for(const [key,value] of Object.entries(p.layer_sha256))integrity.append(make('p',(dnaLayerNames[key]||key)+': '+value));
    integrity.append(make('p','Word-DNA-Hash: '+p.dna_sha256),make('p',p.dna_scope),make('p','Fundstellenbericht: '+p.report_sha256));
    layers.append(integrity);card.append(layers);
    return card;
  }
  let controlReport=null;
  const controlStages={
    inconsistent:['Klärung erforderlich','Historische Nachweise und aktiven Lernkontext abgleichen.'],
    review_pending:['Menschliche Prüfung offen','Originale Word DNA und Vorprüfung öffnen.'],
    lesson_pending:['Lernvorschau offen','Originalen Forschungsbericht und Lernvorschau prüfen.'],
    simulation_pending:['Simulationsnachweis offen','Aktuelle Vergütungsvorschau prüfen; nur lokale Simulation.'],
    revision_required:['Überarbeitung erforderlich','Korrekturverfahren noch nicht verfügbar.'],
    rejected:['Abgelehnt','Keine Übernahme vorgesehen.'],
    unsupported_transfer:['Transfer nicht unterstützt','V1 unterstützt nur Wortart-Lektionen.'],
    completed:['Lokaler Zyklus abgeschlossen','Aktive Lektion und passender historischer Simulationsnachweis vorhanden.']
  };
  function renderControl(){
    const out=el('ai-control-items');out.replaceChildren();
    if(!controlReport)return;
    const filter=el('ai-control-filter').value;
    const items=controlReport.items.filter(r=>filter==='all'||(filter==='completed'?r.stage==='completed':r.stage!=='completed'&&r.stage!=='rejected'));
    for(const r of items){
      const item=make('article','','ai-candidate'),stage=controlStages[r.stage];
      item.append(make('strong',r.title),make('p',stage[0]),make('small',stage[1]));
      const words=r.words.map(w=>w.word+' ('+w.language+') · '+w.code).join(' / ');
      item.append(make('p',words));
      const d=make('details','');
      d.append(make('summary','Antwort, Prüfung und Lernstatus'),make('p',r.answer),make('p','Quelle: '+r.source));
      if(r.review)d.append(make('p','Entscheidung: '+r.review.decision),make('p',r.review.note));
      if(r.lesson)d.append(make('p','Lektion: '+r.lesson.sentence+' · '+r.lesson.label),
        make('p',r.active_uncontested_lesson?'Aktiver, konfliktfreier Kontext':'Aktiver Kontext nicht bestätigt'));
      if(r.receipt)d.append(make('p','Beleg #'+r.receipt.seq+' · '+r.receipt.amount+' SIMULATED INPI · '+r.receipt.day+' UTC'));
      const raw=make('details','');raw.append(make('summary','Technische Referenzen'),make('pre',JSON.stringify(r,null,2),'ai-json'));d.append(raw);item.append(d);
      const link=make('a','Zum Wortnetz');link.href='#ai-word-network';item.append(link);
      out.append(item);
    }
    if(!items.length)out.append(make('p','Keine Beiträge in dieser Ansicht.'));
  }
  async function loadControl(){
    if(busy)return;lock(true);
    controlReport=null;el('ai-control-items').replaceChildren();el('ai-control-metrics').replaceChildren();
    status('ai-control-status','Gespeicherte Forschungsdaten werden abgeglichen…','info');
    try{
      const r=await request('research-control',{});
      if(r.kind!=='inpinity-research-control'||r.scope!=='stored_word_answers_only'||
        r.local_only!==true||r.current_sources_rechecked!==false||r.cross_store_atomic!==false||
        ['learning_mutated','consensus_mutated','real_payment','redeemable','reward_reserved'].some(k=>r[k]!==false)||
        !Array.isArray(r.items)||r.items.length!==r.total||r.items.length>100||
        r.items.some(i=>!Object.hasOwn(controlStages,i.stage)||!Array.isArray(i.words)))
        throw new Error('Ungültiger Forschungsstand');
      controlReport=r;
      el('ai-control-metrics').append(metric('Gespeicherte Antworten',r.total),
        metric('Prüfung offen',r.counts.review_pending),metric('Abgeschlossen',r.counts.completed),
        metric('Aktive Lernkontexte gesamt',r.learning.contexts),metric('Klärung erforderlich',r.counts.inconsistent),
        metric('Simuliert gutgeschrieben',r.vault.credited));
      renderControl();
      status('ai-control-status','Lokale Bestandsaufnahme geladen · Quellen nicht neu geprüft','ok');
    }catch(e){controlReport=null;el('ai-control-items').replaceChildren();el('ai-control-metrics').replaceChildren();
      status('ai-control-status',e.message+' · keine Bestandsaufnahme bestätigt','warn');
    }finally{lock(false);}
  }
  function simulationReadOnly(r){
    if(r.local_only!==true||r.mode!=='SIMULATED INPI'||
      ['real_payment','redeemable','independent_review_verified','source_verified','learning_mutated','consensus_mutated','reward_reserved'].some(k=>r[k]!==false))
      throw new Error('Ungültiger lokaler Simulationsbericht');
    return r;
  }
  async function contributionVault(){
    if(busy)return;lock(true);
    const metrics=el('ai-contribution-metrics'),out=el('ai-contribution-receipts');
    metrics.replaceChildren();out.replaceChildren();
    status('ai-contribution-status','Lokale Nachweise werden gelesen…','info');
    try{
      const r=simulationReadOnly(await request('research-word-reward-status',{}));
      if(r.kind!=='inpinity-pyramid-word-reward-status'||!Array.isArray(r.receipts)||
         ![r.initial,r.available,r.credited,r.reserved,r.daily_limit,r.reward].every(v=>Number.isSafeInteger(v)&&v>=0)||
         r.available+r.credited+r.reserved!==r.initial||r.receipts.length*r.reward!==r.credited)
        throw new Error('Ungültige Vault-Abrechnung');
      metrics.append(metric('Testbudget gesamt',r.initial),metric('Verfügbar · simuliert',r.available),
        metric('Gutgeschrieben · simuliert',r.credited),metric('Tageslimit UTC',r.daily_limit));
      for(const receipt of r.receipts){
        simulationReadOnly(receipt);
        const item=make('article','','ai-candidate');
        item.append(make('strong','Beleg #'+receipt.seq+' · '+receipt.amount+' SIMULATED INPI'),
          make('p',receipt.day+' UTC · '+receipt.recipient));
        const details=make('details','');
        details.append(make('summary','Forschungsreferenzen und Prüfsumme'),
          make('pre',JSON.stringify(receipt,null,2),'ai-json'));item.append(details);out.append(item);
      }
      if(!r.receipts.length)out.append(make('p','Noch keine lokalen Simulationsnachweise.'));
      status('ai-contribution-status','Lokaler Stand geladen · keine echte Auszahlung','ok');
    }catch(e){
      metrics.replaceChildren();out.replaceChildren();
      status('ai-contribution-status',e.message+' · Forschungsfreigabe / Explorer-Version prüfen','warn');
    }finally{lock(false);}
  }
  function terminalConfirmation(kind,data,preview){
    const command=globalThis.InpinityResearchConfirm?.command(kind,data,preview);
    if(!command)return null;
    const detail=make('details','');
    detail.append(make('summary','Vorbereiteten Terminalbefehl anzeigen'),
      make('p',kind==='lesson'?'Ausführung übernimmt genau die angezeigte lokale Lektion.':
        'Ausführung speichert genau einen nicht einlösbaren Simulationsnachweis.'),
      make('p','Nur nach eigener Prüfung im Repository-Hauptverzeichnis ausführen. Der Befehl enthält die ausdrückliche Freigabe. Geänderte Prüfsummen erfordern eine neue Vorschau.'),
      make('pre',command,'ai-json'));
    const copy=make('button','Befehl kopieren','live-refresh');copy.type='button';
    const feedback=make('small','');feedback.setAttribute('role','status');
    copy.addEventListener('click',async()=>{
      try{await navigator.clipboard.writeText(command);feedback.textContent='Kopiert · noch nicht ausgeführt.';}
      catch(e){feedback.textContent='Kopieren nicht verfügbar. Text oben manuell auswählen.';}
    });
    detail.append(copy,feedback);
    return detail;
  }
  function wordTransfer(q,query,saved,review){
    const panel=make('section','','dna-source');
    panel.append(make('h5','Kontrollierte Lern- und Vergütungsvorschau'));
    if(q.kind!=='lexical_context'){
      panel.append(make('p','V1 unterstützt nur Wortart-Lektionen aus Bedeutungs- und Gebrauchsfragen.'));
      return panel;
    }
    const label=make('label','Beispielsatz exakt aus der gespeicherten Antwort');
    const sentence=make('input','');sentence.maxLength=600;label.append(sentence);
    const lesson=make('button','Lernvorschau prüfen','live-refresh');lesson.type='button';
    const reward=make('button','Simulierte Vergütung prüfen','live-refresh');reward.type='button';reward.disabled=true;
    const out=make('div','');out.setAttribute('role','status');
    const rewardOut=make('div','');rewardOut.setAttribute('role','status');
    const ids={question_id:q.id,answer_id:saved.answer_sha256,review_id:review.review_sha256};
    let checkedSentence=null;
    sentence.addEventListener('input',()=>{
      checkedSentence=null;reward.disabled=true;out.replaceChildren();rewardOut.replaceChildren();
    });
    function body(s){return {...query,...ids,sentence:s};}
    lesson.addEventListener('click',async()=>{
      if(busy)return;
      const s=sentence.value.trim();
      reward.disabled=true;checkedSentence=null;rewardOut.replaceChildren();
      if(!s||!saved.answer.includes(s)){out.textContent='Bitte den Beispielsatz wortgetreu aus der gespeicherten Antwort übernehmen.';return;}
      lock(true);lesson.disabled=true;sentence.disabled=true;
      out.textContent='Lernvorschau wird gelesen…';
      try{
        const r=await request('research-word-lesson-preview',body(s));
        if(r.kind!=='inpinity-pyramid-word-lesson-preview'||r.question_id!==q.id||
          r.answer_sha256!==ids.answer_id||r.review_sha256!==ids.review_id||r.local_only!==true||
          r.requires_explicit_confirmation!==true||
          ['learning_mutated','consensus_mutated','reward_reserved','real_payment','source_verified'].some(k=>r[k]!==false)||
          !['already_recorded','ready_for_explicit_operator_confirmation','blocked_existing_context_or_conflict'].includes(r.status))
          throw new Error('Ungültiger Lernvorschau-Bericht');
        const names={already_recorded:'Identische Lektion bereits vorhanden',
          ready_for_explicit_operator_confirmation:'Lernlektion vorbereitet · Terminalfreigabe erforderlich',
          blocked_existing_context_or_conflict:'Blockiert · Kontext bereits vorhanden oder Konflikt'};
        const p=r.candidate.payload;
        out.replaceChildren(make('strong',names[r.status]),make('p',p.word+' · '+p.label+' · '+p.sentence),
          make('small','Quelle nicht unabhängig verifiziert. Keine Lernänderung durch diese Ansicht.'));
        const detail=make('details','');detail.append(make('summary','Lernvorschau und Referenzen'),make('pre',JSON.stringify(r,null,2),'ai-json'));out.append(detail);
        const terminal=terminalConfirmation('lesson',body(s),r);if(terminal)out.append(terminal);
        if(r.status==='already_recorded'){checkedSentence=s;reward.disabled=false;}
      }catch(e){out.textContent=e.message+' · keine Lernvorschau bestätigt.';}
      finally{sentence.disabled=false;lesson.disabled=false;lock(false);}
    });
    reward.addEventListener('click',async()=>{
      if(busy||checkedSentence===null||sentence.value.trim()!==checkedSentence)return;
      lock(true);reward.disabled=true;lesson.disabled=true;sentence.disabled=true;
      rewardOut.textContent='Simulationsvorschau wird gelesen…';
      try{
        const r=simulationReadOnly(await request('research-word-reward-preview',body(checkedSentence)));
        if(r.kind!=='inpinity-pyramid-word-reward-preview'||r.refs?.question_id!==q.id||
          r.refs?.answer_sha256!==ids.answer_id||r.refs?.review_sha256!==ids.review_id||
          r.requires_explicit_confirmation!==true)
          throw new Error('Ungültiger Simulationsbezug');
        const names={already_recorded:'Simulierter Vergütungsnachweis bereits vorhanden',
          ready_for_explicit_simulation_confirmation:'Simulation vorbereitet · Terminalfreigabe erforderlich',
          blocked_duplicate_contribution:'Doppelter Beitrag blockiert',blocked_clock:'Datum blockiert',
          blocked_budget:'Testbudget erschöpft',blocked_daily_limit:'Tageslimit erreicht'};
        if(!names[r.status])throw new Error('Unbekannter Simulationsstatus');
        rewardOut.replaceChildren(make('strong',names[r.status]),make('p','Beitrag: '+r.amount+' SIMULATED INPI'),
          make('p','Verfügbar: '+r.available+' · gutgeschrieben: '+r.credited),
          make('small','Keine echte Zahlung oder Einlösung. Diese Vorschau schreibt nichts.'));
        const detail=make('details','');detail.append(make('summary','Simulationsvorschau und Referenzen'),
          make('pre',JSON.stringify(r,null,2),'ai-json'));rewardOut.append(detail);
        const terminal=terminalConfirmation('simulation',body(checkedSentence),r);if(terminal)rewardOut.append(terminal);
      }catch(e){rewardOut.textContent=e.message+' · keine Simulation bestätigt.';}
      finally{sentence.disabled=false;lesson.disabled=false;reward.disabled=false;lock(false);}
    });
    panel.append(label,lesson,out,reward,rewardOut);
    return panel;
  }
  function wordHumanReview(q,query,saved){
    const panel=make('section','','dna-source');
    panel.append(make('h5','Menschliches Prüfprotokoll'));
    const status=make('button','Prüfprotokoll abrufen','live-refresh');status.type='button';
    const out=make('div','');out.setAttribute('role','status');
    const form=make('form','','dna-answer-form');form.hidden=true;
    const label=make('label','Fachliche Entscheidung');
    const decision=make('select','');decision.required=true;
    for(const [value,name] of [['','Bitte auswählen'],['accepted_proposal','Als Wissensvorschlag akzeptieren'],['needs_revision','Überarbeitung erforderlich'],['rejected','Ablehnen']]){
      const option=make('option',name);option.value=value;decision.append(option);
    }
    label.append(decision);
    const noteLabel=make('label','Begründung und geprüfter Beleg (max. 600 Zeichen)');
    const note=make('textarea','');note.rows=4;note.maxLength=600;note.required=true;noteLabel.append(note);
    const submit=make('button','Entscheidung verbindlich speichern','live-refresh');submit.type='submit';
    form.append(label,noteLabel,submit);panel.append(status,out,form);
    let pre=null,existing=false;
    const ids={question_id:q.id,answer_id:saved.answer_sha256};
    function show(r){
      if(r.kind!=='inpinity-pyramid-word-review'||r.local_only!==true||
        ['learning_mutated','consensus_mutated','semantic_admitted','reward_reserved','real_payment','source_verified','answer_verified'].some(k=>r[k]!==false))
        throw new Error('Ungültiges Prüfprotokoll');
      const v=r.review_record;
      if(v===null){existing=false;out.textContent='Noch keine Entscheidung gespeichert.';form.hidden=!pre;return;}
      const names={accepted_proposal:'Als Wissensvorschlag akzeptiert',needs_revision:'Überarbeitung erforderlich',rejected:'Abgelehnt'};
      if(v.question_id!==q.id||v.answer_sha256!==saved.answer_sha256||!names[v.decision])throw new Error('Falscher Prüfbezug');
      existing=true;form.hidden=true;
      out.replaceChildren(make('strong',names[v.decision]),make('p',v.note),
        make('small','Historisches lokales Prüfprotokoll · Status der Lernübernahme separat prüfen.'));
      if(v.decision==='accepted_proposal')out.append(wordTransfer(q,query,saved,v));
    }
    async function read(){
      if(busy)return;lock(true);status.disabled=true;
      try{show(await request('research-word-review-status',ids));}
      catch(e){out.textContent=e.message;form.hidden=true;}
      finally{status.disabled=false;lock(false);}
    }
    status.addEventListener('click',read);
    form.addEventListener('submit',async e=>{
      e.preventDefault();if(busy||existing||!pre||!decision.value||!note.value.trim())return;
      if(!window.confirm('Hast du Antwort und Belege fachlich geprüft? Die erste Entscheidung wird unveränderlich gespeichert.'))return;
      lock(true);submit.disabled=true;
      try{show(await request('research-word-review-decide',{...query,...ids,preflight_id:pre.preflight_sha256,
        decision:decision.value,note:note.value,confirm:true}));}
      catch(e){out.textContent=e.message+' · Vorprüfung und Status erneut abrufen.';pre=null;form.hidden=true;}
      finally{submit.disabled=false;lock(false);}
    });
    return {panel,setPreflight:r=>{
      pre=r?.decision==='human_review_required'?r:null;
      form.hidden=true;
      if(!existing)out.textContent=pre?'Vorprüfung bestanden. Prüfprotokoll abrufen, um eine Entscheidung einzutragen.':'Aktuelle Vorprüfung fehlt; keine neue Entscheidung möglich.';
    }};
  }
  function wordPreflight(q,query,saved){
    const panel=make('section','','dna-source');
    const run=make('button','Knowledge Immune · Vorprüfung starten','live-refresh');run.type='button';
    const out=make('div','');out.setAttribute('role','status');
    const review=wordHumanReview(q,query,saved);
    panel.append(run,out,review.panel);
    run.addEventListener('click',async()=>{
      if(busy)return;lock(true);run.disabled=true;
      review.setPreflight(null);
      out.replaceChildren(make('p','Gespeicherte Antwort und Forschungsgrundlage werden erneut geprüft…'));
      try{
        const r=await request('research-word-preflight',{...query,question_id:q.id,answer_id:saved.answer_sha256});
        if(r.kind!=='inpinity-pyramid-word-preflight'||r.question_id!==q.id||
           r.answer_sha256!==saved.answer_sha256||r.local_only!==true||r.requires_human_review!==true||
           !Array.isArray(r.checks)||['learning_mutated','consensus_mutated','reward_reserved','semantic_admitted','real_payment','source_verified','answer_verified'].some(k=>r[k]!==false)||
           !['human_review_required','blocked_stale_report'].includes(r.decision))
          throw new Error('Ungültiger Prüfbericht');
        out.replaceChildren(make('h5',r.decision==='human_review_required'?'Technische Vorprüfung bestanden · fachliche Prüfung offen':'Blockiert · Forschungsstand geändert oder nicht verfügbar'));
        const labels={pass:'Bestanden',blocked:'Blockiert',not_confirmed:'Nicht bestätigt',human_required:'Menschliche Prüfung',not_assessed:'Nicht untersucht'};
        for(const c of r.checks){
          const item=make('div','','dna-layer-item');
          item.append(make('strong',labels[c.status]||c.status),make('p',c.text));out.append(item);
        }
        const raw=make('details','');raw.append(make('summary','Technischer Prüfbericht'),make('pre',JSON.stringify(r,null,2),'ai-json'));out.append(raw);
        review.setPreflight(r);
      }catch(e){out.replaceChildren(make('p',e.message+' · keine Vorprüfung bestätigt.'));}
      finally{run.disabled=false;lock(false);}
    });
    return panel;
  }
  function wordAnswerForm(q,query,reportId){
    const detail=make('details','');
    detail.append(make('summary','Antwort abgeben / gespeicherte Antwort lesen'));
    const form=make('form','','dna-answer-form');
    const label=make('label','Deine Antwort (max. 600 Zeichen)');
    const answer=make('textarea','');answer.maxLength=600;answer.required=true;answer.rows=4;
    label.append(answer);
    const sourceLabel=make('label','Quelle oder nachvollziehbarer Rechenweg (max. 200 Zeichen)');
    const source=make('input','');source.maxLength=200;source.required=true;sourceLabel.append(source);
    const submit=make('button','Antwort lokal speichern','live-refresh');submit.type='submit';submit.disabled=true;
    const message=make('p','Gespeicherten Status abrufen…');message.setAttribute('role','status');
    const help=make('div','','actions');
    function draft(title,body,reference){
      help.append(action(title,()=>{
        if((answer.value||source.value)&&!confirm('Vorhandenen Entwurf ersetzen?'))return;
        answer.value=body.slice(0,600);
        source.value=reference.slice(0,200);
        answer.focus();
      }));
    }
    for(const entry of q.evidence){
      if(entry.text)draft('Beleg als Entwurf übernehmen',entry.text,entry.source+' · Zeile '+entry.line);
    }
    if(q.kind==='exact_path'){
      const ref=q.words[0];
      draft('Pfad zur Prüfung einfügen',ref.word+' · '+ref.code+' · Slots '+ref.slots.join(' → '),
        'Lokaler Archivbericht '+ref.report_sha256);
    }
    if(help.childElementCount)help.append(make('p','Bitte ergänze deine eigene Prüfung. Erst „Antwort lokal speichern“ sendet den Text.'));
    form.append(help,label,sourceLabel,submit);detail.append(message,form);
    function show(r){
      if(r.kind!=='inpinity-pyramid-word-answers'||r.local_only!==true||
        ['learning_mutated','consensus_mutated','reward_reserved','semantic_admitted','real_payment'].some(k=>r[k]!==false))
        throw new Error('Ungültiger Antwortstatus');
      const saved=r.answer_record;
      if(saved===null){message.textContent='Noch keine Antwort gespeichert.';submit.disabled=false;return;}
      if(saved.question_id!==q.id||saved.status!=='pending_review')throw new Error('Falscher Antwortbezug');
      form.hidden=true;message.replaceChildren(make('strong','Gespeichert · Prüfung offen'),
        make('p',saved.answer),make('p','Quelle: '+saved.source),
        make('small','Antwort gespeichert · Lern- und Vergütungsstatus separat prüfen.'),wordPreflight(q,query,saved));
    }
    let loaded=false;
    detail.addEventListener('toggle',async()=>{
      if(!detail.open||loaded)return;
      if(busy){message.textContent='AI beschäftigt. Bereich erneut öffnen.';return;}
      lock(true);
      try{show(await request('research-word-answer-status',{question_id:q.id}));loaded=true;}
      catch(e){message.textContent=e.message+' · Explorer mit Forschungsfreigabe neu starten.';}
      finally{lock(false);}
    });
    form.addEventListener('submit',async e=>{
      e.preventDefault();if(busy||submit.disabled)return;
      if(!answer.value.trim()||!source.value.trim())return;
      if(!window.confirm('Antwort und Quelle unveränderlich lokal speichern? Dies ist noch keine Wissensfreigabe.'))return;
      lock(true);submit.disabled=true;
      try{
        const r=await request('research-word-answer-submit',{...query,question_id:q.id,report_id:reportId,
          answer:answer.value,source:source.value,confirm:true});
        show(r);
      }catch(e){message.textContent=e.message+' · Frage oder Status erneut laden. Keine Speicherung bestätigt.';submit.disabled=false;}
      finally{lock(false);}
    });
    return detail;
  }
  function dnaQuestions(questions,profiles,query,reportId){
    const panel=make('section','','dna-source');
    panel.append(make('h4','Forschungsfragen zu dieser Fundstelle'),make('p','Automatisch vorbereitete Prüfvorschläge · Antworten lokal speicherbar. Keine automatische Wissensfreigabe oder Vergütung.'));
    if(!Array.isArray(questions)||!questions.length){panel.append(make('p','Keine Prüfvorschläge verfügbar.'));return panel;}
    for(const q of questions){
      const section=make('article','','dna-layer');
      section.append(make('h5',q.title),make('p',q.observation),make('strong',q.question));
      for(const ref of q.words){
        const p=profiles.find(p=>p.word===ref.word&&p.language===ref.language&&p.dna_sha256===ref.dna_sha256&&p.report_sha256===ref.report_sha256);
        if(!p)continue;
        const path=make('details','');
        path.append(make('summary','Fundstelle: '+p.word+' · '+p.code),pathView(p.sample,[p]));section.append(path);
      }
      for(const e of q.evidence){
        const line=make('div','','dna-layer-item');
        line.append(make('strong',e.word+' · Wörterbuchzeile '+e.line),make('p',e.text||'Keine Definition im ausgewählten Auszug.'));
        const source=make('details','');source.append(make('summary','Quelle'),make('p',e.source),make('p',e.source_sha256));line.append(source);section.append(line);
      }
      section.append(wordAnswerForm(q,query,reportId));panel.append(section);
    }
    return panel;
  }
  function dnaControls(a,b=null){
    const wrap=make('div','','dna-panel');
    const controls=make('div','','network-tags');
    const selectWord=n=>{
      const s=make('select','');
      n.words.forEach((w,i)=>{const o=make('option',w.word);o.value=String(i);s.append(o);});
      s.setAttribute('aria-label','Schreibweise auswählen ('+n.language+')');return s;
    };
    const first=selectWord(a),second=b?selectWord(b):null;
    const run=make('button',b?'Word DNA vergleichen':'Word DNA öffnen','live-refresh');run.type='button';
    controls.append(first);if(second)controls.append(second);controls.append(run);
    const out=make('div','','dna-output');
    wrap.append(controls,out);
    run.addEventListener('click',async()=>{
      if(busy)return;
      const word=a.words[Number(first.value)].word;
      const data={language:a.language,word};
      if(b){data.related=b.words[Number(second.value)].word;data.related_language=b.language;}
      lock(true);run.disabled=true;first.disabled=true;if(second)second.disabled=true;
      out.replaceChildren(make('p','Lokale Wörterbuchbelege werden gelesen…'));
      try{
        const r=await request('research-word-dna',data);
        const expected=b?[[a,word],[b,data.related]]:[[a,word]];
        if(r.kind!=='inpinity-pyramid-word-dna'||r.local_only!==true||
           ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence','real_payment','source_verified'].some(k=>r[k]!==false)||
           !Array.isArray(r.profiles)||r.profiles.length!==expected.length||!Array.isArray(r.source_listed_relations))
          throw new Error('Ungültiger DNA-Bericht');
        expected.forEach(([n,w],i)=>{
          const p=r.profiles[i];
          if(p.word!==w||p.language!==n.language||p.code!==n.code||p.index_snapshot!==n.index_snapshot||p.report_sha256!==n.report_sha256)
            throw new Error('Fundstelle oder Indexstand geändert. Wortnetzwerk erneut laden.');
        });
        out.replaceChildren(make('p','Lokale Wörterbuchauszüge · Originalsprache · keine unabhängige Quellenprüfung. Begrenzte Vorschau.'));
        const cards=make('div','',b?'network-pair':'');for(const p of r.profiles)cards.append(dnaProfile(p));out.append(cards);
        if(b){
          const evidence=make('section','','dna-source');
          evidence.append(make('h4','Sprachliche Quellenbeziehungen (getrennt vom Zahlencode)'));
          if(!r.source_listed_relations.length)evidence.append(make('p','Keine direkte Beziehung in den begrenzten Quellenauszügen gefunden. Weitere Belege sind möglich.'));
          for(const link of r.source_listed_relations){
            const name={listed_form:'Aufgeführte Wortform',form_of:'Grundform laut Quelle',listed_translation:'Aufgeführte Übersetzung'}[link.kind]||link.kind;
            evidence.append(make('p',link.first+' → '+link.second+' · '+name+' · Zeile '+link.line),make('small',link.source));
          }
          out.append(evidence);
        }
        out.append(dnaQuestions(r.research_questions,r.profiles,data,r.report_sha256));
        const raw=make('details','');raw.append(make('summary','Technischer DNA-Bericht'),make('pre',JSON.stringify(r,null,2),'ai-json'));out.append(raw);
      }catch(e){out.replaceChildren(make('p',e.message+' · gespeicherte Fundstelle, Wörterbuch und Forschungsfreigabe prüfen.'));}
      finally{run.disabled=false;first.disabled=false;if(second)second.disabled=false;lock(false);}
    });
    first.addEventListener('change',()=>out.replaceChildren());
    if(second)second.addEventListener('change',()=>out.replaceChildren());
    return wrap;
  }
  function readableAnswer(value){
    const raw=String(value);
    return /^(?:sense:|book:)?[a-f0-9]{64}$/i.test(raw)?
      'Die Textquelle zu dieser Kennung ist lokal nicht verfügbar. Im Lerndialog nachschlagen.':raw;
  }
  const archiveKey='inpinity.word-references.v1';
  function references(){
    const rows=JSON.parse(localStorage.getItem(archiveKey)||'[]');
    if(!Array.isArray(rows)||rows.length>100)throw Error('Wortarchiv ungültig');
    return rows;
  }
  function wordActions(language,word,code,report){
    const row=make('div','','actions');
    row.append(action('Erklären · '+word,()=>{
      focusCoach(language,word,word);
      el('coach-form').requestSubmit();
    }),action('Im Wortnetz suchen',()=>{
      el('ai-network-language').value=language;
      el('ai-network-word').value=word;
      openPanel('ai-word-network');
      el('ai-network-form').requestSubmit();
    }));
    if(code)row.append(action('Im Pyramidenlabor prüfen',()=>digitsLab(code)));
    if(report){
      const save=action('Im Wortarchiv merken',()=>{
        try{
          const entry={language,word,code,index_snapshot:report.index_snapshot,report_sha256:report.report_sha256};
          const rows=references().filter(r=>r.language!==language||r.word!==word);
          if(rows.length>=100)throw Error('Archiv voll');
          localStorage.setItem(archiveKey,JSON.stringify([entry,...rows]));
          renderReferences();
          save.textContent='Gemerkt · im Wortnetz öffnen';
          save.onclick=()=>openPanel('ai-word-network');
        }catch{save.textContent='Speichern fehlgeschlagen · Speicher und Grenze von 100 prüfen';}
      });
      row.append(save);
    }
    return row;
  }
  function renderReferences(){
    const list=el('saved-words'),compare=el('saved-comparison');
    list.replaceChildren();compare.replaceChildren();
    try{
      const rows=references(),selected=new Set();
      if(!rows.length)list.append(make('p','Noch keine Fundstellen gemerkt.'));
      for(const r of rows){
        const line=make('details',''),label=make('label',''),box=document.createElement('input');
        box.type='checkbox';
        box.onchange=()=>{
          if(box.checked&&selected.size===2){box.checked=false;return;}
          if(box.checked)selected.add(r);else selected.delete(r);
          compare.replaceChildren();
          if(selected.size===2)compare.append(dnaControls(...[...selected].map(n=>({...n,words:[{word:n.word}]}))));
        };
        label.append(box,document.createTextNode(' Vergleichen · '+r.word+' ('+r.language+')'));
        line.append(make('summary','Code '+r.code+' · öffnen'),wordActions(r.language,r.word,r.code),
          action('Entfernen',()=>{
            localStorage.setItem(archiveKey,JSON.stringify(references().filter(n=>n.report_sha256!==r.report_sha256||n.word!==r.word)));
            renderReferences();
          }));
        list.append(label,line);
      }
    }catch{list.textContent='Lokales Wortarchiv nicht lesbar.';}
  }
  renderReferences();
  function networkWord(n,shared=[]){
    const card=make('div','','network-word');
    const title=make('strong',n.words.map(w=>w.word).join(' / '));title.dir='auto';
    card.append(title,make('p',(networkLanguages[n.language]||n.language)+' · Σ '+n.sums.join(' / ')),make('p',n.code,'network-code'));
    const strip=make('div','','network-digits');
    const groups=window.InpinityResearchPath.wordChoices(n.code,n.words)[0]?.groups;
    const labels=groups?window.InpinityResearchPath.annotate(n.code,groups):null;
    const sharedSet=new Set(shared);
    n.sample.slots.forEach((slot,i)=>{
      const tag=make('span','','network-digit'+(sharedSet.has(slot)?' network-shared':''));
      tag.title='Slot '+slot;
      tag.append(make('b',labels?.[i]?.letter||'·'),make('small',n.code[i]));
      strip.append(tag);
    });
    card.append(strip);
    const detail=make('details','');detail.append(make('summary','Buchstaben & Fundstelle öffnen'));
    detail.addEventListener('toggle',()=>{if(detail.open&&detail.childElementCount===1){
      detail.append(pathView(n.sample,n.words));
      const ref=make('details','');ref.append(make('summary','Wörterbuch und Bericht'),make('p',n.source),make('p','Bericht: '+n.report_sha256),make('p','Wörterbuchzeilen: '+n.words.flatMap(w=>w.entry_lines).join(', ')));detail.append(ref);
    }});
    for(const w of n.words)card.append(wordActions(n.language,w.word,n.code,n));
    card.append(detail,dnaControls(n));return card;
  }
  function displayNetwork(){
    const out=el('ai-network-results');out.replaceChildren();
    if(!networkReport)return;
    const r=networkReport,nodes=new Map(r.nodes.map(n=>[n.id,n]));
    const filter=el('ai-network-filter').value;
    const edges=r.relations.filter(e=>filter==='all'||filter==='geometry'&&e.geometry||filter==='code'&&e.code_relation||filter==='sum'&&e.shared_sums.length||filter==='cross'&&e.cross_language);
    out.append(make('p',edges.length+' von '+r.relations.length+' bereitgestellten Beziehungen angezeigt'+(r.display_truncated?' · Bericht auf 48 Beziehungen begrenzt; Wortsuche verfeinern.':'.')));
    if(!edges.length){
      out.append(make('p',r.focus_nodes===0?'Wort nicht in den ausgewählten gespeicherten Seiten gefunden.':'Keine passende Beziehung im angezeigten Ausschnitt.'));
      if(r.word_filter&&r.focus_nodes>0&&filter==='all')for(const n of r.nodes)out.append(networkWord(n));
      return;
    }
    for(const e of edges){
      const a=nodes.get(e.first),b=nodes.get(e.second);
      if(!a||!b)throw new Error('Unvollständige Netzwerkbeziehung');
      const card=make('article','','ai-candidate network-edge');
      const summary=make('div','','network-tags');
      if(e.geometry)summary.append(make('span',networkLabels[e.geometry.kind]+' · '+e.geometry.length+' gemeinsame Slots','network-tag network-geometry'));
      if(e.code_relation)summary.append(make('span','Code: '+networkLabels[e.code_relation],'network-tag network-numeric'));
      if(e.shared_sums.length)summary.append(make('span','Σ '+e.shared_sums.join(', '),'network-tag network-sum'));
      if(e.cross_language)summary.append(make('span','Sprachübergreifend','network-tag'));
      card.append(summary);
      const pair=make('div','','network-pair');pair.append(networkWord(a,e.geometry?.slots),networkWord(b,e.geometry?.slots));card.append(pair);
      if(e.geometry){
        card.append(make('p',(e.geometry.direction==='same'?'Gleiche':'Entgegengesetzte')+' Leserichtung · '+e.geometry.equal_digit_slots+'/'+e.geometry.length+' übereinstimmende Ziffern in den gemeinsamen Slots. Hervorgehoben sind die gemeinsamen physischen Slots.'));
        const detail=make('details','');detail.append(make('summary','Gemeinsame Slots und Ziffern'),make('p',e.geometry.slots.join(' · ')),make('p',e.geometry.first_digits+' / '+e.geometry.second_digits));card.append(detail);
      }else card.append(make('p','Keine zusammenhängende Überlappung von mindestens drei Slots in diesen Beispielpfaden nachgewiesen.'));
      card.append(dnaControls(a,b));out.append(card);
    }
  }
  el('ai-network-filter').addEventListener('change',()=>displayNetwork());
  el('ai-network-form').addEventListener('submit',async event=>{
    event.preventDefault();if(busy)return;lock(true);
    networkReport=null;el('ai-network-results').replaceChildren();el('ai-network-metrics').replaceChildren();
    text('ai-network-scope','');text('ai-network-json','—');
    status('ai-network-status','Gespeicherte Wortpfade werden verglichen…','info');
    const language=el('ai-network-language').value,word=el('ai-network-word').value.trim();
    const registerForm=document.querySelector('#ai-word-network .word-register');
    if(word){
      registerForm.closest('details').open=true;
      registerForm.querySelector('input').value=word;
      registerForm.requestSubmit();
    }
    const data={languages:language==='all'?['de','grc','he']:[language]};
    if(word)data.word=word;
    try{
      const r=await request('research-word-network',data);
      if(r.kind!=='inpinity-pyramid-word-network'||r.local_only!==true||r.slots!==1000000||
         !Array.isArray(r.nodes)||!Array.isArray(r.relations)||!Array.isArray(r.scopes)||
         ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence','real_payment'].some(k=>r[k]!==false))throw new Error('Ungültiger Netzwerkbericht');
      networkReport=r;
      el('ai-network-metrics').replaceChildren(metric('Wortcode-Knoten',r.examined_nodes),metric('Verglichene Paare',r.compared_pairs),metric('Beziehungen',r.relation_count),metric('Geometrische Beziehungen',Object.entries(r.relation_counts).filter(([k])=>k.startsWith('geometry_')).reduce((n,[,v])=>n+v,0)),metric('Sprachübergreifend',r.relation_counts.cross_language||0));
      text('ai-network-scope',r.scopes.map(s=>(networkLanguages[s.language]||s.language)+': '+s.examined_pages+'/'+s.saved_pages+' Seiten · '+(s.index_progress.complete?'Index vollständig':'Teilindex')).join(' | ')+' · Nur Beispielpfade.');
      text('ai-network-json',JSON.stringify(r,null,2));el('ai-network-filter').value='all';displayNetwork();
      status('ai-network-status','Netzwerk geladen · keine Lernänderung oder Neuberechnung der Genesis-Suche','ok');
    }catch(e){networkReport=null;el('ai-network-results').replaceChildren();status('ai-network-status',e.message+' · lokale Forschungsfreigabe und gespeicherte Indexseiten prüfen','warn');}
    finally{lock(false);}
  });
  const decisionLabels={confirmed_observation:'Beobachtung bestätigt',needs_revision:'Weitere Prüfung erforderlich',rejected:'Zurückgewiesen'};
  function checkResearch(r,action) {
    if(r.kind!=='inpinity-pyramid-archive'||r.action!==action||r.local_only!==true||
       ['learning_mutated','consensus_mutated','reward_reserved','semantic_evidence','real_payment'].some(k=>r[k]!==false))
      throw new Error('Ungültiger Archivbericht');
    return r;
  }
  async function researchDetail(id) {
    const r=checkResearch(await request('research-show',{report_id:id}),'show');
    if(r.report?.report_sha256!==id||!Array.isArray(r.report.questions)||!Array.isArray(r.reviews))throw new Error('Ungültige Berichtsreferenz');
    const out=el('ai-research-questions');
    out.replaceChildren(make('h3','Forschungsfragen · '+r.reviews.length+' / '+r.report.questions.length+' geprüft'),
      make('p','Kontrollsimulationen: '+r.report.controls.trials+' · Testvarianten: '+r.report.controls.family_size+' · korrigiert signifikant: '+r.report.controls.adjusted_at_or_below_005));
    for(const q of r.report.questions){
      const d=make('article','','ai-candidate');
      d.append(make('h3',q.context.target?'Zahlenmuster '+q.context.target:'Methodenprüfung'));
      if(q.context.target){const words=make('div','','research-word-context');d.append(words);await wordContext(q.context.target,words);}
      if(q.evidence.length){d.append(make('h4','Fundstelle in der Pyramide'));for(const m of q.evidence)d.append(pathView(m));}
      d.append(make('p',q.question));
      const s=q.context.statistic;
      if(s)d.append(make('p',(familyLabel[s.family]||s.family)+' · '+(s.source||s.channels?.join('/'))+' · Treffer: '+s.hits+' / '+s.windows+' Fenster · Kontrollmittel: '+(s.control_hit_sum/r.report.controls.trials).toFixed(4)+' · korrigiertes p: '+(s.adjusted_numerator/q.context.p_denominator)),make('p',q.context.corrected_positive_queries===0?'Keine statistisch signifikante Variante nach Korrektur.':'Statistische Ergebnisse separat prüfen.'));
      const details=make('details','');details.append(make('summary','Belege und Referenzen'),make('pre',JSON.stringify({id:q.id,context:q.context,evidence:q.evidence,references:q.references},null,2),'ai-json'));d.append(details);
      const old=r.reviews.find(v=>v.question_id===q.id);
      if(old){d.append(make('strong',decisionLabels[old.decision]||old.decision),make('p',old.note),make('p','Bewertung: '+old.review_sha256));}
      else {
        const form=make('form','','ai-form');
        const label=make('label','Prüfentscheidung');
        const select=make('select','');select.required=true;
        const placeholder=make('option','Bitte auswählen');placeholder.value='';select.append(placeholder);
        for(const [value,name] of Object.entries(decisionLabels)){const o=make('option',name);o.value=value;select.append(o);}
        label.append(select);
        const reason=make('label','Eigene Begründung','ai-wide');const note=make('textarea','');note.required=true;note.maxLength=1000;note.rows=3;reason.append(note);
        const confirmation=make('label','','ai-wide');const check=make('input','');check.type='checkbox';check.required=true;confirmation.append(check,document.createTextNode(' Ich habe den Befund geprüft und bestätige diese unveränderliche Bewertung.'));
        const send=make('button','Bewertung lokal speichern','primary-button ai-wide');send.type='submit';
        form.append(label,reason,confirmation,send);
        form.addEventListener('submit',async e=>{
          e.preventDefault();if(busy||!check.checked||!select.value||!note.value.trim())return;
          if(!window.confirm('Bewertung endgültig lokal speichern?'))return;
          lock(true);send.disabled=true;
          try{
            const saved=checkResearch(await request('research-review',{report_id:id,question_id:q.id,decision:select.value,note:note.value.trim(),confirm:true}),'review');
            if(saved.review?.question_id!==q.id||saved.review?.report_sha256!==id||saved.review?.semantic_admitted!==false||saved.review?.real_payment!==false)throw new Error('Ungültige Bewertungsreferenz');
            await researchList(id);
            status('ai-research-status','Bewertung gespeichert · keine Lernänderung oder Zahlung','ok');
          }catch(err){status('ai-research-status',err.message+' · Archiv neu laden, um den gespeicherten Stand zu prüfen','warn');}
          finally{lock(false);send.disabled=false;}
        });
        const review=make('details','');review.append(make('summary','Forschungsfrage bewerten'),form);d.append(review);
      }
      out.append(d);
    }
  }
  async function researchList(selected) {
    const r=checkResearch(await request('research-status'),'status');
    if(!Array.isArray(r.reports))throw new Error('Ungültige Berichtsliste');
    const out=el('ai-research-reports');out.replaceChildren();
    for(const item of r.reports){
      const d=make('article','','ai-candidate');const open=make('button','Bericht öffnen · '+item.reviewed+' geprüft / '+item.pending+' offen','live-refresh');open.type='button';
      d.append(make('p',item.report_sha256),open);out.append(d);
      open.addEventListener('click',async()=>{if(busy)return;lock(true);el('ai-research-questions').replaceChildren();try{await researchDetail(item.report_sha256);status('ai-research-status','Archivbericht geladen · keine neue Simulation','ok');}catch(e){status('ai-research-status',e.message,'warn');}finally{lock(false);}});
    }
    if(!r.reports.length)out.append(make('p','Noch kein Archivbericht. Lokal pyramid-archive prepare ausführen.'));
    if(selected)await researchDetail(selected);
    else if(r.reports.length===1)await researchDetail(r.reports[0].report_sha256);
  }
  el('ai-research-refresh').addEventListener('click',async()=>{
    if(busy)return;lock(true);el('ai-research-questions').replaceChildren();el('ai-research-reports').replaceChildren();
    try{await researchList();status('ai-research-status','Archiv geladen · keine neue Simulation','ok');}
    catch(e){status('ai-research-status',e.message+' · Explorer mit --enable-research-review starten','warn');}
    finally{lock(false);}
  });
  el('studio-refresh').onclick=refresh;
  el('ai-refresh').addEventListener('click',refresh); refresh();
})();
