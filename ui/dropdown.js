// Keep the form value in a hidden input so FormData and change handlers work as usual.
export function mountDropdown(input, choices) {
  const root = input.parentElement
  const id = 'choice-' + input.name
  const label = root.querySelector('label')
  label.id = id + '-label'
  label.htmlFor = id
  const trigger = document.createElement('button')
  trigger.type = 'button'
  trigger.id = id
  trigger.className = 'choice-trigger'
  trigger.setAttribute('role', 'combobox')
  trigger.setAttribute('aria-labelledby', label.id)
  trigger.setAttribute('aria-controls', id + '-list')
  trigger.setAttribute('aria-expanded', 'false')
  trigger.innerHTML = '<span></span><svg aria-hidden="true" width="18" height="18" viewBox="0 0 20 20"><path d="m5 8 5 5 5-5" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>'

  const list = document.createElement('div')
  list.id = id + '-list'
  list.className = 'choice-list'
  list.setAttribute('role', 'listbox')
  list.setAttribute('aria-labelledby', label.id)
  list.hidden = true
  root.append(trigger, list)

  const options = choices.map(([value, text], i) => {
    const item = document.createElement('div')
    item.id = id + '-' + i
    item.setAttribute('role', 'option')
    item.textContent = text
    item.onmousedown = event => event.preventDefault()
    item.onmousemove = () => highlight(i)
    item.onclick = () => choose(i)
    list.append(item)
    return item
  })
  let selected = choices.findIndex(([value]) => value === input.value)
  let active = -1

  function highlight(i) {
    options[active]?.classList.remove('active')
    active = i
    options[i].classList.add('active')
    trigger.setAttribute('aria-activedescendant', options[i].id)
  }

  function close() {
    list.hidden = true
    trigger.setAttribute('aria-expanded', 'false')
    trigger.removeAttribute('aria-activedescendant')
  }

  function choose(i) {
    const changed = input.value !== choices[i][0]
    selected = i
    input.value = choices[i][0]
    trigger.firstElementChild.textContent = choices[i][1]
    options.forEach((item, index) => item.setAttribute('aria-selected', String(index === i)))
    close()
    if (changed) input.dispatchEvent(new Event('change', {bubbles: true}))
  }

  function open() {
    trigger.focus()
    list.hidden = false
    const bounds = trigger.getBoundingClientRect()
    const dialog = root.closest('dialog')?.getBoundingClientRect()
    const below = (dialog?.bottom ?? innerHeight) - bounds.bottom
    const above = bounds.top - (dialog?.top ?? 0)
    list.classList.toggle('above', below < list.offsetHeight + 8 && above > below)
    trigger.setAttribute('aria-expanded', 'true')
    highlight(selected)
  }

  trigger.onclick = () => list.hidden ? open() : close()
  trigger.onblur = close
  trigger.onkeydown = event => {
    const key = event.key
    if (key === 'Tab') return close()
    if (key === 'Escape' && !list.hidden) {
      event.preventDefault()
      event.stopPropagation()
      return close()
    }
    if (!['ArrowDown', 'ArrowUp', 'Home', 'End', 'Enter', ' '].includes(key)) return
    event.preventDefault()
    if (key === 'Enter' || key === ' ') return list.hidden ? open() : choose(active)
    if (list.hidden) open()
    if (key === 'Home') highlight(0)
    if (key === 'End') highlight(options.length - 1)
    if (key === 'ArrowDown') highlight(Math.min(active + 1, options.length - 1))
    if (key === 'ArrowUp') highlight(Math.max(active - 1, 0))
  }
  choose(selected < 0 ? 0 : selected)
}
