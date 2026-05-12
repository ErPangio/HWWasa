<!-- src/views/Thread.vue -->
<template>
  <div class="container mt-4 d-flex flex-column" style="height: 85vh;">

    <!-- HEADER -->
    <div class="d-flex align-items-center mb-3 pb-3 border-bottom">
      <button class="btn btn-outline-secondary me-3" @click="goBack">← Indietro</button>
      <h4 class="mb-0">{{ conversationName || '...' }}</h4>
    </div>

    <LoadingSpinner v-if="isLoading" />
    <ErrorMsg v-if="errorMessage" :msg="errorMessage" />

    <!-- AREA MESSAGGI -->
    <div class="flex-grow-1 overflow-auto mb-3 p-3 bg-light rounded border" id="messages-container">
      <div v-if="messages.length === 0 && !isLoading" class="text-center text-muted mt-5">
        Nessun messaggio. Scrivi tu il primo!
      </div>

      <div
        v-for="msg in messages"
        :key="msg.id"
        class="mb-3 d-flex"
        :class="msg.senderId === authStore.identifier ? 'flex-column align-items-end' : 'flex-row align-items-start'"
      >
        <!-- Avatar mittente (solo messaggi ricevuti) -->
        <div
          v-if="msg.senderId !== authStore.identifier"
          class="rounded-circle d-flex align-items-center justify-content-center me-2 flex-shrink-0 bg-secondary text-white overflow-hidden"
          style="width: 32px; height: 32px; font-size: 0.75rem;"
        >
          <img
            v-if="memberPhotos[msg.senderId]"
            :src="memberPhotos[msg.senderId]"
            style="width: 100%; height: 100%; object-fit: cover;"
          />
          <span v-else>{{ msg.senderUsername ? msg.senderUsername[0].toUpperCase() : '?' }}</span>
</div>
        <!-- Contenuto messaggio -->
        <div
          class="d-flex flex-column"
          :class="msg.senderId === authStore.identifier ? 'align-items-end' : 'align-items-start'"
        >
          <!-- BUBBLE MESSAGGIO -->
          <div
            class="p-2 rounded text-white shadow-sm bubble"
            :class="msg.senderId === authStore.identifier ? 'bg-primary' : 'bg-secondary'"
            style="max-width: 75%;"
          >
            <!-- Nome mittente (solo messaggi ricevuti) -->
            <small v-if="msg.senderId !== authStore.identifier" class="d-block fw-bold text-warning mb-1">
              {{ msg.senderUsername || 'Utente' }}
            </small>

            <!-- Testo -->
            <span>{{ msg.content }}</span>

            <!-- Indicatore "inoltrato" -->
            <div v-if="msg.type === 'forwarded'" style="font-size: 0.70rem; opacity: 0.7;">
              ↩ Inoltrato
            </div>

            <!-- Orario e spunte -->
            <div class="text-end mt-1" style="font-size: 0.70rem; opacity: 0.8;">
              {{ formatDate(msg.timestamp) }}
              <span v-if="msg.senderId === authStore.identifier" class="ms-1">
                <span v-if="msg.status === 'read'">✓✓</span>
                <span v-else>✓</span>
              </span>
            </div>

            <!-- AZIONI (appaiono al hover tramite CSS) -->
            <div class="msg-actions d-flex gap-1 mt-1" @click.stop>
              <button class="btn btn-sm btn-light py-0 px-1" @click.stop="toggleReactionPicker(msg.id)" title="Reagisci">😀</button>
              <button class="btn btn-sm btn-light py-0 px-1" @click.stop="openForwardModal(msg)" title="Inoltra">↩</button>
              <button
                v-if="msg.senderId === authStore.identifier"
                class="btn btn-sm btn-danger py-0 px-1"
                @click.stop="deleteMessage(msg.id)"
                title="Elimina"
              >🗑</button>
            </div>
          </div>
          <!-- fine BUBBLE -->

          <!-- EMOJI PICKER -->
          <div
            v-if="activeReactionMsgId === msg.id"
            class="bg-white border rounded p-2 mt-1 d-flex gap-2 shadow-sm"
            @click.stop
          >
            <span
              v-for="emoji in availableEmojis"
              :key="emoji.value"
              style="cursor: pointer; font-size: 1.3rem;"
              @click.stop="sendReaction(msg.id, emoji.label)"
            >{{ emoji.label }}</span>
          </div>

          <!-- REACTIONS ESISTENTI -->
          <div
            v-if="msg.reactions && msg.reactions.length > 0"
            class="bg-white border rounded px-2 py-1 mt-1 d-flex flex-wrap gap-1"
            style="font-size: 0.85rem; width: fit-content;"
          >
            <span v-for="(reaction, i) in msg.reactions" :key="i">
              {{ reaction.emoji }} <small class="text-muted">{{ reaction.username }}</small>
            </span>
          </div>

        </div>
        <!-- fine Contenuto messaggio -->

      </div>
      <!-- fine v-for -->

    </div>
    <!-- fine AREA MESSAGGI -->

    <!-- FORM INVIO MESSAGGIO -->
    <form @submit.prevent="sendMessage" class="d-flex mt-auto">
      <input
        type="text"
        class="form-control me-2"
        placeholder="Scrivi un messaggio..."
        v-model.trim="newMessage"
        required
        :disabled="isSending"
      >
      <button type="submit" class="btn btn-primary" :disabled="isSending || !newMessage">
        {{ isSending ? '...' : 'Invia' }}
      </button>
    </form>

    <!-- MODALE FORWARD -->
    <div v-if="showForwardModal" class="modal d-block" style="background: rgba(0,0,0,0.5);">
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title">Inoltra messaggio</h5>
            <button class="btn-close" @click="showForwardModal = false"></button>
          </div>
          <div class="modal-body">
            <p class="text-muted">Messaggio: <em>"{{ msgToForward?.content }}"</em></p>
            <label class="form-label">ID Conversazione di destinazione</label>
            <input
              type="text"
              class="form-control"
              v-model="forwardTargetId"
              placeholder="Incolla qui l'UUID della conversazione"
            />
            <div class="form-text">Puoi trovare l'ID nell'URL quando sei dentro una chat.</div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-secondary" @click="showForwardModal = false">Annulla</button>
            <button class="btn btn-primary" @click="forwardMessage" :disabled="!forwardTargetId">Inoltra</button>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import api from '../services/api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const conversationId = route.params.id

