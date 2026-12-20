/* Local only. Optional Python memory receives derived features on loopback. */
(() => {
  'use strict';
  const el=id=>document.getElementById(id);
  const original=el('original'), edited=el('edited');
  const ctx=edited.getContext('2d',{willReadFrequently:true,colorSpace:'srgb'});
  const x=el('pixel-x'), y=el('pixel-y');
  let turn=0, generation=0, sourceHash, sourceFormat=null, association=null;
  const message=t=>{el('image-status').textContent=t;};
  const sha=async data=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',data)),
    b=>b.toString(16).padStart(2,'0')).join('');
  function download(blob,name){
    const a=document.createElement('a');
    a.href=URL.createObjectURL(blob);
    a.download=name;
    a.click();
    setTimeout(()=>URL.revokeObjectURL(a.href),30000);
  }
  const tri=window.InpinityTripixel;
  const surface=el('surface'), facets=el('facets');
  let frame, restored, score, raw, zoom=1, renderPending=0;
  const depth=()=>Number(el('depth').value);
  const channelNames=['Rot','Grün','Blau'];
  function preview(){
    if(!frame)return;
    const {w,h}=frame;
    const strength=depth();
    el('depth-value').value=strength+' %';
    surface.width=w;
    surface.height=h;
    const raster=tri.relief(restored,w,h,strength);
    surface.getContext('2d').putImageData(new ImageData(raster,w,h),0,0);
    pixel();
  }
  function magnify(col,row){
    const c=facets.getContext('2d'), {w,h,data}=frame;
    const z=new DataView(data.buffer,data.byteOffset,data.byteLength);
    const height=(i,k)=>z.getInt16(7*i+2*k,true);
    const active=row*w+col;
    el('tri-heights').replaceChildren(...channelNames.map((name,k)=>{
      const badge=document.createElement('span'),value=height(active,k);
      badge.textContent=name+' '+restored[active*4+k]+' · Höhe '+(value>0?'+':'')+value;
      return badge;
    }));
    c.fillStyle='#07101e';c.fillRect(0,0,720,540);
    const unit=680/(zoom+0.3),half=(zoom-1)/2;
    const planar=[[0,0],[0.5,0],[1,0],[1,1],[0,1]];
    const triangles=[[0,1,4],[1,3,4],[1,2,3]];
    function face(points,fill,stroke){
      c.beginPath();for(const [a,b] of points)c.lineTo(a,b);
      c.closePath();c.fillStyle=fill;c.fill();
      c.strokeStyle=stroke;c.lineWidth=zoom===1?2:1;c.stroke();
    }
    for(let dy=-half;dy<=half;dy++)for(let dx=-half;dx<=half;dx++){
      const u=col+dx,v=row+dy;
      if(u<0||u>=w||v<0||v>=h)continue;
      const i=v*w+u;
      const points=planar.map(([a,b])=>[360+unit*((dx+a-0.5)*0.84-(dy+b-0.5)*0.16),
        270+unit*((dy+b-0.5)*0.48+(dx+a-0.5)*0.11)]);
      const lift=unit*0.18*depth()/100;
      const outline=i===active?'#e4f0ff':'#405066';
      const faces=triangles.map((indices,k)=>{
        const value=height(i,k);
        const base=indices.map(index=>points[index]);
        const top=base.map(([a,b])=>[a,b-lift*value/255]);
        const color=[9,12,19];color[k]=restored[i*4+k];
        return {base,top,color,value};
      }).sort((a,b)=>a.value-b.value);
      // The dashed outline marks the undeformed cell, even for transparent pixels.
      for(const {base,top,color} of faces){
        c.globalAlpha=data[i*7+6]/255;
        for(let j=0;j<3;j++){
          const n=(j+1)%3;
          face([base[j],base[n],top[n],top[j]],'rgb('+color.map(a=>Math.round(a*0.48))+')','#101927');
        }
        face(top,'rgb('+color+')',outline);
        c.globalAlpha=1;
      }
      if(i===active){
        c.beginPath();for(const [a,b] of points)c.lineTo(a,b);
        c.closePath();c.setLineDash([6,6]);c.strokeStyle='#ffda8c';c.lineWidth=2;c.stroke();c.setLineDash([]);
      }
    }
  }
  function select(e){
    const canvas=e.currentTarget,rect=canvas.getBoundingClientRect();
    const scale=Math.min(rect.width/frame.w,rect.height/frame.h);
    const col=Math.floor((e.clientX-rect.left-rect.width/2)/scale+frame.w/2);
    const row=Math.floor((e.clientY-rect.top-rect.height/2)/scale+frame.h/2);
    if(col<0||row<0||col>=frame.w||row>=frame.h)return;
    x.value=col+1;y.value=row+1;
    pixel();
  }
  for(const button of el('tri-zoom').querySelectorAll('button')){
    button.onclick=()=>{
      zoom=Number(button.dataset.size);
      for(const b of el('tri-zoom').querySelectorAll('button'))b.setAttribute('aria-pressed',String(b===button));
      pixel();
    };
  }
  el('depth').oninput=()=>{
    cancelAnimationFrame(renderPending);
    renderPending=requestAnimationFrame(preview);
  };
  el('save-tri').onclick=async()=>{
    const button=el('save-tri'),snapshot=frame;
    button.disabled=true;
    try{
      const blob=await tri.pack(snapshot);
      if(snapshot===frame)download(blob,'inpinity.itri');
      else el('tri-status').textContent='Bild geändert. Bitte erneut speichern.';
    }catch{el('tri-status').textContent='Dreiecksdatei konnte nicht gespeichert werden.';}
    finally{button.disabled=false;}
  };
  for(const [id,canvas,name] of [['save-surface',surface,'relief'],['save-facets',facets,'dreiecke']]){
    el(id).onclick=()=>canvas.toBlob(blob=>{
      if(blob)download(blob,'inpinity-'+name+'.png');
      else message('PNG konnte nicht erstellt werden.');
    },'image/png');
  }
  function pixel(){
    if(!x.value||!y.value||!x.validity.valid||!y.validity.valid){
      el('pixel-info').textContent='Wähle eine ganze Zahl innerhalb der Bildfläche.';
      return null;
    }
    const col=+x.value-1,row=+y.value-1;
    const i=4*(row*frame.w+col);
    const [r,g,b,a]=restored.subarray(i,i+4);
    magnify(col,row);
    const digits=[r,g,b].map(n=>String(n).padStart(3,'0')).join('');
    el('pixel-info').textContent='RGB '+[r,g,b].join(' · ')+'   /   Alpha '+a+'   /   Code '+digits;
    return {column:+x.value,row:+y.value,rgba:[r,g,b,a],digits};
  }
  // Examples are private to the current browser origin, never an AI ledger write.
  const key='inpinity.tripixel.examples.v1';
  let vector;
  function examples(){
    const rows=JSON.parse(localStorage.getItem(key)??'[]');
    return vision.validateExamples(rows,[...language.options].map(o=>o.value));
  }
  const vision=window.InpinityVision;
  let analysis,proposed,confirmedId=null;
  const percent=value=>value<1&&value>0.995?'> 99 %':Math.round(100*value)+' %';
  const language=el('shape-language'),labelInput=el('shape-label'),noteInput=el('shape-explanation');
  const languages=()=>[...language.options].map(o=>o.value);
  for(const opt of el('coach-language').options){language.append(opt.cloneNode(true));el('region-language').append(opt.cloneNode(true));el('generate-language').append(opt.cloneNode(true));}
  // Only the opt-in loopback service receives descriptors. Never send image bytes.
  const panel=el('visual-panel'), decision=el('visual-decision'), answer=el('visual-answer');
  const vmNote=el('visual-note'), vmWord=el('visual-word'), vmLang=el('visual-language');
  for(const opt of language.options)vmLang.append(opt.cloneNode(true));
  let episode=null, epoch=0;
  const verdicts={yes:'Stimmt',partial:'Teilweise',no:'Stimmt nicht',correct:'Eigene Zuordnung'};
  const reasons={template:'Geometrische Vorlage',shape:'Formvergleich',color:'Nur Farbähnlichkeit',
    recall:'Deine Zuordnung',unknown:'Wie würdest du das Motiv nennen?',
    partial:'Was fehlt für eine genauere Beschreibung?',no:'Welche Bezeichnung passt besser?',
    ambiguous:'Mehrere ähnliche Beispiele'};
  function clearEpisode(){
    epoch++;
    el("visual-read").disabled=false;
    episode=null;
    decision.hidden=true;
    vmWord.value=vmNote.value='';
    el('visual-history').replaceChildren();
    answer.textContent='Aktuelles Bild zum Vergleich einlesen.';
  }
  async function remember(query=null,correction=null){
    if(!frame||!vector)return;
    const token=++epoch,current=frame,features=Array.from(vector),study=analysis;
    decision.hidden=true;
    el('visual-read').disabled=true;
    answer.textContent='Vergleiche lokale Beispiele …';
    try{
      const api=await window.visualService;
      if(!api||epoch!==token)return;
      panel.hidden=false;
      if(!query){
        if(!features.some((v,i)=>i%4===3&&v)){
          answer.textContent='Keine sichtbare Farbe für einen Vergleich.';return;
        }
        const id=tri.hex(await tri.root(current));
        if(epoch!==token)return;
        query={op:'observe',id,mask:study.mask||null,vector:features,
          template:study.shape?.state==='similar'?study.shape.best.word:null};
      }
      const result=await api(query);
      if(epoch!==token)return;
      if(result.error||result.kind!=='visual-memory-v1')throw Error(result.error);
      const {images,steps,accepted,pending}=result.stats;
      el('visual-stats').textContent=images+' Bilder · '+accepted+' bestätigt · '+pending+' ungeprüft · '+steps+' Rückmeldungen';
      if(query.op==='forget'){
        clearEpisode();
        answer.textContent='Aus dem Python-Bildgedächtnis entfernt.';
        return;
      }
      episode=result;
      const s=result.suggestion;
      answer.textContent=[reasons[s.reason],s.word?s.word+' ('+s.language+')':s.alternatives?.join(' oder '),
        s.score!==undefined?percent(s.score)+' Ähnlichkeit':''].filter(Boolean).join(' · ');
      el('visual-votes').hidden=!s.word;
      vmNote.value=result.history[0]?.note||'';
      vmWord.value='';
      vmLang.value=s.language||language.value;
      el('visual-history').replaceChildren(...result.history.map(h=>{
        const item=document.createElement('li');
        item.textContent=verdicts[h.verdict]+' · '+h.word+' ('+h.language+')'+(h.note?' — '+h.note:'');
        return item;
      }));
      decision.hidden=false;
      if(correction)return review("correct",...correction);
    }catch(error){
      if(epoch===token)answer.textContent=error.message==='stale'?
        'Der Lernstand hat sich geändert. Bitte erneut vergleichen.':'Bildgedächtnis nicht aktualisiert. Bitte Eingabe und lokalen Server prüfen.';
    }finally{
      if(epoch===token)el('visual-read').disabled=false;
    }
  }
  function review(verdict,word='',lang=episode?.suggestion.language,note=vmNote.value.trim()){
    if(!episode||decision.hidden)return;
    return remember({op:'review',id:episode.id,revision:episode.revision,confirm:true,verdict,word,language:lang,note});
  }
  el('visual-read').onclick=()=>remember();
  for(const b of el('visual-votes').querySelectorAll('button')){
    b.onclick=()=>review(b.dataset.vote);
  }
  el('visual-save').onclick=()=>{
    if(!vmWord.value.trim()){vmWord.focus();return;}
    review('correct',vmWord.value.trim(),vmLang.value);
  };
  el('visual-forget').onclick=()=>{
    if(episode&&confirm('Dieses Bild samt Rückmeldungen aus dem Python-Speicher löschen? Browser-Beispiele bleiben erhalten.'))
      remember({op:'forget',id:episode.id,revision:episode.revision,confirm:true});
  };
  window.visualService.then(api=>{panel.hidden=!api;});
  function maskCanvas(canvas,mask,ink){
    const c=canvas.getContext('2d');
    c.fillStyle='#07101e';c.fillRect(0,0,320,320);
    c.fillStyle=ink;
    for(let i=0;i<1024;i++)if(mask[i]==='1')c.fillRect((i%32)*9+16,Math.floor(i/32)*9+16,9,9);
  }
  function constructionPanel(item,index,rows,generator=false){
    const panel=document.createElement('details');panel.className='construction-panel';
    const title=document.createElement('summary');title.textContent=generator?'Generierungsparameter':'Aus Erinnerung nachkonstruieren';
    const controls=document.createElement('div');controls.className='ai-form';
    const field=(name,choices)=>{
      const label=document.createElement('label');label.textContent=name;
      const select=document.createElement('select');
      for(const [value,text] of choices){const option=document.createElement('option');option.value=value;option.textContent=text;select.append(option);}
      label.append(select);controls.append(label);return select;
    };
    const peers=rows.filter(r=>r.id!==item.id&&r.word.normalize('NFC')===item.word.normalize('NFC')&&r.language===item.language&&vision.valid(r.mask));
    const mode=field('Modell',[
      ...(item.model?[['colour','Farb-Dreiecke']]:[]),
      ...(vision.valid(item.mask)?[['silhouette','Silhouette']]:[]),
      ...(vision.valid(item.mask)&&peers.length?[['blend','Zwischenform aus zwei Beispielen']]:[])
    ]);
    const rotation=field('Drehung',[[0,'0°'],[90,'90°'],[180,'180°'],[270,'270°']]);
    const stretch=field('Formvariation',[[100,'Originalverhältnis'],[75,'Schmaler'],[125,'Breiter'],[150,'Deutlich breiter']]);
    const scale=field('Größe',[[8,'8 Pixel je Zelle'],[4,'4 Pixel je Zelle'],[16,'16 Pixel je Zelle']]);
    const peer=field('Zweites bestätigtes Beispiel',peers.map((r,i)=>[r.id,(i+1)+' · '+(r.note||r.word)+' · '+r.id.slice(0,8)]));
    const weight=field('Anteil des zweiten Beispiels',[[25,'25 %'],[50,'50 %'],[75,'75 %']]);
    const mirror=field('Spiegelung',[[0,'Keine'],[1,'Links und rechts tauschen']]);
    const canvas=document.createElement('canvas');canvas.hidden=true;
    canvas.setAttribute('aria-label','Rekonstruktion aus bestätigtem Bildgedächtnis');
    const status=document.createElement('p');status.className='live-note';
    const actions=document.createElement('div');actions.className='actions';
    const button=text=>{const b=document.createElement('button');b.type='button';b.className='live-refresh';b.textContent=text;actions.append(b);return b;};
    const draw=button(generator?'Bild generieren':'Form konstruieren'),png=button('Konstruktion als PNG'),svg=button('Dreiecksnetz als SVG');
    png.disabled=svg.disabled=true;let result=null;
    const review=document.createElement('p');review.className='render-review';review.setAttribute('role','status');
    const reset=()=>{review.textContent='';result=null;canvas.hidden=true;png.disabled=svg.disabled=true;peer.parentElement.hidden=weight.parentElement.hidden=mode.value!=='blend';status.textContent='Neue Parameter: bitte konstruieren.';};
    for(const input of [mode,rotation,stretch,scale,peer,weight,mirror])input.onchange=reset;
    reset();
    draw.onclick=()=>{
      reset();
      try{
        let mixed=null,source=item;
        if(mode.value==='blend'){
          const other=peers.find(r=>r.id===peer.value);
          if(!other)throw Error('Zweites Beispiel auswählen');
          mixed=vision.blendMasks(item.mask,other.mask,Number(weight.value));
          source={mask:mixed.mask};
        }
        result=vision.construct(source,{mode:mixed?'silhouette':mode.value,rotation:Number(rotation.value),stretch:Number(stretch.value),scale:Number(scale.value),mirror:mirror.value==='1'});
        if(!canvas.isConnected)panel.insertBefore(canvas,status);
        canvas.width=result.width;canvas.height=result.height;
        canvas.getContext('2d').putImageData(new ImageData(result.rgba,result.width,result.height),0,0);
        canvas.hidden=false;png.disabled=svg.disabled=false;
        status.textContent=result.width+' × '+result.height+' Pixel · '+result.occupied+' belegte Zellen · '+result.triangles+' Dreiecke · '+(mixed?'Zwischenform · Überdeckung A '+percent(mixed.overlapA)+' / B '+percent(mixed.overlapB)+' · Ausrichtung B '+mixed.alignment+'° · Löcher '+mixed.geometry.holes:'aus gespeichertem Modell')+'. Keine neue Lektion.';
        if(generator){
          const check=vision.reviewRender(result,rows.filter(r=>r.language===item.language));
          const describe=r=>'„'+r.word+'“ ('+percent(r.score)+' Überdeckung)';
          const reasons={small:'Motiv zu klein',flat:'kein Kontrast',multiple:'mehrere Motive',border:'Motiv am Rand'};
          review.textContent='Formvergleich mit Bildgedächtnis · '+(
            check.state==='similar'?'Ähnlich zu '+describe(check.best):
            check.state==='ambiguous'?'Mehrdeutig zwischen '+describe(check.best)+' und '+describe(check.other):
            check.state==='unknown'?'Keine ausreichend ähnliche Kontur.':
            'Keine eindeutige Kontur – '+(reasons[check.reason]||'nicht auswertbar')+'.');
        }
      }catch(error){status.textContent=error.message||'Konstruktion fehlgeschlagen.';}
    };
    png.onclick=()=>{if(result)canvas.toBlob(blob=>{if(blob)download(blob,'inpinity-konstruktion-'+(index+1)+'.png');});};
    svg.onclick=()=>{if(result)download(new Blob([result.svg],{type:'image/svg+xml'}),'inpinity-konstruktion-'+(index+1)+'.svg');};
    // Keep the existing gallery lazy: the generated canvas is only added
    // after the operator opens this individual construction panel.
    panel.append(title,controls,status,actions);
    if(generator)panel.append(review);
    panel.addEventListener('toggle',()=>{if(panel.open&&!canvas.isConnected)panel.insertBefore(canvas,status);});
    return panel;
  }
  function viewPanel(item){
    const panel=document.createElement('details');panel.className='construction-panel perspective-assignment';
    const title=document.createElement('summary');title.textContent='Objektansicht zuordnen';
    const name=document.createElement('input');name.maxLength=48;name.placeholder='z. B. Zitrone-01';name.value=item.view?.object||'';
    const label=document.createElement('label');label.textContent='Gemeinsame Objektkennung';label.append(name);
    const dir=document.createElement('select');
    for(const [value,text] of [['front','Vorderansicht'],['side','Seitenansicht (Tiefe nach rechts)'],['top','Draufsicht (Tiefe nach unten)']]){
      const option=document.createElement('option');option.value=value;option.textContent=text;dir.append(option);
    }
    dir.value=item.view?.direction||'front';
    const dlabel=document.createElement('label');dlabel.textContent='Blickrichtung';dlabel.append(dir);
    const status=document.createElement('p');status.className='live-note';
    status.textContent=item.view?'Zugeordnet: '+item.view.object+' · '+dir.options[dir.selectedIndex].text:'Noch nicht räumlich zugeordnet.';
    const button=(text,remove=false)=>{
      const b=document.createElement('button');b.type='button';b.className='live-refresh';b.textContent=text;
      b.onclick=()=>{
        try{
          const snapshot=localStorage.getItem(key),rows=examples(),current=rows.find(r=>r.id===item.id);
          if(JSON.stringify(current)!==JSON.stringify(item))throw Error('Beispiel geändert. Bitte neu öffnen.');
          const result=vision.assignView(rows,item.id,remove?null:{object:name.value.trim(),direction:dir.value},languages());
          if(!result.changed){status.textContent='Zuordnung unverändert.';return;}
          if(!window.confirm(remove?'Räumliche Zuordnung lösen?':'Diese Ansicht ausdrücklich demselben Objekt zuordnen? Nur ausgerichtete orthogonale Ansichten verwenden.'))return;
          if(snapshot!==localStorage.getItem(key))throw Error('Bildwissen wurde geändert');
          localStorage.setItem(key,JSON.stringify(result.rows));recall();el('coach-shapes').open=true;
        }catch(error){status.textContent=error.message||'Zuordnung fehlgeschlagen.';}
      };return b;
    };
    panel.append(title,label,dlabel,status,button('Ansicht bestätigen'),button('Ansicht lösen',true));
    return panel;
  }
  function hullPanel(groups){
    const section=document.createElement('div');section.className='perspective-hulls';
    const title=document.createElement('h4');title.textContent='Perspective DNA · Objektgruppen';section.append(title);
    for(const g of groups){
      const box=document.createElement('details');box.className='construction-panel perspective-group';
      const head=document.createElement('summary');head.textContent=g.object+' · '+Object.values(g.views).filter(v=>v.length===1).length+'/3 Ansichten';
      const status=document.createElement('p');status.className='live-note';
      status.textContent=g.ambiguous?'Mehrfach belegte Ansicht: Zuordnung prüfen.':g.ready?'Drei Ansichten bereit. Annahme: gleich ausgerichtete orthogonale Silhouetten im gemeinsamen normierten Würfel.':'Vorder-, Seiten- und Draufsicht erforderlich.';
      const build=document.createElement('button');build.type='button';build.className='live-refresh';build.textContent='3D-Hülle konstruieren';build.disabled=!g.ready;
      const save=document.createElement('button');save.type='button';save.className='live-refresh';save.textContent='OBJ-Dreiecksnetz exportieren';save.disabled=true;
      const projections=document.createElement('div');projections.className='shape-gallery';let result=null;
      build.onclick=()=>{
        result=null;save.disabled=true;projections.replaceChildren();
        try{
          result=vision.visualHull(g);
          for(const p of result.comparisons){
            const tile=document.createElement('div'),c=document.createElement('canvas'),caption=document.createElement('p');
            c.width=c.height=320;maskCanvas(c,p.mask,'#75deeb');
            caption.textContent=({front:'Vorne',side:'Seite',top:'Oben'})[p.direction]+' · '+percent(p.coverage)+' der Eingabe abgedeckt';
            tile.append(c,caption);projections.append(tile);
          }
          status.textContent=result.occupied+' / 4096 Volumenzellen · '+result.vertexCount+' Eckpunkte · '+result.triangleCount+' Dreiecke · normierte Hülle, keine gemessene Tiefe. Keine neue Lektion.';
          save.disabled=false;
        }catch(error){status.textContent=error.message;}
      };
      save.onclick=()=>{if(result)download(new Blob([result.obj],{type:'text/plain'}),'inpinity-objekt-huelle.obj');};
      box.append(head,status,build,save,projections);section.append(box);
    }
    return section;
  }
  let ipVersion=0;
  async function illustrate(word,language,local){
    const version=++ipVersion, panel=el('inpimage'), tools=el('ip-tools'), info=el('ip-info');
    const source=el('ip-model'),style=el('ip-style'),color=el('ip-color'),light=el('ip-light');
    const text=el('ip-text'),canvas=el('ip-canvas');
    panel.hidden=false;tools.hidden=true;text.replaceChildren();
    info.textContent='Suche bestätigte Motive und Lektüren …';
    const [visual,reading]=await Promise.all([window.visualService,window.readingService]);
    const [memory,material]=await Promise.allSettled([
      visual?.({op:'motif',word,language}), reading?.({word,language})]);
    if(version!==ipVersion)return;
    const rows=[...local];
    for(const entry of memory.value?.models||[]){
      const old=rows.find(r=>r.id===entry.id);
      if(old)old.note=entry.note;
      else rows.push(entry);
    }
    const passages=material.value?.books||[],options=material.value?.options||[];
    const lines=[...passages.map(p=>[p.source+' · '+p.location,p.text]),...options.map(o=>[o.origin.source,o.text])];
    for(const [title,body] of lines){
      const d=document.createElement('details'),s=document.createElement('summary'),p=document.createElement('p');
      s.textContent=title;p.textContent=body;d.append(s,p);text.append(d);
    }
    if(memory.status==='rejected'||material.status==='rejected')text.append('Eine lokale Quelle war nicht erreichbar.');
    if(!rows.length){
      info.textContent='Kein bestätigtes Motiv. Lektüren allein legen die Form nicht fest.';
      return;
    }
    tools.hidden=false;
    source.replaceChildren(...rows.map((r,i)=>new Option((i+1)+' · '+(r.note||word).slice(0,42)+' · '+(r.model?'Farbmodell':r.mask?'Kontur':'Farbfelder'),i)));
    function render(){
      const entry=rows[Number(source.value)];
      window.InpImage.draw(canvas,entry,style.value,Number(light.value),color.value);
    }
    source.onchange=()=>{
      const note=rows[Number(source.value)].note||'';
      const personal=window.InpImage.hints(note),suggest=window.InpImage.hints(lines.map(x=>x[1]).join(' '));
      color.value=personal.color||suggest.color;
      style.value=personal.style==='Relief'?suggest.style:personal.style;
      info.textContent='Vorschlag für „'+word+'“ · '+style.value+' · '+(color.value||'Bildfarben')+
        ' · '+lines.length+' Textstellen. Farb- und Stilwörter aus Notiz und Texten sind Hinweise. Keine neue Lektion.';
      render();
    };
    source.onchange();
    style.onchange=color.onchange=light.onchange=render;
    el('ip-save').onclick=()=>canvas.toBlob(blob=>{if(blob)download(blob,'inpimage.png');});
  }
  let generatorSnapshot;
  function resetGenerator(message='Motiv eingeben und Bildwissen abrufen.'){
    ipVersion++;el('inpimage').hidden=true;
    el('generate-sources').hidden=true;
    el('generate-source').replaceChildren();
    el('generate-result').replaceChildren();
    el('generate-status').textContent=message;
  }
  function refreshGenerator(force=false){
    try{
      const snapshot=localStorage.getItem(key);
      if(!force&&snapshot===generatorSnapshot)return;
      generatorSnapshot=snapshot;
      resetGenerator('Bildwissen aktualisiert. Motiv eingeben und abrufen.');
      const rows=examples().filter(r=>r.language===el('generate-language').value&&(r.model||vision.valid(r.mask)));
      const names=[...new Set(rows.map(r=>r.word.normalize('NFC')))].sort((a,b)=>a.localeCompare(b));
      const list=el('generate-known');
      list.replaceChildren(...names.map(word=>{
        const option=document.createElement('option');option.value=word;return option;
      }));
      el('generate-inventory').textContent=names.length+' konstruierbare Motive · '+rows.length+' bestätigte Bildbeispiele in dieser Sprache.';
    }catch{
      resetGenerator('Lokales Bildgedächtnis konnte nicht gelesen werden.');
      el('generate-known').replaceChildren();el('generate-inventory').textContent='';
    }
  }
  el('generate-language').onchange=()=>refreshGenerator(true);
  el('generate-word').oninput=()=>resetGenerator();
  el('generate-form').onsubmit=e=>{
    e.preventDefault();
    resetGenerator();
    try{
      const rows=examples(),word=el('generate-word').value,lang=el('generate-language').value;
      const matches=vision.generationSources(rows,lang,word,languages());
      illustrate(word.trim().normalize('NFC'),lang,matches).catch(()=>{el('ip-info').textContent='Illustration konnte nicht erstellt werden.';});
      if(!matches.length){
        el('generate-status').textContent='Kein bestätigtes Bildmodell im Browser für die geometrische Rekonstruktion.';
        return;
      }
      const source=el('generate-source');
      source.replaceChildren(...matches.map((item,i)=>{
        const option=document.createElement('option');option.value=item.id;
        option.textContent=(i+1)+' · '+(item.note||item.word)+' · '+(item.model?'Farbmodell':'Silhouette')+' · '+item.id.slice(0,8);
        return option;
      }));
      el('generate-sources').hidden=false;
      el('generate-status').textContent=matches.length+' bestätigte Vorbilder für „'+word.trim()+'“. Wähle die Konstruktion und generiere dein Bild.';
      const show=()=>{
        // Re-read storage at selection time and refuse outdated source lists.
        if(localStorage.getItem(key)!==generatorSnapshot){refreshGenerator(true);return;}
        const item=matches.find(r=>r.id===source.value);
        if(!item){resetGenerator('Vorbild nicht mehr verfügbar.');return;}
        const panel=constructionPanel(item,matches.indexOf(item),rows,true);
        panel.open=true;
        el('generate-result').replaceChildren(panel);
      };
      source.onchange=show;show();
    }catch(error){resetGenerator(error.message||'Motivabfrage fehlgeschlagen.');}
  };
  function recall(){
    refreshGenerator();
    const out=el('coach-shapes');
    out.replaceChildren();
    out.hidden=true;
    const word=el('coach-word').value.trim().normalize('NFC');
    const lang=el('coach-language').value;
    if(!word)return;
    let matches,rows;
    try{
      rows=examples();
      matches=rows.filter(r=>r.language===lang&&r.word.normalize('NFC')===word);
    }catch{return;}
    if(!matches.length)return;
    out.hidden=false;
    const summary=document.createElement('summary');
    summary.textContent='Meine bestätigten Bildbeispiele für „'+word+'“ · '+matches.length;
    const note=document.createElement('p');
    note.textContent='Diese Zuordnung gilt für das Wort. Welche Bedeutung im Satz passt, ist gesondert zu prüfen.';
    note.className='live-note';
    const wrap=document.createElement('div');
    wrap.className='shape-gallery';
    matches.forEach((item,index)=>{
      const box=document.createElement('div');
      const canvas=document.createElement('canvas');
      canvas.width=canvas.height=320;
      canvas.setAttribute('aria-label',word+' · Beispiel '+(index+1));
      if(vision.valid(item.mask))maskCanvas(canvas,vision.reconstruct(item.mask,5).mask,'#75deeb');
      const save=document.createElement('button');
      save.type='button';save.className='live-refresh';save.textContent='Silhouette als PNG';
      save.onclick=()=>canvas.toBlob(blob=>{if(blob)download(blob,'silhouette-'+(index+1)+'.png');});
      const remove=document.createElement('button');
      remove.type='button';remove.className='live-refresh';remove.textContent='Beispiel entfernen';
      remove.onclick=()=>{
        if(!window.confirm('Nur dieses Bildbeispiel entfernen?'))return;
        try{
          const rows=examples().filter(r=>r.id!==item.id||r.word!==item.word||r.language!==item.language);
          localStorage.setItem(key,JSON.stringify(rows));
          if(item.id===confirmedId)el('unlink').click();
          else if(vector)suggest();
          recall();
          el('coach-shapes').open=true;
        }catch{note.textContent='Beispiel konnte nicht entfernt werden.';}
      };
      const detail=document.createElement('p');
      detail.textContent=(item.note?item.note+' · ':'')+item.reviews+' bestätigte Zuordnungsstände'+
        (item.region?' · Ausschnitt '+item.region.width+' × '+item.region.height+' bei '+item.region.x+', '+item.region.y+' · Eltern-Root '+item.region.parentRoot.slice(0,12)+'…':'');
      if(vision.valid(item.mask))box.append(canvas,save);
      box.append(detail,remove);
      if(item.model||vision.valid(item.mask))box.append(constructionPanel(item,index,rows));
      if(vision.valid(item.mask))box.append(viewPanel(item));
      if(item.glyphs?.length){
        const glyph=document.createElement('p');
        glyph.textContent='Bestätigte Schrift: '+item.glyphs.map(g=>g.letter).join('');
        box.append(glyph);
      }
      const related=vision.relatedExamples(rows,item.id,languages());
      if(related.length){
        const title=document.createElement('p');
        title.textContent='Bestätigte Bildbeziehungen · '+related.length;
        box.append(title);
        for(const other of related.slice(0,8)){
          const label={shared_parent_raster:'Region desselben Bildes',recorded_crop:'Ausschnitt',recorded_parent:'Gesamtbild'}[other.relation];
          const link=document.createElement('button');
          link.type='button';link.className='live-refresh';
          link.textContent=label+': '+other.word+' ('+other.language+')';
          link.onclick=()=>document.dispatchEvent(new CustomEvent('studio-shape',{detail:{word:other.word,language:other.language}}));
          box.append(link);
        }
        if(related.length>8){
          const more=document.createElement('p');more.textContent='Weitere '+(related.length-8)+' Beziehungen im exportierbaren Bildwissen.';box.append(more);
        }
      }
      wrap.append(box);
    });
    out.append(summary,note,wrap);
    const groups=vision.perspectiveGroups(rows,word,lang,languages());
    if(groups.length)out.append(hullPanel(groups));
  }
  el('coach-word').addEventListener('input',recall);
  el('coach-language').addEventListener('change',recall);
  document.addEventListener('studio-recall',recall);
  window.addEventListener('storage',e=>{
    if(e.key===key||e.key===null){recall();if(vector)suggest();}
  });
  recall();
  function reconstruct(){
    const depth=Number(el('shape-depth').value);
    const result=vision.reconstruct(analysis.mask,depth);
    el('shape-level').value=depth+' / 5';
    maskCanvas(el('shape-rebuilt'),result.mask,'#efbe71');
    el('shape-score').textContent=result.regions+' Teilflächen · '+percent(result.score)+' Überdeckung mit der 32 × 32-Silhouette';
  }
  el('shape-depth').oninput=reconstruct;
  function see(){
    analysis=vision.analyze(restored,frame.w,frame.h);
    const ok=analysis.state==='ok';
    el('shape-study').hidden=!ok;
    if(!ok){
      el('shape-note').textContent={
        border:'Der Rand ist unruhig oder das Motiv angeschnitten. Versuche ein Bild mit freiem Rand.',
        flat:'Die Fläche unterscheidet sich kaum vom Hintergrund. Wo verläuft die Kontur?',
        small:'Die Fläche ist zu klein für einen zuverlässigen Formvergleich. Wähle einen größeren Ausschnitt.',
        multiple:'Ich sehe mehrere getrennte Flächen. Welches Motiv soll ich untersuchen?'
      }[analysis.state];
      return;
    }
    const {shape,symX,symY,fill}=analysis;
    el('shape-note').textContent=shape.state==='similar'?
      'Die Fläche ähnelt der Vorlage „'+shape.best.word+'“ · '+percent(shape.best.score)+' Überdeckung.':
      'Ich sehe eine zusammenhängende Fläche. Keine eindeutige Übereinstimmung mit den Formvorlagen.';
    el('shape-details').textContent='Füllung im Rahmen · '+percent(fill)+'   /   Spiegelsymmetrie links und rechts · '+
      percent(symX)+'   /   oben und unten · '+percent(symY);
    const g=analysis.geometry;
    el('shape-measures').textContent='32 × 32-Raster: Fläche '+g.area+' / 1024 · Randlänge '+g.perimeter+
      ' Rasterkanten · Löcher '+g.holes+' · Komponenten '+g.components+
      ' · Seitenverhältnis '+g.aspect.toFixed(2)+' · Schwerpunkt ('+
      g.centroid.map(v=>v.toFixed(1)).join(', ')+') · Raster-Rundheit '+g.circularity.toFixed(3);
    maskCanvas(el('shape-mask'),analysis.mask,'#75deeb');
    reconstruct();
  }
  let region=null,regionText=null,regionConfirmed=null,regionReading=null;
  function clearRegion(){
    region=null;regionText=null;regionConfirmed=null;regionReading=null;
    el('layer-results').hidden=true;el('region-result').hidden=true;
    el('region-text-use').hidden=true;el('region-coach').hidden=true;
    el('text-overlay').hidden=true;el('text-candidates').replaceChildren();el('text-scan-status').textContent='';
  }
  function inspectLayers(){
    if(!frame)return;
    try{
      const result=vision.layers(restored,frame.w,frame.h);
      const s=vision.structure(restored,frame.w,frame.h);
      el('internal-structure').textContent='TRP1-Nachbarvergleich · mittlere Kanalunterschiede (0–255): '+s.directions.map((d,i)=>d+' '+s.means[i]).join(' · ');
      for(const [id,data] of [['layer-colours',result.map],['layer-edges',result.edgeMap]]){
        const canvas=el(id);canvas.width=result.width;canvas.height=result.height;
        canvas.getContext('2d').putImageData(new ImageData(data,result.width,result.height),0,0);
      }
      el('layer-status').textContent=result.totalRegions+' Farbkomponenten · '+result.edges+
        ' Kantenpunkte im '+result.width+' × '+result.height+'-Analyseraster; bis zu 24 Regionen angezeigt.';
      const buttons=el('layer-choices');buttons.replaceChildren();
      const mesh=el('layer-polygons');
      mesh.width=result.width;mesh.height=result.height;
      const mc=mesh.getContext('2d');
      let selected=-1;
      function drawMesh(active=-1){
        mc.putImageData(new ImageData(result.map,result.width,result.height),0,0);
        result.regions.forEach((r,i)=>{
          const g=r.geometry;
          if(active>=0&&i!==active)return;
          mc.strokeStyle=i===active?'#ffffff':'#75deeb';mc.lineWidth=.8;
          if(el('layer-mesh-mode').value==='raster'){
            if(i===active&&g.rasterMesh.rectangles.length<=2048){
              for(const {x,y,width,height} of g.rasterMesh.rectangles){
                mc.strokeRect(x,y,width,height);
                mc.beginPath();mc.moveTo(x,y);mc.lineTo(x+width,y+height);mc.stroke();
              }
            }
          }else{
            for(const face of g.triangles){
              mc.beginPath();
              face.forEach((j,k)=>{const [x,y]=g.hull[j];if(k)mc.lineTo(x,y);else mc.moveTo(x,y);});
              mc.closePath();mc.stroke();
            }
          }
          mc.fillStyle='#07101e';mc.fillRect(g.centroid[0]-6,g.centroid[1]-6,15,12);
          mc.fillStyle='#ffffff';mc.font='10px sans-serif';mc.fillText(String(i+1),g.centroid[0]-4,g.centroid[1]+3);
        });
      }
      drawMesh();
      el('layer-mesh-mode').onchange=()=>{
        if(!frame||el('layer-results').hidden)return;
        drawMesh(selected);
      };
      el('layer-polygon-detail').textContent='Wähle eine nummerierte Teilfläche für Flächenmaß, Randlänge, Eckwinkel und Dreiecke.';
      for(const [i,r] of result.regions.entries()){
        const button=document.createElement('button');button.type='button';button.className='live-refresh';
        button.textContent=(i+1)+' · '+r.name+' · '+r.cells+' Zellen';
        button.onclick=()=>{
          selected=i;drawMesh(i);
          const g=r.geometry;
          el('layer-polygon-detail').textContent=(i+1)+' · '+r.name+' · Fläche '+g.area+' Rasterzellen · Rand '+g.perimeter+' Rasterkanten · '+g.hull.length+' Hüllenecken · '+g.triangles.length+' Hüllendreiecke · Hüllenfüllung '+percent(g.coverage)+' · Eckwinkel '+g.angles.slice(0,12).join('°, ')+'°'+(g.angles.length>12?' …':'')+' · Raster-Netz '+g.rasterMesh.triangleCount+' Dreiecke · '+g.rasterMesh.area+' belegte Zellen'+(g.rasterMesh.rectangles.length>2048?' · zu dicht für Drahtgitteransicht':'');
          const b=r.box,pad=Math.ceil(Math.max(b.width,b.height)*.04);
          const x=Math.max(0,b.x-pad),y=Math.max(0,b.y-pad);
          setRegion({x,y,width:Math.min(frame.w,b.x+b.width+pad)-x,height:Math.min(frame.h,b.y+b.height+pad)-y});
        };
        buttons.append(button);
      }
      el('layer-results').hidden=false;
      for(const [id,value] of [['region-x',0],['region-y',0],['region-w',frame.w],['region-h',frame.h]])el(id).value=value;
      el('region-result').hidden=true;region=null;
    }catch{message('Innere Bildstrukturen konnten nicht ausgewertet werden.');}
  }
  function setRegion(box){
    region=null;regionConfirmed=null;regionText=null;regionReading=null;
    el('region-result').hidden=true;el('region-coach').hidden=true;el('region-text-use').hidden=true;
    try{
      const part=vision.crop(restored,frame.w,frame.h,box);
      const shape=vision.analyze(part.rgba,part.width,part.height);
      const features=tri.features(part.rgba,part.width,part.height);
      const structure=vision.structure(part.rgba,part.width,part.height);
      region={...part,box,shape,features,structure,parent:frame};
      el('region-structure').textContent='Innere Dreieckshöhen-Differenzen / 2 · '+structure.directions.map((d,i)=>d+' '+structure.means[i]).join(' · ');
      for(const [id,value] of [['region-x',box.x],['region-y',box.y],['region-w',box.width],['region-h',box.height]])el(id).value=value;
      const canvas=el('region-canvas');canvas.width=part.width;canvas.height=part.height;
      canvas.getContext('2d').putImageData(new ImageData(part.rgba,part.width,part.height),0,0);
      el('region-info').textContent=part.width+' × '+part.height+' Originalpixel · Konturstatus '+shape.state+
        (shape.geometry?' · Fläche '+shape.geometry.area+' Rasterzellen · Löcher '+shape.geometry.holes:'');
      el('region-text').textContent='';el('region-word').value='';el('region-note').value='';el('region-learning').textContent='';
      el('region-language').value=language.value;
      el('region-glyph-learn').checked=false;
      const list=el('region-alternatives');list.replaceChildren();
      try{
        const rows=examples();
        const matches=el('region-structure-matches');matches.replaceChildren();
        for(const match of vision.structureMatches(structure.signature,rows)){
          const button=document.createElement('button');button.type='button';button.className='live-refresh';
          button.textContent='Strukturvergleich: '+match.word+' ('+match.language+') · Abstand '+match.distance+' / 255'+(match.note?' · '+match.note:'');
          button.onclick=()=>{el('region-word').value=match.word;el('region-language').value=match.language;};
          matches.append(button);
        }
        for(const c of vision.alternatives(shape.mask,rows,tri.classify(features,rows))){
          const button=document.createElement('button');button.type='button';button.className='live-refresh';
          button.textContent=c.word+' ('+c.language+') · '+(c.kind==='colour'?'Farbvergleich':percent(c.score)+' Konturüberdeckung');
          button.onclick=()=>{el('region-word').value=c.word;el('region-language').value=c.language;};
          list.append(button);
        }
      }catch{el('region-learning').textContent='Bildgedächtnis nicht lesbar.';}
      el('region-result').hidden=false;
    }catch{el('layer-status').textContent='Ausschnitt ungültig. Bitte Koordinaten innerhalb des Bildes wählen.';}
  }
  el('scan-layers').onclick=inspectLayers;
  el('scan-text').onclick=()=>{
    if(!frame)return;
    const canvas=el('text-overlay'),buttons=el('text-candidates');
    buttons.replaceChildren();canvas.hidden=true;
    try{
      const r=vision.textRegions(restored,frame.w,frame.h,examples());
      canvas.width=r.width;canvas.height=r.height;
      const c=canvas.getContext('2d');
      c.putImageData(new ImageData(r.preview,r.width,r.height),0,0);
      c.lineWidth=2;c.strokeStyle='#00e8ff';c.font='12px sans-serif';c.fillStyle='#00e8ff';
      for(const [i,t] of r.candidates.entries()){
        const b=t.box,x=b.x*r.width/frame.w,y=b.y*r.height/frame.h;
        c.strokeRect(x,y,b.width*r.width/frame.w,b.height*r.height/frame.h);
        c.fillText(String(i+1),x+2,Math.max(12,y-2));
        const button=document.createElement('button');button.type='button';button.className='live-refresh';
        button.textContent=(i+1)+' · '+(t.text||'Schriftähnliche Region')+' · '+t.components+' Komponenten';
        button.onclick=()=>{setRegion(b);el('region-polarity').value=t.polarity;if(region)el('region-read').click();};
        buttons.append(button);
      }
      canvas.hidden=false;
      el('text-scan-status').textContent=r.candidates.length+' mögliche horizontale Schriftregionen · bitte prüfen. Keine automatische Speicherung.';
    }catch{el('text-scan-status').textContent='Schriftregionen konnten nicht untersucht werden.';}
  };
  el('region-select').onclick=()=>{
    if(!frame)return;
    const fields=['region-x','region-y','region-w','region-h'].map(id=>el(id).value);
    if(fields.some(v=>!v.trim())){el('layer-status').textContent='Bitte alle vier Koordinaten eingeben.';return;}
    const [x,y,width,height]=fields.map(Number);setRegion({x,y,width,height});
  };
  for(const id of ['region-x','region-y','region-w','region-h'])el(id).oninput=()=>{
    region=null;regionConfirmed=null;el('region-result').hidden=true;
  };
  el('region-read').onclick=()=>{
    if(!region)return;
    let result;
    try{result=vision.readText(region.rgba,region.width,region.height,el('region-polarity').value,examples());}
    catch{el('region-text').textContent='Lesetest oder Bildgedächtnis nicht verfügbar.';return;}
    regionReading=result;
    el('region-glyph-learn').checked=false;
    regionText=result.state==='candidate'?result.text:null;
    el('region-text-use').hidden=!regionText;
    el('region-text').textContent=result.text?'Lesekandidat: '+result.text+' · '+result.state+
      ' · '+result.characters.length+' Segmente · '+result.characters.filter(c=>c.personal&&c.letter!=='?').length+' mit persönlicher Vergleichsform · Bitte Zeichen prüfen.':'Keine belastbare Buchstabenfolge. Schrift enger zuschneiden oder Kontrast ändern.';
  };
  el('region-polarity').onchange=()=>{regionText=null;regionReading=null;el('region-glyph-learn').checked=false;el('region-text-use').hidden=true;el('region-text').textContent='';};
  el('region-text-use').onclick=()=>{if(regionText)el('region-word').value=regionText;};
  el('region-learn').onclick=async()=>{
    const r=region,word=el('region-word').value.trim(),note=el('region-note').value.trim(),lang=el('region-language').value;
    if(!r||!word||r.parent!==frame)return;
    if(r.width===frame.w&&r.height===frame.h){el('region-learning').textContent='Für das Gesamtbild bitte die normale Bestätigung verwenden.';return;}
    const teachGlyphs=el('region-glyph-learn').checked,reading=regionReading;
    const button=el('region-learn');button.disabled=true;
    try{
      const glyphs=teachGlyphs?vision.glyphTraining(reading,word):undefined;
      const [id,parentRoot]=await Promise.all([tri.root(tri.encode(r.rgba,r.width,r.height)),tri.root(r.parent)]).then(values=>values.map(tri.hex));
      if(region!==r||frame!==r.parent||word!==el('region-word').value.trim()||note!==el('region-note').value.trim()||lang!==el('region-language').value||teachGlyphs!==el('region-glyph-learn').checked||reading!==regionReading)return;
      const snapshot=localStorage.getItem(key);
      const origin={parentRoot,...r.box,parentWidth:r.parent.w,parentHeight:r.parent.h};
      const result=vision.saveExample(examples(),{id,word,language:lang,vector:r.features,mask:r.shape.mask,note,region:origin,structure:r.structure.signature,glyphs,model:vision.rememberModel(r.rgba,r.width,r.height)},languages());
      if(result.changed){
        if(!window.confirm('Nur diesen Bildausschnitt als „'+word+'“ bestätigen? Eine frühere Zuordnung desselben Raster-Roots wird ersetzt. Die Gesamtbild-Zuordnung bleibt getrennt.'+(glyphs?' '+glyphs.length+' Buchstabenformen werden als persönliche Beispiele gespeichert.':'')))return;
        if(snapshot!==localStorage.getItem(key))throw Error();
        localStorage.setItem(key,JSON.stringify(result.rows));
      }
      regionConfirmed={word,language:lang};el('region-coach').hidden=false;
      recall();suggest();
      el('region-learning').textContent=result.changed?'Region gespeichert · '+result.rows.length+' Bildraster im Gedächtnis.':'Region bereits identisch gespeichert.';
    }catch(error){el('region-learning').textContent='Region nicht gespeichert. '+(error.message||'Bitte Eingabe und Speicher prüfen.');}
    finally{button.disabled=false;}
  };
  el('region-coach').onclick=()=>{
    if(regionConfirmed)document.dispatchEvent(new CustomEvent('studio-shape',{detail:regionConfirmed}));
  };
  function updateLabel(){
    const name=labelInput.value.trim();
    const button=el('learn-image');
    button.disabled=!name||!vector?.some((v,i)=>i%4===3&&v>0);
    button.textContent=name?'„'+name+'“ als Beispiel bestätigen':'Wort eingeben';
  }
  labelInput.oninput=updateLabel;
  el('use-guess').onclick=()=>{
    if(!proposed)return;
    labelInput.value=proposed.word;
    language.value=proposed.language;
    updateLabel();
    labelInput.focus();
  };
  el('ask-guess').onclick=()=>{
    if(proposed)document.dispatchEvent(new CustomEvent('studio-shape',{detail:proposed}));
  };
  el('check-vision').onclick=()=>{
    const note=el('vision-test');
    try{
      const r=vision.evaluate(examples());
      note.textContent=r.total?'Für jedes Beispiel habe ich dessen eigenes Bild ausgeschlossen. '+
        r.total+' Konturen · '+r.correct+' gleiche Bezeichnungen · '+r.wrong+' abweichend · '+r.abstained+
        ' offen. Das prüft deine Sammlung, keine unbekannten Fotos.':'Noch keine bestätigten Konturen. Speichere zwei verschiedene Bilder derselben Form.';
    }catch{note.textContent='Beispiele nicht lesbar.';}
  };
  function suggest(){
    const button=el('learn-image');
    proposed=null;
    button.disabled=true;
    el('use-guess').hidden=el('ask-guess').hidden=true;
    el('forget-images').disabled=false;
    el('vision-test').textContent='';
    el('image-alternatives').replaceChildren();
    try{
      const rows=examples();
      el('forget-images').disabled=!rows.length;
      const shape=vision.match(analysis.mask,rows);
      const color=tri.classify(vector,rows);
      let prompt='Wie würdest du das Motiv nennen?';
      if(analysis.state==='ok'){
        if(shape.state==='similar'){
          proposed=shape.best;
          prompt='Dein Beispiel „'+proposed.word+'“ hat eine ähnliche Kontur ('+percent(proposed.score)+' Überdeckung). Passt das Wort?';
          if(color.state==='similar'&&(color.best.word!==proposed.word||color.best.language!==proposed.language)){
            prompt+=' Die Farbe erinnert dagegen an „'+color.best.word+'“. Bitte entscheide selbst.';
            proposed=null;
          }
        }else if(shape.state==='ambiguous'){
          prompt='Die Kontur passt zu „'+shape.best.word+'“ und „'+shape.other.word+'“. Welches Wort passt zu diesem Bild?';
        }else if(analysis.shape.state==='similar'){
          proposed={word:analysis.shape.best.word,language:'de'};
          prompt='Geometrische Vorlage · '+proposed.word+'. Soll ich diese Form so nennen?';
        }
      }else if(color.state==='transparent')prompt='Keine sichtbare Fläche für einen Vergleich.';
      else if(color.state==='similar')prompt='Nur Farbvergleich · ähnlich wie „'+color.best.word+'“ ('+color.best.language+'). Welche Bezeichnung passt hier?';
      else if(color.state==='ambiguous')prompt='Die Farben erinnern an „'+color.best.word+'“ und „'+color.other.word+'“. Was unterscheidet die Motive?';
      el('image-question').textContent=rows.length+' / 100 Beispiele · '+prompt;
      const panel=el('image-alternatives');
      for(const choice of vision.alternatives(analysis.mask,rows,color)){
        const pick=document.createElement('button');pick.type='button';pick.className='live-refresh';
        const evidence=choice.kind==='colour'?'Farbabstand '+choice.distance.toFixed(1):
          (choice.kind==='example'?'Gespeichertes Beispiel':'Geometrievorlage')+' · '+percent(choice.score)+' Überdeckung';
        pick.textContent=choice.word+' ('+choice.language+') · '+evidence;
        pick.onclick=()=>{
          labelInput.value=choice.word;language.value=choice.language;
          updateLabel();noteInput.focus();
        };
        const option=document.createElement('div');option.className='visual-option';
        option.append(pick);
        if(choice.kind==='example'&&choice.note){
          const evidence=document.createElement('p');evidence.className='live-note';
          evidence.textContent='Frühere bestätigte Beschreibung: '+choice.note+' · ähnliches Bild, nicht automatisch diese Aufnahme.';
          option.append(evidence);
        }
        panel.append(option);
      }
      const own=document.createElement('button');own.type='button';own.className='live-refresh';
      own.textContent='Keiner passt / eigene Erklärung';
      own.onclick=()=>{labelInput.value='';noteInput.value='';updateLabel();labelInput.focus();};
      panel.append(own);
      el('image-learning-count').textContent=rows.length+' unterschiedliche Bildraster · '+
        rows.reduce((n,r)=>n+r.reviews,0)+' bestätigte Zuordnungsstände (einschließlich Korrekturen).';
      el('use-guess').hidden=el('ask-guess').hidden=!proposed;
      if(proposed)el('use-guess').textContent='„'+proposed.word+'“ übernehmen';
      updateLabel();
    }catch{el('image-question').textContent='Lokale Beispiele sind nicht lesbar. Prüfe den Browserspeicher.';}
  }
  el('learn-image').onclick=async()=>{
    const word=labelInput.value.trim(),lang=language.value,note=noteInput.value.trim(),current=frame,token=generation;
    if(!word||!lang||!vector||word.length>64)return;
    const button=el('learn-image');
    button.disabled=true;
    try{
      const id=tri.hex(await tri.root(current));
      if(token!==generation||current!==frame||word!==labelInput.value.trim()||lang!==language.value||note!==noteInput.value.trim())return;
      const snapshot=localStorage.getItem(key);
      const result=vision.saveExample(examples(),{id,word,language:lang,vector,mask:analysis.mask,note,model:vision.rememberModel(restored,current.w,current.h)},languages());
      if(!result.changed){el('image-question').textContent='Dieses Bild mit derselben Erklärung ist bereits bestätigt. Kein zusätzliches Beispiel.';return;}
      if(!window.confirm('„'+word+'“ '+(panel.hidden?'':'(auch im Python-Speicher) ')+'mit deiner Erklärung, Farbraster, verkleinertem Farbmodell und gegebenenfalls Silhouette lokal speichern? Eine frühere Zuordnung für dasselbe Bild wird ersetzt.'))return;
      if(snapshot!==localStorage.getItem(key))throw Error('Beispiele wurden geändert');
      localStorage.setItem(key,JSON.stringify(result.rows));
      if(!panel.hidden){
        if(episode?.id===id&&!decision.hidden)review('correct',word,lang,note);
        else remember(null,[word,lang,note]);
      }
      association={word,language:lang,digits:association?.word===word&&association.language===lang?association.digits:null};
      confirmedId=id;
      recall();
      el('image-link').textContent='Bestätigtes Bildbeispiel · '+word+' ('+lang+')'+(note?' · '+note:'');
      el('unlink').hidden=false;
      el('ask-confirmed').hidden=false;
      suggest();
    }catch{el('image-question').textContent='Beispiel konnte nicht gespeichert werden.';}
    finally{updateLabel();}
  };
  el('ask-confirmed').onclick=()=>{
    if(confirmedId&&association)document.dispatchEvent(new CustomEvent('studio-shape',{detail:{word:association.word,language:association.language}}));
  };
  el('export-visual-examples').onclick=()=>{
    try{download(new Blob([JSON.stringify({schema:'inpinity-visual-examples-v1',examples:examples()},null,2)],
      {type:'application/json'}),'inpinity-bildwissen.json');}
    catch{message('Bildwissen konnte nicht exportiert werden.');}
  };
  el('import-visual-examples').onchange=async e=>{
    const file=e.target.files[0];if(!file)return;
    try{
      if(file.size>2*1024*1024)throw Error();
      const backup=JSON.parse(await file.text());
      const snapshot=localStorage.getItem(key);
      const rows=vision.mergeExamples(examples(),backup,languages());
      if(!window.confirm(rows.length+' Bildbeispiele zusammenführen? Die Daten bleiben lokal und gelten als importierte persönliche Zuordnungen.'))return;
      if(snapshot!==localStorage.getItem(key))throw Error();
      localStorage.setItem(key,JSON.stringify(rows));recall();if(vector)suggest();
      message('Bildwissen zusammengeführt · '+rows.length+' Beispiele.');
    }catch{message('Sicherung ungültig, zu groß, voll oder widersprüchlich. Nichts importiert.');}
    finally{e.target.value='';}
  };
  el('forget-images').onclick=()=>{
    if(!window.confirm('Alle lokalen Bildbeispiele dieses Browsers für diese Explorer-Adresse löschen?'))return;
    try{localStorage.removeItem(key);el('unlink').click();recall();}
    catch{el('image-question').textContent='Löschen nicht möglich. Prüfe den Browserspeicher.';}
  };
  function render(){
    const w=original.width,h=original.height;
    edited.width=turn%2?h:w;
    edited.height=turn%2?w:h;
    const offset=Number(el('light').value), mode=el('colors').value;
    el('light-value').value=String(offset);
    const gains=['red','green','blue'].map(id=>{
      const value=Number(el(id).value);
      el(id+'-value').value=value+' %';
      return value/100;
    });
    const d=new Uint8ClampedArray(raw.length);
    for(let row=0;row<h;row++)for(let col=0;col<w;col++){
      const i=(row*w+col)*4;
      const j=4*(turn===0?i/4:turn===1?col*h+h-1-row:turn===2?w*h-1-i/4:(w-1-col)*h+row);
      const gray=Math.round((299*raw[i]+587*raw[i+1]+114*raw[i+2])/1000);
      for(let k=0;k<3;k++)
        d[j+k]=Math.round((mode==='gray'?gray:mode==='invert'?255-raw[i+k]:raw[i+k])*gains[k])+offset;
      d[j+3]=raw[i+3];
    }
    if(confirmedId){
      el('image-link').textContent='Zuordnung vom vorherigen Bildstand · '+association.word+'. Für diese Bearbeitung erneut bestätigen.';
      el('ask-confirmed').hidden=true;
    }
    clearRegion();
    clearEpisode();
    frame=tri.encode(d,edited.width,edited.height);
    restored=tri.decode(frame);
    score=tri.compare(d,restored);
    vector=tri.features(restored,frame.w,frame.h);
    see();
    suggest();
    if(score.errors)throw Error('Fehler bei der Rückwandlung');
    ctx.putImageData(new ImageData(restored,frame.w,frame.h),0,0);
    const count=frame.w*frame.h;
    el('tri-count').textContent=count.toLocaleString('de-DE')+' Pixel · '+
      (count*3).toLocaleString('de-DE')+' Dreiecke · Alle RGBA-Werte exakt zurückgewonnen';
    el('tri-status').textContent='Die Datei .itri enthält das ganze Bild. Du kannst sie oben wieder öffnen.';
    x.max=edited.width;y.max=edited.height;
    if(!x.validity.valid||!x.value)x.value=1;
    if(!y.validity.valid||!y.value)y.value=1;
    preview();
    message(edited.width+' × '+edited.height+' Pixel · '+turn*90+'° · '+(offset||mode!=='color'||gains.some(v=>v!==1)?'Farbwerte verändert, eventuell verlustbehaftet':'Originalfarben'));
  }
  function reset(){
    turn=0;
    el('depth').value=55;
    for(const id of ['red','green','blue'])el(id).value=100;
    el('light').value=0;
    el('colors').value='color';
    x.value=y.value=1;
    render();
  }
  async function openImage(file){
    if(!file)return;
    const token=++generation;
    clearEpisode();
    if(confirmedId)el('unlink').click();
    labelInput.value=association?.word||'';
    noteInput.value='';
    if(association)language.value=association.language;
    el('image-tools').hidden=true;
    clearRegion();
    cancelAnimationFrame(renderPending);
    frame=restored=raw=vector=undefined;
    sourceHash=sourceFormat=null;
    el('image-format').textContent='';
    message('Bild wird geprüft …');
    let bitmap,format;
    try{
      if(file.size<4||file.size>56000044)throw Error('Datei ist leer oder zu groß.');
      format=tri.imageFormat(new Uint8Array(await file.slice(0,256).arrayBuffer()));
      if(token!==generation)return;
      if(!format)throw Error('Unbekanntes oder nicht unterstütztes Bildformat. Bitte lokal in PNG umwandeln.');
      const packed=format.packed;
      if(!packed&&file.size>12*1024*1024)throw Error('Rasterdatei über 12 MiB.');
      const bytes=await file.arrayBuffer(),header=new Uint8Array(bytes);
      const hash=await sha(bytes);
      if(token!==generation)return;
      if(packed){
        const decoded=await tri.unpack(header);
        if(token!==generation)return;
        original.width=decoded.w;original.height=decoded.h;
        raw=decoded.rgba;
        original.getContext('2d').putImageData(new ImageData(raw,decoded.w,decoded.h),0,0);
      }else{
        try{
          bitmap=await createImageBitmap(new Blob([bytes],{type:format.mime}));
        }catch{
          throw Error(format.name+' kann von diesem Browser nicht dekodiert werden oder die Datei ist beschädigt. Bitte lokal in PNG umwandeln.');
        }
        if(token!==generation)return;
        if(bitmap.width<1||bitmap.height<1||bitmap.width*bitmap.height>8000000||Math.max(bitmap.width,bitmap.height)>8192)
          throw Error('Bild zu groß: maximal 8 Megapixel und 8192 Pixel pro Seite.');
        original.width=bitmap.width;original.height=bitmap.height;
        const source=original.getContext('2d',{colorSpace:'srgb'});
        source.drawImage(bitmap,0,0);
        raw=source.getImageData(0,0,bitmap.width,bitmap.height).data;
      }
      sourceHash=hash;
      sourceFormat=format.name;
      reset();
      remember();
      el('image-format').textContent='Quelle: '+format.name+' · '+file.size.toLocaleString('de-DE')+' Byte · '+(format.animation?'dekodiertes Einzelbild · ':'')+'TRP1 aus RGBA-Raster';
      el('image-tools').hidden=false;
      inspectLayers();
    }catch(error){
      if(token===generation){
        frame=restored=raw=vector=undefined;
        sourceHash=sourceFormat=null;
        el('image-tools').hidden=true;
        message(format?.packed?'TRP1-Datei ungültig oder Prüfsumme falsch.':(error.message||'Bild nicht lesbar.'));
      }
    }finally{bitmap?.close();if(token===generation)el('image-open').value='';}
  }
  el('image-open').onchange=e=>openImage(e.target.files[0]);
  const drop=el('image-drop');
  drop.ondragover=e=>{if(e.dataTransfer?.types.includes('Files'))e.preventDefault();};
  drop.ondrop=e=>{
    e.preventDefault();
    if(e.dataTransfer.files.length===1)openImage(e.dataTransfer.files[0]);
    else message('Bitte jeweils genau ein lokales Bild auswählen.');
  };
  document.addEventListener('studio-word',e=>{
    confirmedId=null;
    el('ask-confirmed').hidden=true;
    association=e.detail;
    labelInput.value=association.word;
    language.value=association.language;
    el('image-link').textContent='Manuell zugeordnet · '+association.word+' ('+association.language+'). Keine automatische Bilderkennung.';
    el('unlink').hidden=false;
    if(vector)suggest();
  });
  el('unlink').onclick=()=>{
    confirmedId=null;
    el('ask-confirmed').hidden=true;
    association=null;
    labelInput.value='';
    el('image-link').textContent='';
    el('unlink').hidden=true;
    if(vector)suggest();
  };
  x.oninput=y.oninput=pixel;
  edited.onclick=surface.onclick=select;
  for(const id of ['light','red','green','blue'])el(id).oninput=render;
  el('colors').onchange=render;
  el('rotate').onclick=()=>{turn=(turn+1)%4;render();};
  el('restore').onclick=reset;
  el('pixel-lab').onclick=()=>{
    const point=pixel();
    if(point)document.dispatchEvent(new CustomEvent('studio-pixel',{detail:point.digits}));
  };
  el('save-image').onclick=()=>edited.toBlob(blob=>{
    if(blob)download(blob,'inpinity.png');
    else message('PNG konnte nicht erstellt werden.');
  },'image/png');
  el('save-data').onclick=async()=>{
    const point=pixel();
    if(!point)return;
    const report={schema:'inpinity-image-v1',source_sha256:sourceHash,source_format:sourceFormat,
      encoding:'canvas-sRGB-RGBA8-row-major',width:edited.width,height:edited.height,
      clockwise:turn*90,mode:el('colors').value,offset:Number(el('light').value),
      gains_percent:['red','green','blue'].map(id=>Number(el(id).value)),
      geometry:{version:1,state:analysis.state,shape:analysis.shape,symmetry:[analysis.symX,analysis.symY],
        fill:analysis.fill,measurements:analysis.geometry,depth:Number(el('shape-depth').value),
        overlap:analysis.mask?vision.reconstruct(analysis.mask,Number(el('shape-depth').value)).score:null},
      point,association,tripolygon:{format:'TRP1',triangles:frame.w*frame.h*3,depth:depth(),zoom,score}};
    const snapshot=frame;
    try{
      report.rgba_sha256=await sha(restored);
      report.tripolygon.root=tri.hex(await tri.root(snapshot));
      download(new Blob([JSON.stringify(report,null,2)],{type:'application/json'}),'inpinity-bild.json');
    }catch{message('Prüfsumme konnte nicht erstellt werden.');}
  };
})();
