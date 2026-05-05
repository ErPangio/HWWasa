<!-- src/views/Dashboard.vue -->
<template>
  <div class="container mt-4">
    <!-- Header della Dashboard -->
    <div class="d-flex justify-content-between align-items-center mb-4">
      <h2>Conversazioni</h2>
      <div>
        <span class="me-3 text-muted">Ciao, {{ authStore.username }}!</span>
        <button class="btn btn-outline-danger btn-sm" @click="handleLogout">Logout</button>
      </div>
    </div>

    <!-- Azioni Globali: Ricerca Utenti e Nuovo Gruppo -->
    <div class="row mb-4">
      <div class="col-md-8">
        <div class="input-group">
          <input type="text" class="form-control" placeholder="Cerca utente per username..." v-model="searchQuery">
          <button class="btn btn-outline-primary" @click="startNewConversation">Nuova Chat</button>
        </div>
      </div>
      <div class="col-md-4 text-end">
        <button class="btn btn-success" @click="showNewGroupModal = true">+ Nuovo Gruppo</button>
      </div>
    </div>

    <!-- Area Stato e Errori -->
    <LoadingSpinner v-if="isLoading" />
    <ErrorMsg v-if="errorMessage" :msg="errorMessage" />

    <!-- Lista Conversazioni -->
    <div v-if="!isLoading && !errorMessage" class="list-group">
      <div v-if="conversations.length === 0" class="text-center text-muted p-4 border rounded">
        Nessuna conversazione trovata. Cerca un utente per iniziare a chattare!
      </div>
      
      <!-- Iteriamo sulla lista delle conversazioni. 
           Uso router-link per navigare verso la pagina del Thread specifico -->
      <router-link 
        v-for="conv in conversations" 
        :key="conv.id" 
        :to="{ name: 'Thread', params: { id: conv.id } }"
        class="list-group-item list-group-item-action d-flex align-items-center"
      >
        <!-- Avatar generico -->
        <div class="avatar bg-secondary text-white rounded-circle d-flex align-items-center justify-content-center me-3" style="width: 40px; height: 40px;">
          {{ getInitial(conv.name) }}
        </div>
        
        <!-- Dettagli Conversazione -->
        <div class="flex-grow-1">
          <div class="d-flex justify-content-between">
            <h5 class="mb-1">{{ conv.name }} <span v-if="conv.isGroup" class="badge bg-info text-dark ms-2">Gruppo</span></h5>
            <small class="text-muted">{{ formatDate(conv.lastMessageDate) }}</small>
          </div>
          <!-- Preview dell'ultimo messaggio -->
          <p class="mb-1 text-truncate text-muted" style="max-width: 80%;">
             {{ conv.lastMessageText || 'Nessun messaggio' }}
          </p>
        </div>
      </router-link>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import api from '../services/api' // Assicurati di aver chiamato il file di axios 'api.js' in src/services/

const router = useRouter()
const authStore = useAuthStore()

// Stato Reattivo
const conversations = ref([])
const isLoading = ref(true)
const errorMessage = ref('')
const searchQuery = ref('')
const showNewGroupModal = ref(false)

// Lifecycle Hook: Appena il componente viene montato, carichiamo le conversazioni
onMounted(async () => {
  await fetchConversations()
})

// Chiamata GET /conversations al backend Go
const fetchConversations = async () => {
  isLoading.value = true
  errorMessage.value = ''
  try {
    const response = await api.get('/conversations')
    conversations.value = response.data || []
  } catch (error) {
    console.error("Errore recupero conversazioni:", error)
    errorMessage.value = "Impossibile caricare le conversazioni. Verifica la connessione."
  } finally {
    isLoading.value = false
  }
}

// Gestione Logout
const handleLogout = () => {
  authStore.logout()
  router.push({ name: 'Login' })
}

// Funzione REALE per iniziare una nuova chat
// Funzione simulata per iniziare una chat
// Non facciamo chiamate al backend qui, ma andiamo direttamente alla chat.
// La conversazione verrà creata sul DB quando invii il primo messaggio.
const startNewConversation = () => {
  const targetUser = searchQuery.value.trim()
  if (!targetUser) return
  
  // Resetta la barra di ricerca
  searchQuery.value = ''
  
  // Reindirizza l'utente alla vista Chat (Thread), usando l'username cercato come ID
  router.push({ name: 'Thread', params: { id: targetUser } })
}
// Utility: Prende l'iniziale per l'avatar circolare
const getInitial = (name) => {
  return name && name.length > 0 ? name.charAt(0).toUpperCase() : '?'
}

// Utility: Formatta la data
const formatDate = (isoString) => {
  if (!isoString) return ''
  const date = new Date(isoString)
  return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}
</script>

<style scoped>
.avatar {
  font-weight: bold;
  font-size: 1.2rem;
}
</style>