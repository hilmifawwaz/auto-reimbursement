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
 const busy=c.Receipts.filter(r=>['ocr','ai'].includes(r.State)).length
 if(busy)return tag('Proses '+(c.Receipts.length-busy)+'/'+c.Receipts.length)
 return c.Receipts.some(r=>r.State==='manual'&&!r.Excluded)?tag('Perlu verifikasi',true):tag('Siap ditinjau')
}
async function historyView(v=page()){
 const list=await api('List');if(v!==version)return
 main.innerHTML=`<h1>Pengajuan perjalanan dinas</h1><p>Riwayat reimbursement di Mac ini</p>
 <div class="cards">${[['Total pengajuan',list.length],['Belum ditinjau',list.filter(c=>!c.Reviewed).length],['Sudah ditinjau',list.filter(c=>c.Reviewed).length]].map(([l,n])=>`<div class="stat">${l}<b>${n}</b></div>`).join('')}</div>
 <section>${!list.length?`<div class="empty"><h2>Belum ada pengajuan</h2><p>Tambahkan informasi perjalanan dan nota pertama untuk memulai pemeriksaan.</p><button class="primary" id="first">＋ Pengajuan baru</button></div>`:`
 <table><thead><tr><th>Karyawan</th><th>Perjalanan</th><th>Pengajuan</th><th>Status</th><th></th></tr></thead><tbody>
 ${list.map(c=>{const t=c.Trip;return `<tr><td><b>${safe(t.Name)}</b><small>${c.Receipts.length} nota</small></td><td>${safe(t.From)} → ${safe(t.To)}<small>${date(t.Depart)} – ${date(t.Return)}</small></td><td>${money(t.Claim)}</td><td>${status(c)}</td><td><button class="link" data-id="${c.ID}">Detail →</button></td></tr>`}).join('')}</tbody></table>`}</section>`
 main.querySelectorAll('[data-id]').forEach(b=>b.onclick=()=>detail(b.dataset.id))
 if($('#first'))$('#first').onclick=create
 if(list.some(c=>c.Receipts.some(r=>['ocr','ai'].includes(r.State))))timer=setTimeout(()=>historyView(v),1500)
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
 <section><h2>Nota pengeluaran</h2><p>Satu nota per file, maksimal 25 MB. PDF hingga 10 halaman.</p>
 <button type="button" class="drop" id="pick"><b>＋</b>Pilih file nota<small>JPG, PNG, HEIC, PDF</small></button><div id="files"></div>
 <div class="notice">${cfg.URL?'Teks OCR dan rute perjalanan akan dikirim ke '+safe(cfg.URL):'OCR berjalan di Mac ini. AI belum diatur, jadi hasil perlu dilengkapi manual.'}</div></section></div>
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
 try{const id=await api('Create',t,files.map(x=>x.ID));if(v===version)await detail(id)}finally{e.submitter.disabled=false}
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
 ${field('key','API key (opsional)','','password','autocomplete="new-password"')}</div>
 ${cfg.HasKey?'<label><input type="checkbox" name="reuse" checked> Gunakan key tersimpan untuk provider dan URL yang sama</label>':''}
 <div class="notice">Setelah disimpan, teks OCR, kota dan tanggal perjalanan dikirim ke server ini untuk analisis. Teks nota dapat berisi data pribadi. Gunakan localhost untuk pemrosesan di Mac ini. OpenCode Go mengirim data ke layanan eksternal opencode.ai.</div>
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
 showProvider()
 }
 async function send(test,b){
 const {Provider,URL,Model,Meal,key,reuse}=values(f);b.disabled=true
 try{await api('Configure',{Provider,URL,Model,Meal:+Meal,HasKey:!!reuse&&Provider===cfg.Provider},key,test)
 if(version===v){if(!test)await settings();notify(test?'Model merespons tes koneksi.':'Pengaturan disimpan.')}}
 finally{b.disabled=false}
 }
 $('#test').onclick=e=>send(true,e.target)
 f.onsubmit=e=>{e.preventDefault();return send(false,e.submitter)}
}
const states={ocr:'Antrean OCR',ai:'Analisis AI',manual:'Perlu verifikasi',done:'Hasil AI',edited:'Manual',duplicate:'Duplikat'}
async function detail(id,v=page()){
 const a=await api('Detail',id);if(v!==version)return
 const c=a.Claim,t=c.Trip,partial=a.Active+a.Missing>0
 const messages=(items,style)=>items.map(x=>`<div class="${style}">${safe(x)}</div>`).join('')
 main.innerHTML=`<button class="link" id="back">← Semua pengajuan</button>
 <div class="row"><h1>${safe(t.Name)}</h1>${status(c)}</div>
 <p>${safe(t.From)} → ${safe(t.To)} · ${date(t.Depart)} – ${date(t.Return)}</p><p>${safe(t.Note)}</p>
 <div class="cards">
 <div class="stat">Diajukan<b>${money(t.Claim)}</b></div>
 <div class="stat">Total nota ${partial?'sementara':''}<b>${money(a.Total)}</b></div>
 <div class="stat">Selisih ${partial?'sementara':''}<b>${money(Math.abs(a.Delta))}</b><small>${a.Delta?'Pengajuan lebih '+(a.Delta>0?'besar':'kecil'):'Nominal cocok'}</small></div></div>
 ${partial?`<div class="notice">Total belum final. ${a.Active} nota dalam proses dan ${a.Missing} perlu dilengkapi.</div>`:''}
 <section><h2>Hal yang perlu diperhatikan · ${a.Flags.length}</h2>${messages(a.Flags,'info')||'<p>Belum ada temuan dari nota yang sudah diproses.</p>'}
 ${a.Checks.length?`<br><b>Verifikasi dokumen</b>${messages(a.Checks,'notice')}`:''}</section>
 <section><h2>Rincian nota · ${c.Receipts.length}</h2><table><thead><tr><th>No.</th><th>Merchant / file</th><th>Tanggal</th><th>Nominal</th><th>Status</th><th></th></tr></thead><tbody>
 ${c.Receipts.map((r,i)=>`<tr><td>${i+1}</td><td>${safe(r.Data.Merchant||'—')}<small>${safe(r.Name)}</small></td><td>${r.Data.Date?date(r.Data.Date):'—'}</td><td>${r.Data.Amount?money(r.Data.Amount):'—'}</td><td>${tag(r.Excluded?'Dikecualikan':states[r.State],r.Excluded||r.State==='manual')}</td><td><button data-i="${i}" class="link" ${['ocr','ai'].includes(r.State)?'disabled':''}>Periksa →</button></td></tr>`).join('')}
 </tbody></table></section>
 <div class="actions">${c.Reviewed?tag('Telah ditinjau HRD'):`<button id="review" class="primary" ${partial?'disabled':''}>Tandai sudah ditinjau</button>`}</div>`
 $('#back').onclick=()=>historyView()
 if($('#review'))$('#review').onclick=async()=>{await api('Update',id,0,'review',{});await detail(id)}
 main.querySelectorAll('[data-i]').forEach(b=>b.onclick=()=>inspect(c,+b.dataset.i))
 if(a.Active)timer=setTimeout(()=>detail(id,v),1300)
}
function inspect(c,i){
 const r=c.Receipts[i],d=r.Data
 modal.innerHTML=`<div class="row"><h2>Nota ${i+1} · ${safe(r.Name)}</h2><button id="close" class="link">Tutup ✕</button></div>
 <button id="open">Lihat nota asli ↗</button>
 ${r.Problem?`<div class="notice">${safe(r.Problem)}</div>`:''}
 <details><summary>Teks OCR · skor ${r.Score}/100</summary><pre>${safe(r.Text)}</pre></details>
 <form><div class="fields">${field('Merchant','Merchant',d.Merchant)}${dateField('Date','Tanggal transaksi')}
 ${field('Amount','Total (Rp)',d.Amount||'','number',number)}
 <div class="choice"><label>Kategori</label><input type="hidden" name="Category" value="${safe(d.Category||'Lainnya')}"></div>
 <div class="wide">${field('Location','Lokasi',d.Location,'text','')}</div>
 <label class="wide">Rincian barang<textarea name="Items">${safe(d.Items)}</textarea></label>
 <label class="wide">Hal yang perlu diperhatikan<textarea name="Concern">${safe(d.Concern)}</textarea></label></div>
 <div class="actions"><button type="button" id="toggle">${r.Excluded?'Sertakan':'Kecualikan'}</button>
 ${r.Excluded?'':`<button type="button" id="retry">${r.Text?'Jalankan AI':'Ulangi OCR'}</button><button class="primary">Simpan koreksi</button>`}</div></form>`
 mountCalendar(modal.querySelector('[name="Date"]'),d.Date)
 const categories=['Konsumsi','Transportasi','Penginapan','Lainnya']
 mountDropdown(modal.querySelector('[name="Category"]'),categories.map(x=>[x,x]))
 modal.showModal()
 $('#close').onclick=()=>modal.close()
 $('#open').onclick=()=>api('Open',c.ID,i)
 async function change(action,data={}){
 await api('Update',c.ID,i,action,data);modal.close();await detail(c.ID)
 }
 $('#toggle').onclick=()=>change('toggle')
 if($('#retry'))$('#retry').onclick=()=>change('retry')
 modal.querySelector('form').onsubmit=e=>{e.preventDefault();const data=values(e.target);data.Amount=+data.Amount;return change('edit',data)}
}
$('#new').onclick=create
$('#history').onclick=()=>historyView()
$('#settings').onclick=settings
historyView()
