import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import IdeWindow from './components/editor/IdeWindow.vue'
import './ui/theme.css'
import { keyboardReach } from './ui/keyboard'

// Dark until light mode is checked on every page.
document.documentElement.dataset.theme = 'dark'

// A window opened for a PLC's programming tool shows only that, on the version it was opened on.
const query = new URLSearchParams(location.search)
const plc = query.get('ide')
if (plc !== null) createApp(IdeWindow, { plc, version: query.get('version') ?? '' }).mount('#app')
else createApp(App).use(router).mount('#app')
keyboardReach()
