<!-- src/views/Profile.vue -->
<template>
  <div class="container mt-4" style="max-width: 500px;">

    <div class="d-flex align-items-center mb-4 pb-3 border-bottom">
      <button class="btn btn-outline-secondary me-3" @click="goBack">← Indietro</button>
      <h4 class="mb-0">Il mio profilo</h4>
    </div>

    <!-- AVATAR ATTUALE -->
    <div class="text-center mb-4">
      <div
        class="rounded-circle d-flex align-items-center justify-content-center mx-auto mb-2 bg-secondary text-white"
        style="width: 80px; height: 80px; font-size: 2rem; overflow: hidden;"
      >
        <img
          v-if="currentPhoto"
          :src="currentPhoto"
          alt="foto profilo"
          style="width: 100%; height: 100%; object-fit: cover;"
        />
        <span v-else>{{ authStore.username ? authStore.username[0].toUpperCase() : '?' }}</span>
      </div>
      <p class="text-muted mb-0">{{ authStore.username }}</p>
    </div>

    <!-- SEZIONE CAMBIO USERNAME -->
    <div class="card mb-4">
      <div class="card-header fw-bold">Cambia Username</div>
      <div class="card-body">
        <div class="mb-3">
          <label class="form-label">Nuovo username</label>
          <input
            type="text"
            class="form-control"
            v-model.trim="newUsername"
            placeholder="es. MarioRossi"
            minlength="3"
            maxlength="16"
          />
          <div class="form-text">Min 3, max 16 caratteri. Solo lettere, numeri e _</div>
        </div>
        <button
          class="btn btn-primary"
          @click="changeUsername"
          :disabled="!newUsername || isLoadingUsername"
        >
          {{ isLoadingUsername ? 'Salvataggio...' : 'Salva Username' }}
        </button>
        <div v-if="usernameMsg" class="mt-2" :class="usernameError ? 'text-danger' : 'text-success'">
          {{ usernameMsg }}
        </div>
      </div>
    </div>

    <!-- SEZIONE CAMBIO FOTO -->
    <div class="card mb-4">
      <div class="card-header fw-bold">Cambia Foto Profilo</div>
      <div class="card-body">
        <div class="mb-3">
          <label class="form-label">Seleziona immagine</label>
          <input
            type="file"
            class="form-control"
            accept="image/*"
            @change="onPhotoSelected"
          />
          <div class="form-text">Formati supportati: JPG, PNG, GIF</div>
        </div>
        <button
          class="btn btn-primary"
          @click="changePhoto"
          :disabled="!selectedPhoto || isLoadingPhoto"
        >
          {{ isLoadingPhoto ? 'Caricamento...' : 'Carica Foto' }}
        </button>
        <div v-if="photoMsg" class="mt-2" :class="photoError ? 'text-danger' : 'text-success'">
          {{ photoMsg }}
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import api from '../services/api'

const router = useRouter()
const authStore = useAuthStore()

// Stato cambio username
const newUsername = ref('')
const isLoadingUsername = ref(false)
const usernameMsg = ref('')
const usernameError = ref(false)

// Stato cambio foto
const selectedPhoto = ref(null)
const currentPhoto = ref(null)
const isLoadingPhoto = ref(false)
const photoMsg = ref('')
const photoError = ref(false)

// Cambio username
const changeUsername = async () => {
  if (!newUsername.value) return
  isLoadingUsername.value = true
  usernameMsg.value = ''
  try {
    await api.put(`/users/${authStore.identifier}`, {
      username: newUsername.value
    })
    // Aggiorna lo store con il nuovo username
    authStore.username = newUsername.value
    localStorage.setItem('username', newUsername.value)
    usernameMsg.value = 'Username aggiornato con successo!'
    usernameError.value = false
    newUsername.value = ''
  } catch (error) {
    usernameMsg.value = 'Errore durante il cambio username.'
    usernameError.value = true
  } finally {
    isLoadingUsername.value = false
  }
}

// Selezione foto
const onPhotoSelected = (event) => {
  selectedPhoto.value = event.target.files[0] || null
}

// Cambio foto profilo
const changePhoto = async () => {
  if (!selectedPhoto.value) return
  isLoadingPhoto.value = true
  photoMsg.value = ''
  try {
    const formData = new FormData()
    const arrayBuffer = await selectedPhoto.value.arrayBuffer()
    await api.put(`/users/${authStore.identifier}/photo`, arrayBuffer, {
      headers: { 'Content-Type': selectedPhoto.value.type || 'image/jpeg' }
    })
    // Mostra l'anteprima della nuova foto
    const reader = new FileReader()
    reader.onload = (e) => { currentPhoto.value = e.target.result }
    reader.readAsDataURL(selectedPhoto.value)
    photoMsg.value = 'Foto aggiornata con successo!'
    await loadProfile()
    photoError.value = false
    selectedPhoto.value = null
  } catch (error) {
    photoMsg.value = 'Errore durante il caricamento della foto.'
    photoError.value = true
  } finally {
    isLoadingPhoto.value = false
  }
}

const loadProfile = async () => {
  try {
    const response = await api.get(`/users/${authStore.identifier}`)
    if (response.data.photo) {
      currentPhoto.value = response.data.photo
    }
  } catch (error) {
    console.error('Errore caricamento profilo:', error)
  }
}

onMounted(async () => {
  await loadProfile()
})

const goBack = () => router.push({ name: 'Dashboard' })
</script>