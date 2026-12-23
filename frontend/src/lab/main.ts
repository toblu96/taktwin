// The UI lab: the app's components from src/ui on their own, and layouts in the new look tried
// out before they reach the app, in dark and light.
import '../ui/theme.css'
import { createApp } from 'vue'
import Lab from './Lab.vue'
import { keyboardReach } from '../ui/keyboard'
import { vTip } from '../ui/tip'

createApp(Lab).directive('tip', vTip).mount('#lab')
keyboardReach()
