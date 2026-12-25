const pad = n => String(n).padStart(2, '0')
const iso = d => [String(d.getFullYear()).padStart(4,'0'), pad(d.getMonth()+1), pad(d.getDate())].join('-')
const display = value => value.split('-').reverse().join('/')
const local = value => new Date(value + 'T12:00:00')
const monthTitle = new Intl.DateTimeFormat('id-ID', {month:'long', year:'numeric'})
const fullDate = new Intl.DateTimeFormat('id-ID', {dateStyle:'full'})

export function dateField(name, label) {
  return `<div class="date-field">
    <label for="date-${name}">${label}</label>
    <input type="hidden" name="${name}">
    <input id="date-${name}" type="text" required maxlength="10" autocomplete="off"
      placeholder="DD/MM/YYYY" role="combobox" aria-haspopup="grid" aria-expanded="false" aria-controls="cal-${name}">
    <button class="date-icon" type="button" aria-label="Pilih ${label.toLowerCase()}" tabindex="-1">
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
        <rect x="3" y="5" width="18" height="16" rx="3"/><path d="M7 3v4m10-4v4M3 10h18M8 15h2m4 0h2"/>
      </svg>
    </button>
    <div class="calendar" popover="auto">
      <div class="cal-header">
        <strong aria-live="polite"></strong>
        <button type="button" tabindex="-1" aria-label="Bulan sebelumnya">‹</button>
        <button type="button" tabindex="-1" aria-label="Bulan berikutnya">›</button>
      </div>
      <div class="cal-week" aria-hidden="true">${['Sen','Sel','Rab','Kam','Jum','Sab','Min'].map(day=>`<span>${day}</span>`).join('')}</div>
      <div role="grid" id="cal-${name}" aria-label="${label}"></div>
      <div class="cal-footer"><button type="button" tabindex="-1">Kosongkan</button><button type="button" tabindex="-1">Hari ini</button></div>
    </div>
  </div>`
}

export function mountCalendar(field, initial = '', minimum = null) {
  const root = field.parentElement
  const input = root.querySelector('[type=text]')
  const panel = root.querySelector('.calendar')
  const grid = panel.querySelector('[role=grid]')
  const [prev, next, clear, today] = panel.querySelectorAll('button')
  const lower = () => minimum?.value || '0001-01-01'
  const visible = () => panel.matches(':popover-open')
  let cursor
  input.value = display(initial)

  // Keep local calendar dates independent of the system's UTC offset.
  function validate() {
    const value = input.value.split('/').reverse().join('-')
    const valid = /^\d{4}-\d{2}-\d{2}$/.test(value) && iso(local(value)) === value && value >= '0001-01-01'
    field.value = valid ? value : ''
    input.setCustomValidity(!valid && input.value ? 'Masukkan tanggal yang valid dalam format DD/MM/YYYY.'
      : valid && value < lower() ? 'Tanggal pulang tidak boleh sebelum tanggal berangkat.' : '')
  }
  validate()
  minimum?.addEventListener('change', validate)

  function position() {
    const r = input.getBoundingClientRect()
    const h = panel.offsetHeight
    const top = r.bottom + 7 + h > innerHeight && r.top > h + 7 ? r.top - h - 7 : r.bottom + 7
    panel.style.top = Math.max(8, Math.min(top, innerHeight - h - 8)) + 'px'
    panel.style.left = Math.max(8, Math.min(r.left, innerWidth - panel.offsetWidth - 8)) + 'px'
  }

  function render() {
    const first = local(iso(cursor))
    first.setDate(1)
    const month = first.getMonth()
    const start = (first.getDay()+6)%7
    const now = iso(new Date())
    panel.querySelector('strong').textContent = monthTitle.format(cursor)
    prev.disabled = iso(first) <= lower()
    next.disabled = iso(first) === '9999-12-01'
    today.disabled = now < lower()
    first.setDate(1-start)
    const rows = []
    for (let week=0; week<6; week++) {
      const cells = []
      for (let day=0; day<7; day++) {
        const value = iso(first)
        const active = value === iso(cursor)
        const disabled = value < lower() || first.getFullYear() > 9999
        cells.push(`<button type="button" role="gridcell" tabindex="-1" data-day="${value}"
          aria-label="${fullDate.format(first)}" aria-selected="${value===field.value}"
          class="${first.getMonth()===month?'':'outside'}" ${disabled?'disabled':''}
          ${active?'id="'+grid.id+'-active"':''} ${value===now?'aria-current="date"':''}>${first.getDate()}</button>`)
        first.setDate(first.getDate()+1)
      }
      rows.push('<div role="row">'+cells.join('')+'</div>')
    }
    grid.innerHTML = rows.join('')
    input.setAttribute('aria-activedescendant', grid.id+'-active')
    position()
  }

  let tracking
  function open() {
    if (visible()) return
    input.focus()
    const value = field.value || minimum?.value || iso(new Date())
    cursor = local(value < lower() ? lower() : value)
    panel.showPopover()
    tracking = new AbortController()
    const {signal} = tracking
    window.addEventListener('resize',position,{signal})
    document.addEventListener('scroll',position,{capture:true,signal})
    input.setAttribute('aria-expanded','true')
    render()
  }

  function choose(value) {
    input.value = display(value)
    validate()
    field.dispatchEvent(new Event('change',{bubbles:true}))
    panel.hidePopover()
    input.focus()
  }

  function move(months, days=0) {
    const d = local(iso(cursor))
    if (months) {
      d.setDate(1)
      d.setMonth(d.getMonth()+months+1,0)
      d.setDate(Math.min(cursor.getDate(),d.getDate()))
    } else d.setDate(d.getDate()+days)
    if (d.getFullYear()>9999) return
    cursor = iso(d)<lower() ? local(lower()) : d
    render()
  }

  panel.onbeforetoggle = e => {
    if (e.newState==='closed') {
      tracking?.abort()
      input.setAttribute('aria-expanded','false')
      input.removeAttribute('aria-activedescendant')
    }
  }
  panel.onmousedown = e => e.preventDefault()
  grid.onclick = e => { if (e.target.dataset.day) choose(e.target.dataset.day) }
  prev.onclick = () => move(-1)
  next.onclick = () => move(1)
  clear.onclick = () => choose('')
  today.onclick = () => choose(iso(new Date()))
  root.querySelector('.date-icon').onclick = input.onclick = open
  input.oninput = () => {
    panel.hidePopover()
    validate()
    field.dispatchEvent(new Event('change',{bubbles:true}))
  }
  input.onblur = () => panel.hidePopover()
  input.onkeydown = e => {
    if (!visible() && (e.key==='ArrowDown'||e.key==='ArrowUp')) {
      e.preventDefault()
      return open()
    }
    if (!visible()) return
    const days = {ArrowRight:1,ArrowLeft:-1,ArrowUp:-7,ArrowDown:7}
    if (e.key in days) move(0,days[e.key])
    else if (e.key==='PageUp'||e.key==='PageDown') move(e.key==='PageUp'?-1:1)
    else if (e.key==='Enter') choose(iso(cursor))
    else if (e.key==='Escape') panel.hidePopover()
    else return
    e.preventDefault()
    e.stopPropagation()
  }
}
