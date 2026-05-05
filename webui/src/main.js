import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

// Componenti globali (assumendo che tu li abbia in src/components/)
import ErrorMsg from './components/ErrorMsg.vue'
import LoadingSpinner from './components/LoadingSpinner.vue'

// Stile Bootstrap
import 'bootstrap/dist/css/bootstrap.min.css'

// Gestione dello Stato (Pinia)
import { createPinia } from 'pinia'

const app = createApp(App)

app.use(createPinia())
app.use(router)

app.component("ErrorMsg", ErrorMsg)
app.component("LoadingSpinner", LoadingSpinner)

app.mount('#app')