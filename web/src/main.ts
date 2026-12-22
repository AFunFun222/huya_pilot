import { createApp } from 'vue'
import App from './App.vue'
import './style.css'

function openLinksInNewTab(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  const anchor = target?.closest?.('a[href]') as HTMLAnchorElement | null
  if (!anchor || anchor.hasAttribute('download')) return
  const href = anchor.getAttribute('href') || ''
  if (!/^(https?:)?\/\//i.test(href)) return
  if (anchor.target !== '_blank') {
    anchor.target = '_blank'
    anchor.rel = 'noopener noreferrer'
  }
}

document.addEventListener('click', openLinksInNewTab, true)
createApp(App).mount('#app')
