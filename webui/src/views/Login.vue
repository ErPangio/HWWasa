<!-- src/views/Login.vue -->
<template>
  <div class="container mt-5">
    <div class="row justify-content-center">
      <div class="col-md-6 col-lg-4">
        
        <div class="card shadow-sm">
          <div class="card-body">
            <h3 class="card-title text-center mb-4">Benvenuto su WASAText</h3>
            <p class="text-muted text-center">Inserisci il tuo username per accedere o registrarti.</p>
            
            <!-- Mostriamo il componente ErrorMsg se c'è un errore -->
            <ErrorMsg v-if="errorMessage" :msg="errorMessage" />
            
            <form @submit.prevent="handleLogin">
              <div class="mb-3">
                <label for="usernameInput" class="form-label">Username</label>
                <!-- Uso di v-model per il two-way binding -->
                <input 
                  type="text" 
                  class="form-control" 
                  id="usernameInput" 
                  v-model.trim="username" 
                  minlength="3"
                  maxlength="16"
                  pattern="^[\w\-]+$"
                  placeholder="Es: Maria"
                  required 
                  :disabled="isLoading"
                >
                <div class="form-text">
                  Almeno 3 caratteri (solo lettere, numeri o trattini).
                </div>
              </div>
              
              <div class="d-grid gap-2">
                <button type="submit" class="btn btn-primary" :disabled="isLoading">
                  <!-- Mostriamo il LoadingSpinner se sta caricando, altrimenti il testo -->
                  <span v-if="!isLoading">Accedi</span>
                  <LoadingSpinner :loading="isLoading" />
                </button>
              </div>
            </form>

          </div>
        </div>
        
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import LoadingSpinner from '@/components/LoadingSpinner.vue'

// Inizializziamo router e store
const router = useRouter()
const authStore = useAuthStore()

// Stato reattivo locale (limitato a questo componente)
const username = ref('')
const isLoading = ref(false)
const errorMessage = ref('')

// Funzione richiamata al submit del form
const handleLogin = async () => {
  // Pulizia iniziale di eventuali errori e attivazione stato di caricamento
  errorMessage.value = ''
  isLoading.value = true
  
  try {
    // 1. Chiamiamo l'azione `login` definita nello store Pinia
    await authStore.login(username.value)
    
    // 2. Se il login ha successo (non lancia eccezioni), andiamo alla Dashboard
    router.push({ name: 'Dashboard' })
    
  } catch (error) {
    // 3. Gestione degli errori (es: server spento, o 400 Bad Request)
    if (error.response && error.response.status === 400) {
      errorMessage.value = 'Username non valido. Controlla i caratteri.'
    } else {
      errorMessage.value = 'Errore di connessione col server. Riprova più tardi.'
    }
  } finally {
    // 4. Qualsiasi cosa succeda, togliamo lo spinner di caricamento
    isLoading.value = false
  }
}
</script>

<style scoped>
/* Aggiungi qui CSS specifico se lo ritieni necessario, ma stiamo usando le classi di Bootstrap. */
.card {
  border-radius: 10px;
}
</style>