const conversationName = ref('')
const messages = ref([])
const memberPhotos = ref({})
const isLoading = ref(true)
const isSending = ref(false)
const errorMessage = ref('')
const newMessage = ref('')

const activeReactionMsgId = ref(null)
const availableEmojis = [
  { label: '👍', value: 'like' },
  { label: '❤️', value: 'heart' },
  { label: '😂', value: 'laugh' },
  { label: '😮', value: 'wow' },
  { label: '😢', value: 'sad' },
  { label: '🔥', value: 'fire' },
]

const showForwardModal = ref(false)
const msgToForward = ref(null)
const forwardTargetId = ref('')

onMounted(async () => {
  await fetchThread()
})

const fetchThread = async () => {
  isLoading.value = true
  errorMessage.value = ''
  try {
    const response = await api.get(`/conversations/${conversationId}`)
    conversationName.value = response.data.name || 'Chat'
    messages.value = response.data.messages || []
    // Costruisce la mappa userId → foto dai membri della conversazione
    const members = response.data.members || []
    const photoMap = {}
    for (const member of members) {
      if (member.photo) {
        photoMap[member.id] = member.photo
      }
    }
    memberPhotos.value = photoMap
    scrollToBottom()
  } catch (error) {
    if (error.response && error.response.status === 404) {
      conversationName.value = conversationId
      messages.value = []
    } else {
      errorMessage.value = 'Impossibile caricare i messaggi.'
    }
  } finally {
    isLoading.value = false
  }
}

const sendMessage = async () => {
  if (!newMessage.value) return
  isSending.value = true
  try {
    await api.post(`/conversations/${conversationId}/messages`, {
      content: newMessage.value,
      type: 'text'
    })
    newMessage.value = ''
    await fetchThread()
  } catch (error) {
    alert('Impossibile inviare il messaggio.')
  } finally {
    isSending.value = false
  }
}

const deleteMessage = async (messageId) => {
  if (!confirm('Sei sicuro di voler eliminare questo messaggio?')) return
  try {
    await api.delete(`/conversations/${conversationId}/messages/${messageId}`)
    messages.value = messages.value.filter(m => m.id !== messageId)
  } catch (error) {
    alert('Impossibile eliminare il messaggio.')
  }
}

const toggleReactionPicker = (messageId) => {
  activeReactionMsgId.value = activeReactionMsgId.value === messageId ? null : messageId
}

const sendReaction = async (messageId, reactionValue) => {
  activeReactionMsgId.value = null
  try {
    await api.put(
      `/conversations/${conversationId}/messages/${messageId}/reactions/${reactionValue}`,
      { reaction: reactionValue }
    )
    await fetchThread()
  } catch (error) {
    console.error('Errore reaction:', error)
    alert('Impossibile aggiungere la reaction.')
  }
}

const openForwardModal = (msg) => {
  msgToForward.value = msg
  forwardTargetId.value = ''
  showForwardModal.value = true
}

const forwardMessage = async () => {
  if (!forwardTargetId.value || !msgToForward.value) return
  try {
    await api.post(
      `/conversations/${conversationId}/messages/${msgToForward.value.id}/forward`,
      { targetConversationId: forwardTargetId.value }
    )
    showForwardModal.value = false
    alert('Messaggio inoltrato con successo!')
  } catch (error) {
    alert('Impossibile inoltrare il messaggio.')
  }
}

const goBack = () => router.push({ name: 'Dashboard' })

const formatDate = (isoString) => {
  if (!isoString) return ''
  return new Date(isoString).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

const scrollToBottom = async () => {
  await nextTick()
  const container = document.getElementById('messages-container')
  if (container) container.scrollTop = container.scrollHeight
}
</script>

<style scoped>
.msg-actions {
  opacity: 0;
  transition: opacity 0.2s;
}
.bubble:hover .msg-actions {
  opacity: 1;
}
</style>