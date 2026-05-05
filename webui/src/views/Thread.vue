<!-- src/views/Thread.vue -->
<template>
  <div class="container mt-4 d-flex flex-column" style="height: 85vh;">
    
    <!-- HEADER DELLA CHAT -->
    <div class="d-flex align-items-center mb-3 pb-3 border-bottom">
      <button class="btn btn-outline-secondary me-3" @click="goBack">
        ← Indietro
      </button>
      <div>
        <h4 class="mb-0">{{ conversationName || 'Caricamento...' }}</h4>
      </div>
    </div>

    <!-- ERRORI E CARICAMENTO GLOBALI -->
    <LoadingSpinner v-if="isLoading" />
    <ErrorMsg v-if="errorMessage" :msg="errorMessage" />

    <!-- AREA MESSAGGI (Scrollabile) -->
    <div class="flex-grow-1 overflow-auto mb-3 p-3 bg-light rounded border" id="messages-container">
      <div v-if="messages.length === 0 && !isLoading" class="text-center text-muted mt-5">
        Nessun messaggio in questa conversazione. Scrivi qualcosa!
      </div>

      <!-- Ciclo sui messaggi (ordinati dal basso verso l'alto o viceversa a seconda dell'implementazione) -->
      <div 
        v-for="msg in messages" 
        :key="msg.id" 
        class="mb-3 d-flex flex-column"
        :class="msg.senderId === authStore.identifier ? 'align-items-end' : 'align-items-start'"
      >
        <!-- BUBBLE DEL MESSAGGIO -->
        <div 
          class="p-2 rounded text-white"
          :class="msg.senderId === authStore.identifier ? 'bg-primary' : 'bg-secondary'"
          style="max-width: 75%;"
        >
          <!-- Nome mittente (solo se non sono io) -->
          <small v-if="msg.senderId !== authStore.identifier" class="d-block fw-bold text-warning mb-1">
            {{ msg.senderName }}
          </small>
          
          <!-- Contenuto del messaggio -->
          <span>{{ msg.content }}</span>
          
          <!-- Orario e Spunte (solo per i miei messaggi) -->
          <div class="text-end mt-1" style="font-size: 0.75rem; opacity: 0.8;">
            {{ formatDate(msg.timestamp) }}
            <span v-if="msg.senderId === authStore.identifier" class="ms-1">
              <!-- Renderizziamo le spunte in base allo stato fornito dal server -->
              <span v-if="msg.status === 'read'">✓✓</span>
              <span v-else-if="msg.status === 'received'">✓</span>
            </span>
          </div>
        </div>

        <!-- REAZIONI AL MESSAGGIO (sotto il bubble) -->
        <div v-if="msg.reactions && msg.reactions.length > 0" class="mt-1 bg-white border rounded px-1" style="font-size: 0.8rem; width: fit-content;">
          <span v-for="(reaction, index) in msg.reactions" :key="index" class="me-1">
            {{ reaction.emoji }} <small class="text-muted">{{ reaction.username }}</small>
          </span>
        </div>
      </div>
    </div>

    <!-- AREA INPUT PER INVIARE UN MESSAGGIO -->
    <form @submit.prevent="sendMessage" class="d-flex mt-auto">
      <input 
        type="text" 
        class="form-control me-2" 
        placeholder="Scrivi un messaggio..." 
        v-model.trim="newMessageText"
        required
        :disabled="isSending"
      >
      <button type="submit" class="btn btn-primary" :disabled="isSending">
        <span v-if="!isSending">Invia</span>
        <span v-else>...</span>
      </button>
    </form>

  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import api from '../services/api' // La nostra istanza Axios

// Recuperiamo rotta, router e store
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

// L'id della conversazione viene passato dall'URL (es. /conversations/123)
const conversationId = route.params.id

// Stato reattivo
const conversationName = ref('')
const messages = ref([])
const isLoading = ref(true)
const isSending = ref(false)
const errorMessage = ref('')
const newMessageText = ref('')

onMounted(async () => {
  await fetchThread()
})

const fetchThread = async () => {
  isLoading.value = true
  errorMessage.value = ''
  try {
    // Chiamata GET /conversations/:id per recuperare i messaggi e i dettagli
    const response = await api.get(`/conversations/${conversationId}`)
    
    // Assumiamo che la risposta contenga name e un array di messages
    conversationName.value = response.data.name || 'Chat'
    
    // Gestione dell'ordine (il server potrebbe già darli in reverse chronological order)
    // Se necessario invertiamo l'array o lo ordiniamo per data
    messages.value = response.data.messages || []
    
    // Scrolliamo verso il basso dopo aver caricato
    scrollToBottom()
  } catch (error) {
    console.error("Errore caricamento thread:", error)
    errorMessage.value = "Impossibile caricare i messaggi."
  } finally {
    isLoading.value = false
  }
}

const sendMessage = async () => {
  if (!newMessageText.value) return
  isSending.value = true
  
  try {
    // POST /conversations/:id/messages come da OpenAPI
    await api.post(`/conversations/${conversationId}/messages`, {
      content: newMessageText.value,
      type: 'text'
    })
    
    // Svuotiamo l'input
    newMessageText.value = ''
    
    // Ricarichiamo la chat per vedere il nuovo messaggio
    await fetchThread()
  } catch (error) {
    console.error("Errore invio messaggio:", error)
    alert("Impossibile inviare il messaggio.")
  } finally {
    isSending.value = false
  }
}

const goBack = () => {
  router.push({ name: 'Dashboard' })
}

const formatDate = (isoString) => {
  if (!isoString) return ''
  const date = new Date(isoString)
  return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

// Utility per forzare lo scroll in basso al caricamento dei messaggi
const scrollToBottom = () => {
  setTimeout(() => {
    const container = document.getElementById('messages-container')
    if (container) {
      container.scrollTop = container.scrollHeight
    }
  }, 100) // Piccolo delay per dar tempo a Vue di renderizzare il DOM
}
</script>

<style scoped>
/* Aggiungiamo un leggero bordo alla chat e nascondiamo la scrollbar per eleganza (opzionale) */
#messages-container {
  scrollbar-width: thin;
}
</style>