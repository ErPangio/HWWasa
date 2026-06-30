<!-- src/views/Dashboard.vue -->
<template>
  <div class="container mt-4">
    <div class="d-flex justify-content-between align-items-center mb-4">
      <h2>Conversazioni</h2>
      <div>
        <span class="me-3 text-muted">Ciao, {{ authStore.username }}!</span>
        <RouterLink to="/profile" class="btn btn-outline-secondary btn-sm me-2">👤 Profilo</RouterLink>
        <button class="btn btn-outline-danger btn-sm" @click="handleLogout">Logout</button>
      </div>
    </div>

    <div class="row mb-4">
      <div class="col-md-8">
        <div class="input-group">
          <input v-model="searchQuery" type="text" class="form-control" placeholder="Cerca utente per username...">
          <button class="btn btn-outline-primary" @click="startNewConversation">Nuova Chat</button>
        </div>
      </div>
      <div class="col-md-4 text-end">
        <button class="btn btn-success" @click="showNewGroupModal = true">+ Nuovo Gruppo</button>
      </div>
    </div>

    <LoadingSpinner :loading="isLoading" />
    <ErrorMsg v-if="errorMessage" :msg="errorMessage" />

    <div v-if="!isLoading && !errorMessage" class="list-group">
      <div v-if="conversations.length === 0" class="text-center text-muted p-4 border rounded">
        Nessuna conversazione trovata. Cerca un utente per iniziare a chattare!
      </div>
      <router-link
        v-for="conv in conversations"
        :key="conv.id"
        :to="{ name: 'Thread', params: { id: conv.id } }"
        class="list-group-item list-group-item-action d-flex align-items-center"
      >
        <div
          class="avatar bg-secondary text-white rounded-circle d-flex align-items-center justify-content-center me-3"
          style="width: 40px; height: 40px; overflow: hidden; flex-shrink: 0;"
        >
          <img
            v-if="conv.photo"
            :src="conv.photo"
            alt="foto"
            style="width: 100%; height: 100%; object-fit: cover;"
          >
          <span v-else>{{ getInitial(conv.name) }}</span>
        </div>
        <div class="flex-grow-1">
          <div class="d-flex justify-content-between">
            <h5 class="mb-1">{{ conv.name }} <span v-if="conv.isGroup" class="badge bg-info text-dark ms-2">Gruppo</span></h5>
            <small class="text-muted">{{ formatDate(conv.lastMessageDate) }}</small>
          </div>
          <p class="mb-1 text-truncate text-muted" style="max-width: 80%;">
            {{ getConversationPreview(conv.lastMessageText) }}
          </p>
        </div>
      </router-link>
    </div>

    <!-- MODALE NUOVO GRUPPO -->
    <div v-if="showNewGroupModal" class="modal d-block" style="background: rgba(0,0,0,0.5);">
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title">Crea Nuovo Gruppo</h5>
            <button class="btn-close" @click="showNewGroupModal = false" />
          </div>
          <div class="modal-body">
            <div class="mb-3">
              <label class="form-label">Nome del gruppo</label>
              <input
                v-model.trim="newGroupName"
                type="text"
                class="form-control"
                placeholder="es. Amici, Lavoro..."
              >
            </div>
            <div class="mb-3">
              <label class="form-label">Aggiungi membro (username)</label>
              <div class="input-group">
                <input
                  v-model.trim="newGroupMember"
                  type="text"
                  class="form-control"
                  placeholder="es. MarioRossi"
                >
                <button class="btn btn-outline-primary" @click="addGroupMember">Aggiungi</button>
              </div>
            </div>
            <div v-if="newGroupMembers.length > 0">
              <p class="fw-bold mb-1">Membri:</p>
              <div class="d-flex flex-wrap gap-2">
                <span
                  v-for="(m, i) in newGroupMembers"
                  :key="i"
                  class="badge bg-secondary d-flex align-items-center gap-1"
                >
                  {{ m.username }}
                  <button
                    class="btn-close btn-close-white"
                    style="font-size: 0.6rem;"
                    @click="removeGroupMember(i)"
                  />
                </span>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-secondary" @click="showNewGroupModal = false">Annulla</button>
            <button
              class="btn btn-success"
              :disabled="!newGroupName || newGroupMembers.length === 0 || isCreatingGroup"
              @click="createGroup"
            >
              {{ isCreatingGroup ? 'Creazione...' : 'Crea Gruppo' }}
            </button>
          </div>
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
import LoadingSpinner from '@/components/LoadingSpinner.vue'

