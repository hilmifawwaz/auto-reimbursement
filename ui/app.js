import {dateField,mountCalendar} from './calendar.js'
import {mountDropdown} from './dropdown.js'
import {Call} from '/wails/runtime.js'
const $=s=>document.querySelector(s), main=$('main'), modal=$('dialog')
const api=(name,...args)=>Call.ByName('main.Service.'+name,...args)
const safe=v=>String(v??'').replace(/[&<>"']/g,c=>'&#'+c.charCodeAt(0)+';')
const money=n=>'Rp'+n.toLocaleString('id-ID')
const date=d=>new Date(d+'T12:00').toLocaleDateString('id-ID',{day:'numeric',month:'short',year:'numeric'})
const tag=(s,w=false)=>`<span class="tag ${w?'warn':''}">${safe(s)}</span>`
const field=(name,label,value='',type='text',extra='required')=>`<label>${label}<input name="${name}" type="${type}" value="${safe(value)}" ${extra}></label>`
const number='required min="1" max="999999999999"'
const values=f=>Object.fromEntries(new FormData(f))
let timer,toastTimer,version=0
function notify(s){
 const el=$('#toast');(modal.open?modal:document.body).append(el)
 el.textContent=s;el.hidden=false;clearTimeout(toastTimer);toastTimer=setTimeout(()=>el.hidden=true,5000)
}
window.onunhandledrejection=e=>{notify(e.reason?.message||String(e.reason));e.preventDefault()}
modal.onclose=()=>{if(modal.querySelector('#toast'))document.body.append($('#toast'))}
function page(active='history'){
 clearTimeout(timer);version++
 document.querySelectorAll('nav button').forEach(b=>b.classList.toggle('active',b.id===active))
 window.scrollTo(0,0)
 return version
}
function status(c){
 if(c.Reviewed)return tag('Ditinjau')
 const busy=c.Receipts.filter(r=>busyState(r)).length
 if(busy)return tag('Proses '+(c.Receipts.length-busy)+'/'+c.Receipts.length)
 return c.Receipts.some(r=>r.State==='consent'&&!r.Excluded)?tag('Menunggu izin AI',true):tag('Analisis selesai')
}
async function historyView(v=page()){
 const list=await api('List');if(v!==version)return
 main.innerHTML=`<h1>Pengajuan perjalanan dinas</h1><p>Riwayat reimbursement di Mac ini</p>
 <div class="cards">${[['Total pengajuan',list.length],['Belum ditinjau',list.filter(c=>!c.Reviewed).length],['Sudah ditinjau',list.filter(c=>c.Reviewed).length]].map(([l,n])=>`<div class="stat">${l}<b>${n}</b></div>`).join('')}</div>
 <section>${!list.length?`<div class="empty"><h2>Belum ada pengajuan</h2><p>Tambahkan informasi perjalanan dan nota pertama untuk memulai pemeriksaan.</p><button class="primary" id="first">＋ Pengajuan baru</button></div>`:`
 <table><thead><tr><th>Karyawan</th><th>Perjalanan</th><th>Pengajuan</th><th>Status</th><th></th></tr></thead><tbody>
 ${list.map(c=>{const t=c.Trip;return `<tr><td><b>${safe(t.Name)}</b><small>${new Set(c.Receipts.map(r=>r.File)).size} dokumen</small></td><td>${safe(t.From)} → ${safe(t.To)}<small>${date(t.Depart)} – ${date(t.Return)}</small></td><td>${money(t.Claim)}</td><td>${status(c)}</td><td><button class="link" data-id="${c.ID}">Detail →</button></td></tr>`}).join('')}</tbody></table>`}</section>`
 main.querySelectorAll('[data-id]').forEach(b=>b.onclick=()=>detail(b.dataset.id))
 if($('#first'))$('#first').onclick=create
 if(list.some(c=>c.Receipts.some(r=>busyState(r))))timer=setTimeout(()=>historyView(v),1500)
}
async function create(){
 const v=page('new'),cfg=await api('Settings');if(v!==version)return
 let files=[]
 main.innerHTML=`<h1>Pengajuan baru</h1><p>Masukkan data perjalanan dan lampirkan bukti pengeluaran.</p>
 <form><div class="grid"><section><h2>Informasi perjalanan</h2>
 <div class="fields"><div class="wide">${field('Name','Nama karyawan')}</div>
 ${field('From','Kota asal')}${field('To','Kota tujuan')}
 ${dateField('Depart','Tanggal berangkat')}${dateField('Return','Tanggal pulang')}
 <div class="wide">${field('Claim','Reimbursement yang diajukan (Rp)','','number',number)}<small id="amount"></small></div>
 <label class="wide">Catatan (opsional)<textarea name="Note" rows="2"></textarea></label></div></section>
 <section><h2>Nota pengeluaran</h2><p>Boleh beberapa nota per halaman. Maksimal 25 MB per file. PDF hingga 10 halaman.</p>
 <button type="button" class="drop" id="pick"><b>＋</b>Pilih dokumen<small>JPG, PNG, HEIC, PDF</small></button><div id="files"></div>
 ${cfg.KeyUnavailable?'<div class="info">Masukkan ulang API key di Pengaturan sebelum menggunakan AI.</div>':''}
 <div class="ai-choice">
 <label><input type="checkbox" id="useAI" aria-describedby="aiInfo" ${cfg.URL&&!cfg.KeyUnavailable?'':'disabled'}> Lakukan analisa dengan AI</label>
 <small id="aiInfo">${cfg.URL?`Izinkan pengiriman teks OCR, rute, tanggal perjalanan, serta gambar bukti bila diperlukan ke <b>${cfg.Provider==='opencode-go'?'OpenCode Go':'OpenAI Compatible'}</b> (${safe(cfg.URL)}). Bukti dapat memuat data pribadi. Izin mencakup seluruh pengajuan ini dan analisis ulang di server yang sama. Jika tidak dicentang, izin akan diminta setelah OCR.`:'AI belum dikonfigurasi. OCR tetap berjalan di Mac ini. Atur model di Pengaturan untuk mengaktifkan AI.'}</small></div></section></div>
 <div class="actions"><button type="button" id="cancel">Batal</button><button class="primary">Simpan & proses →</button></div></form>`
 const form=$('form'),f=form.elements
 mountCalendar(f.Depart)
 mountCalendar(f.Return,'',f.Depart)
 f.Claim.oninput=()=>$('#amount').textContent=money(+f.Claim.value)
 function draw(){
 $('#files').innerHTML=files.map((x,i)=>`<div class="row line">${safe(x.Name)}<button type="button" class="link" aria-label="Hapus file" data-i="${i}">✕</button></div>`).join('')
 $('#files').querySelectorAll('button').forEach(b=>b.onclick=()=>{files.splice(+b.dataset.i,1);draw()})
 }
 $('#pick').onclick=async()=>{files.push(...await api('Pick'));if(v===version)draw()}
 $('#cancel').onclick=()=>historyView()
 form.onsubmit=async e=>{
 e.preventDefault();if(!files.length)return notify('Pilih minimal satu nota.')
 const t=values(form);t.Claim=+t.Claim;e.submitter.disabled=true
 try{const id=await api('Create',t,files.map(x=>x.ID),form.querySelector('#useAI').checked,cfg.URL||'');if(v===version)await detail(id)}finally{e.submitter.disabled=false}
 }
}
async function settings(){
 const v=page('settings'),cfg=await api('Settings');if(v!==version)return
 main.innerHTML=`<div class="narrow"><h1>Pengaturan</h1><form><section><h2>Model AI</h2>
 <p>Untuk mode manual, pilih OpenAI Compatible lalu kosongkan URL, model, dan API key.</p>
 <div class="fields" style="margin-top:16px">
 <div class="choice wide"><label>Provider</label><input type="hidden" name="Provider"></div>
 <div class="wide">${field('URL','Base URL',cfg.URL,'url','placeholder="http://localhost:11434/v1"')}</div>
 ${field('Model','Model ID',cfg.Model,'text','placeholder="qwen3:8b"')}
 ${field('key','API key (opsional)','','password','autocomplete="new-password"')}
 ${field('VisionModel','Model ID vision (opsional)',cfg.VisionModel,'text','placeholder="Gunakan model utama"')}
 ${field('OCRThreshold','Ambang OCR untuk vision',cfg.OCRThreshold||40,'number','required min="1" max="100"')}</div>
 <small>Skor di bawah ambang atau hasil yang tidak lengkap memicu pembacaan gambar. Satu izin mencakup analisis teks dan gambar.</small>
 <div class="notice">
 ${cfg.KeyUnavailable?'<b>API key lama tidak tersedia. Masukkan kembali API key lalu simpan sebelum menjalankan analisis.</b>':''}
 ${cfg.HasKey?`<label><input type="checkbox" name="reuse" checked> ${cfg.KeyUnavailable?'Gunakan API key untuk server ini':'Gunakan API key tersimpan untuk provider dan URL yang sama'}</label>`:''}
 <small>API key disimpan terenkripsi di Mac ini. ${cfg.HasKey?'Untuk menghapusnya, kosongkan kolom API key, hapus centang, lalu simpan.':''}</small></div>
 <div class="notice">Setelah HRD memberi izin per pengajuan, teks OCR, gambar bila diperlukan, kota dan tanggal perjalanan dikirim ke server ini. Teks nota dapat berisi data pribadi. Gunakan localhost untuk pemrosesan di Mac ini. OpenCode Go mengirim data ke layanan eksternal opencode.ai.</div>
 <div class="actions"><button type="button" id="test">Tes koneksi</button></div></section>
 <section><h2>Aturan pemeriksaan</h2>${field('Meal','Batas konsumsi per nota (Rp)',cfg.Meal||'','number','min="0" max="999999999999"')}<small>Kosongkan untuk menonaktifkan batas. Berlaku juga saat membuka pengajuan lama.</small></section>
 <div class="actions"><button class="primary">Simpan pengaturan</button></div></form></div>`
 const f=$('form')
 const {Provider,URL,Model,key,reuse}=f.elements
 const goURL='https://opencode.ai/inference/go/openai/v1'
 let customURL=cfg.Provider==='opencode-go'?'':cfg.URL
 function showProvider(){
 const isGo=Provider.value==='opencode-go'
 URL.value=isGo?goURL:customURL
 URL.readOnly=isGo
 Model.placeholder=isGo?'Model ID OpenCode Go':'qwen3:8b'
 if(reuse)reuse.parentElement.hidden=Provider.value!==cfg.Provider
 }
 Provider.value=cfg.Provider||'openai-compatible'
 mountDropdown(Provider,[['openai-compatible','OpenAI Compatible'],['opencode-go','OpenCode Go']])
 showProvider()
 Provider.onchange=()=>{
 if(!URL.readOnly)customURL=URL.value
 key.value=''
 Model.value=Provider.value===cfg.Provider?cfg.Model:''
 f.elements.VisionModel.value=Provider.value===cfg.Provider?cfg.VisionModel:''
 showProvider()
 }
 async function send(test,b){
 const {Provider,URL,Model,Meal,key,reuse,VisionModel,OCRThreshold}=values(f);b.disabled=true
 try{await api('Configure',{Provider,URL,Model,VisionModel,OCRThreshold:+OCRThreshold,Meal:+Meal,HasKey:!!reuse&&Provider===cfg.Provider},key,test)
 if(version===v){if(!test)await settings();notify(test?'Model merespons tes koneksi.':'Pengaturan disimpan.')}}
 finally{b.disabled=false}
 }
 $('#test').onclick=e=>send(true,e.target)
 f.onsubmit=e=>{e.preventDefault();return send(false,e.submitter)}
}
const states={ocr:'OCR',ai:'Analisis teks',vision:'Analisis gambar',consent:'Menunggu izin',manual:'Selesai',done:'Selesai',edited:'Dikoreksi',duplicate:'Duplikat'}
const busyState=r=>['ocr','ai','vision'].includes(r.State)
const source=r=>r.Page?`Hal. ${r.Page} · Area ${r.Area||'—'}`:'Dokumen lama'
const metric=(name,value)=>`<div class="stat">${name}<b>${value}</b></div>`
function findings(items){
 return items.map(f=>`<article class="finding">
  <div class="row"><b>${safe(f.Title)}</b><strong>${f.Amount?money(Math.abs(f.Amount)):''}</strong></div>
  <p>${safe(f.Reason)}</p>
  ${f.Index>=0?`<button class="link" data-proof="${f.Index}">Lihat bukti ${f.Index+1} →</button>`:''}
 </article>`).join('')
}
async function detail(id,v=page()){
 const a=await api('Detail',id);if(v!==version)return
 const c=a.Claim,t=c.Trip,partial=a.Active+a.Consent>0
 const docs=new Map()
 c.Receipts.forEach((r,i)=>{
  if(!docs.has(r.File))docs.set(r.File,[])
  docs.get(r.File).push(i)
 })
 const documentCard=indices=>{
  const start=indices[0],doc=c.Receipts[start]
  const total=indices.reduce((sum,i)=>sum+(a.Counted[i]?c.Receipts[i].Data.Amount:0),0)
  return `<section><div class="row"><b>${safe(doc.Name)}</b><button class="link" data-open="${start}">Dokumen asli ↗</button></div>
  <p>${Math.max(...indices.map(i=>c.Receipts[i].Page))||'—'} halaman · ${indices.filter(i=>a.Counted[i]).length} transaksi dihitung · ${money(total)}</p>
  <table><thead><tr><th>Bukti</th><th>Merchant</th><th>Tanggal</th><th>Nominal</th><th>Status</th><th></th></tr></thead>
  <tbody>${indices.map(i=>{
   const r=c.Receipts[i],d=r.Data
   return `<tr><td>#${i+1}<small>${source(r)}</small></td>
   <td>${safe(d.Merchant||'—')}<small>${safe(d.Category)}</small></td>
   <td>${d.Date?date(d.Date):'—'}</td><td>${d.Amount?money(d.Amount):'—'}</td>
   <td>${tag(r.Excluded?'Dikecualikan':!a.Counted[i]&&!busyState(r)&&r.State!=='consent'?'Tidak dihitung':states[r.State],false)}</td>
   <td><button data-proof="${i}" class="link" ${busyState(r)?'disabled':''}>Lihat →</button></td></tr>`
  }).join('')}</tbody></table></section>`
 }
 main.innerHTML=`<button class="link" id="back">← Semua pengajuan</button>
 <div class="row"><h1>${safe(t.Name)}</h1>${status(c)}</div>
 <p>${safe(t.From)} → ${safe(t.To)} · ${date(t.Depart)} – ${date(t.Return)}</p><p>${safe(t.Note)}</p>
 <div class="cards">${metric('Diajukan',money(t.Claim))}${metric(partial?'Total sementara':'Total transaksi',money(a.Total))}
 ${metric(partial?'Selisih sementara':'Selisih',money(Math.abs(a.Delta)))} </div>
 <div class="notice"><b>${a.Documents} dokumen · ${a.Count} transaksi dihitung</b>
 <br>${partial?`${a.Active} dalam proses · ${a.Consent} menunggu izin AI`:`${a.Missing} bukti tidak dihitung otomatis. ${a.Delta?'Pengajuan lebih '+(a.Delta>0?'besar':'kecil')+' dari total yang dihitung.':'Nominal pengajuan dan total yang dihitung cocok.'}`}</div>
 ${a.Consent&&!a.Active?`<section><h2>Gunakan AI untuk pengajuan ini?</h2>
 <p>OCR lokal selesai. ${a.Endpoint?`Teks OCR, rute, tanggal perjalanan, dan gambar bila diperlukan akan dikirim ke <b>${safe(a.Endpoint)}</b>. Bukti dapat memuat data pribadi. Izin mencakup seluruh pengajuan dan analisis ulang di server yang sama.`:'Server AI belum dikonfigurasi.'}</p>
 <div class="actions"><button data-allow="no">Selesaikan dengan OCR saja</button>${a.Endpoint?'<button data-allow="yes" class="primary">Izinkan analisis AI</button>':''}</div></section>`:''}
 <section><h2>Hal yang perlu diperhatikan · ${a.Flags.length}</h2>
 ${findings(a.Flags)||'<p>Belum ada temuan pada transaksi yang sudah dianalisis.</p>'}
 </section>
 <h2 class="subhead">Rincian per dokumen</h2>${[...docs.values()].map(documentCard).join('')}
 <div class="actions">${c.Reviewed?tag('Telah ditinjau HRD'):`<button id="review" class="primary" ${partial?'disabled':''}>Tandai sudah ditinjau</button>`}</div>`
 $('#back').onclick=()=>historyView()
 if($('#review'))$('#review').onclick=async()=>{await api('Update',id,0,'review',{});await detail(id)}
 main.querySelectorAll('[data-allow]').forEach(b=>b.onclick=async()=>{
  const buttons=main.querySelectorAll('[data-allow]')
  buttons.forEach(x=>x.disabled=true)
  try{await api('AIConsent',id,a.Endpoint,b.dataset.allow==='yes');if(v===version)await detail(id)}
  finally{buttons.forEach(x=>x.disabled=false)}
 })
 main.querySelectorAll('[data-open]').forEach(b=>b.onclick=()=>api('Open',id,+b.dataset.open))
 main.querySelectorAll('[data-proof]').forEach(b=>b.onclick=()=>inspect(a,+b.dataset.proof))
 if(a.Active)timer=setTimeout(()=>detail(id,v),1600)
}

async function inspect(a,i){
 const c=a.Claim,r=c.Receipts[i],d=r.Data
 const flags=a.Flags.filter(f=>f.Index===i)
 const repeated=c.Receipts.some(x=>x!==r&&x.File===r.File&&x.Page===r.Page&&x.Area===r.Area)
 const action=async(name,data={})=>{
  await api('Update',c.ID,i,name,data)
  modal.close();await detail(c.ID)
 }
 modal.innerHTML=`<div class="row"><b>Bukti #${i+1} · ${source(r)}</b><button id="close" class="link">Tutup ×</button></div>
 <p>${safe(r.Name)}</p>
 <div class="notice summary"><small>${safe(d.Category||'Kategori belum diketahui')} · ${d.Date?date(d.Date):'Tanggal belum pasti'}</small>
 <div class="row"><h2>${safe(d.Merchant||'Merchant belum terbaca')}</h2><strong>${d.Amount?money(d.Amount):'—'}</strong></div>
 ${safe(d.Location)}<p>${safe(d.Items)}</p><small>${a.Counted[i]?'Masuk dalam total pengajuan':'Tidak masuk dalam total'}</small></div>
 ${flags.length?'<br><b>Hal yang perlu diperhatikan</b>'+findings(flags):''}

 ${c.Previous?.[r.File]?`<details><summary>Data sebelum pemindaian ulang</summary><pre>${safe(JSON.stringify(c.Previous[r.File],null,2))}</pre></details>`:''}
 <div class="row line"><b>Pratinjau bukti</b><button id="open" class="link">Dokumen asli ↗</button></div>
 <div class="preview">Memuat bukti…</div>
 <details><summary>${safe(r.Method||'OCR')} · Skor OCR ${r.Score}/100</summary>
 <pre>${safe(r.Text||'Tidak ada teks terbaca.')}</pre>
 ${r.Drafts?.length>1?'<p>Hasil sementara</p>'+r.Drafts.map(x=>`<p>${safe(x.Merchant)} · ${money(x.Amount)}</p>`).join(''):''}</details>
 <div class="actions">
 <button data-action="toggle">${r.Excluded?'Sertakan':'Kecualikan'}</button>
 ${r.Excluded?'':`
 ${r.State!=='consent'&&!repeated&&(!r.Page||r.State!=='edited'&&a.Endpoint)?`<button data-action="${r.Page?'retry':'rescan'}">${r.Page?'Analisis ulang':'Pindai ulang dokumen'}</button>`:''}
 <button id="correct">Koreksi terpisah</button>
 ${a.Held[i]?'<button data-action="confirm" class="primary">Hitung sebagai transaksi berbeda</button>':''}`}</div>`
 const preview=modal.querySelector('.preview')
 modal.querySelectorAll('[data-proof]').forEach(b=>b.remove())
 modal.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>action(b.dataset.action))
 $('#close').onclick=()=>modal.close()
 $('#open').onclick=()=>api('Open',c.ID,i)
 if($('#correct'))$('#correct').onclick=()=>correction(a,i,action)
 if(!modal.open)modal.showModal()
 modal.scrollTop=0
 try{
  const img=new Image()
  img.alt='Bukti '+(i+1);img.src=await api('Preview',c.ID,i)
  preview.replaceChildren(img)
 }catch{preview.textContent='Pratinjau tidak tersedia. Buka dokumen asli.'}
}
function correction(a,i,action){
 const d=a.Claim.Receipts[i].Data
 modal.innerHTML=`<h2>Koreksi bukti #${i+1}</h2>
 <form><div class="fields">${field('Merchant','Merchant',d.Merchant)}${dateField('Date','Tanggal transaksi')}
 ${field('Amount','Total (Rp)',d.Amount||'','number',number)}
 <div class="choice"><label>Kategori</label><input type="hidden" name="Category" value="${safe(d.Category||'Lainnya')}"></div>
 <div class="wide">${field('Location','Lokasi',d.Location,'text','')}</div>
 <label class="wide">Rincian barang<textarea name="Items">${safe(d.Items)}</textarea></label>
 <label class="wide">Hal yang perlu diperhatikan<textarea name="Concern">${safe(d.Concern)}</textarea></label></div>
 <div class="actions"><button type="button" id="cancelEdit">Batal</button><button class="primary">Simpan koreksi</button></div></form>`
 const form=modal.querySelector('form')
 mountCalendar(form.elements.Date,d.Date)
 mountDropdown(form.elements.Category,['Konsumsi','Transportasi','Penginapan','Lainnya'].map(x=>[x,x]))
 $('#cancelEdit').onclick=()=>inspect(a,i)
 form.onsubmit=e=>{
  e.preventDefault()
  const data=values(form)
  return action('edit',{...data,Kind:d.Kind,Amount:+data.Amount})
 }
 modal.scrollTop=0
 form.elements.Merchant.focus()
}
$('#new').onclick=create
$('#history').onclick=()=>historyView()
$('#settings').onclick=settings
historyView()