const router = useRouter()
const authStore = useAuthStore()

const conversations = ref([])
const isLoading = ref(true)
const errorMessage = ref('')
const searchQuery = ref('')
const showNewGroupModal = ref(false)
const newGroupName = ref('')
const newGroupMember = ref('')
const newGroupMembers = ref([])
const isCreatingGroup = ref(false)

onMounted(async () => {
  await fetchConversations()
})

const fetchConversations = async () => {
  isLoading.value = true
  errorMessage.value = ''

  try {
    const response = await api.get('/conversations')
    conversations.value = Array.isArray(response.data?.conversations)
      ? response.data.conversations
      : []
  } catch (error) {
    console.error('Errore recupero conversazioni:', error)
    errorMessage.value = 'Impossibile caricare le conversazioni.'
    conversations.value = []
  } finally {
    isLoading.value = false
  }
}

const getConversationPreview = (preview) => {
  if (!preview) return 'Nessun messaggio'

  if (preview.startsWith('data:image/')) {
    return '📷 Foto'
  }

  try {
    const parsed = JSON.parse(preview)
    if (parsed.image) {
      return parsed.text ? `📷 ${parsed.text}` : '📷 Foto'
    }
  } catch {
    // non è JSON, continua come testo normale
  }

  return preview
}

const handleLogout = () => {
  authStore.logout()
  router.push({ name: 'Login' })
}

const startNewConversation = async () => {
  const targetUser = searchQuery.value.trim()
  if (!targetUser) return
  isLoading.value = true
  errorMessage.value = ''
  try {
    const response = await api.post('/conversations', {
      recipientUsername: targetUser
    })
    const newConvId = response.data.id
    searchQuery.value = ''
    router.push({ name: 'Thread', params: { id: newConvId } })
  } catch (error) {
    if (error.response && error.response.status === 404) {
      errorMessage.value = `Utente "${targetUser}" non trovato.`
    } else {
      errorMessage.value = 'Impossibile creare la conversazione.'
    }
  } finally {
    isLoading.value = false
  }
}

const addGroupMember = async () => {
  const m = newGroupMember.value.trim()
  if (!m) return
  try {
    const res = await api.get('/users', { params: { username: m } })
    const found = res.data
    if (!found) {
      alert(`Utente "${m}" non trovato.`)
      return
    }
    if (newGroupMembers.value.find(existing => existing.username === (found.username || m))) {
      alert(`"${m}" è già nella lista.`)
      return
    }
    newGroupMembers.value.push({ username: found.username || m, id: found.id })
  } catch (error) {
    alert("Errore nella ricerca dell'utente.")
  }
  newGroupMember.value = ''
}

const removeGroupMember = (index) => {
  newGroupMembers.value.splice(index, 1)
}

const createGroup = async () => {
  if (!newGroupName.value || newGroupMembers.value.length === 0) return
  isCreatingGroup.value = true
  try {
    const response = await api.post('/conversations', {
      groupName: newGroupName.value,
      isGroup: true
    })
    const groupId = response.data.id
    for (const member of newGroupMembers.value) {
      console.log('Aggiungo membro:', member)
      await api.post(`/conversations/${groupId}/members`, { name: member.username })
    }
    showNewGroupModal.value = false
    newGroupName.value = ''
    newGroupMembers.value = []
    newGroupMember.value = ''
    await fetchConversations()
    router.push({ name: 'Thread', params: { id: groupId } })
  } catch (error) {
    alert('Errore nella creazione del gruppo.')
    console.error(error)
  } finally {
    isCreatingGroup.value = false
  }
}

const getInitial = (name) => {
  return name && name.length > 0 ? name.charAt(0).toUpperCase() : '?'
}

const formatDate = (isoString) => {
  if (!isoString) return ''
  return new Date(isoString).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}
</script>

<style scoped>
.avatar {
  font-weight: bold;
  font-size: 1.2rem;
}
</style>