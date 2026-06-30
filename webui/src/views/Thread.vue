<!-- src/views/Thread.vue -->
<template>
  <div class="container mt-4 d-flex flex-column" style="height: 85vh; min-height: 0;">
    <!-- HEADER -->
    <div class="d-flex align-items-center mb-3 pb-3 border-bottom">
      <button class="btn btn-outline-secondary me-3" @click="goBack">← Indietro</button>
      <!-- Avatar conversazione -->
      <div
        class="rounded-circle d-flex align-items-center justify-content-center me-2 bg-secondary text-white flex-shrink-0 overflow-hidden"
        style="width: 40px; height: 40px; font-size: 1rem;"
      >
        <img
          v-if="conversationPhoto"
          :src="conversationPhoto"
          style="width: 100%; height: 100%; object-fit: cover;"
        >
        <span v-else>{{ conversationName ? conversationName[0].toUpperCase() : '?' }}</span>
      </div>
      <h4 class="mb-0 flex-grow-1">{{ conversationName || '...' }}</h4>
      <button v-if="isGroup" class="btn btn-outline-info btn-sm" @click="showGroupInfo = true">ℹ️ Info Gruppo</button>
    </div>

    <LoadingSpinner :loading="isLoading" />
    <ErrorMsg v-if="errorMessage" :msg="errorMessage" />

    <!-- AREA MESSAGGI -->
    <div
      v-if="!isLoading && !errorMessage"
      ref="messagesContainer"
      class="flex-grow-1 overflow-auto mb-3 p-3 bg-light rounded border"
      style="min-height: 0;"
    >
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
          >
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
            style="max-width: 50%; min-width: 120px; word-break: break-word; overflow-wrap: anywhere; white-space: pre-wrap;"
          >
            <!-- Indicatore "inoltrato" -->
            <div v-if="msg.type === 'forwarded'" style="font-size: 0.70rem; opacity: 0.7;">
              ↩ Inoltrato
            </div>

            <!-- Nome mittente (solo messaggi ricevuti) -->
            <small v-if="msg.senderId !== authStore.identifier" class="d-block fw-bold text-warning mb-1">
              {{ msg.senderUsername || 'Utente' }}
            </small> 

            <!-- Messaggio citato (reply) -->
            <div
              v-if="msg.replyTo"
              class="border-start border-warning ps-2 mb-1 opacity-75"
              style="font-size: 0.8rem; border-left-width: 3px !important;"
            >
              <small class="text-warning">↩ In risposta a {{ messages.find(m => m.id === msg.replyTo)?.senderUsername || 'qualcuno' }} : </small>
              <div class="text-white-50">
                {{
                  messages.find(m => m.id === msg.replyTo)?.type === 'photo'
                    ? '📷 Foto'
                    : (messages.find(m => m.id === msg.replyTo)?.content || '...')
                }}
              </div>
            </div>
            <!-- Testo / modifica -->
            <div v-if="editingMsgId === msg.id" class="w-100" @click.stop>
              <input
                v-model="editingContent"
                type="text"
                class="form-control form-control-sm mb-2"
                @keyup.enter="saveEdit(msg)"
                @keyup.esc="cancelEdit"
              >
              <div class="d-flex gap-2 justify-content-end">
                <button class="btn btn-light btn-sm" @click.stop="saveEdit(msg)">
                  Salva
                </button>
                <button class="btn btn-outline-light btn-sm" @click.stop="cancelEdit">
                  Annulla
                </button>
              </div>
            </div>

            <!-- Contenuto messaggio -->
            <template v-else>
              <template v-if="msg.type === 'photo'">
                <img
                  :src="parsePhotoContent(msg.content).image"
                  alt="Foto inviata"
                  class="img-fluid rounded"
                  style="max-width: 240px; max-height: 240px; object-fit: cover;"
                >
                <div
                  v-if="parsePhotoContent(msg.content).text"
                  class="mt-2 text-white"
                  style="white-space: pre-wrap;"
                >
                  {{ parsePhotoContent(msg.content).text }}
                </div>
              </template>

              <span v-else>{{ msg.content }}</span>
            </template>

            <!-- Orario e spunte -->
            <div class="text-end mt-1" style="font-size: 0.70rem; opacity: 0.8;">
              {{ formatDate(msg.timestamp) }}
              <span v-if="msg.senderId === authStore.identifier" class="ms-1">
                <span v-if="msg.status === 'read'">✓✓</span>
                <span v-else>✓</span>
              </span>
            </div>

            <!-- MENU A TENDINA -->
            <div class="position-relative" @click.stop>
              <button
                class="btn btn-sm btn-light py-0 px-1 msg-actions"
                title="Azioni"
                @click.stop="toggleMenu(msg.id)"
              >
                ⋮
              </button>
              <div
                v-if="activeMenuMsgId === msg.id"
                class="position-absolute bg-white border rounded shadow-sm py-1"
                style="min-width: 140px; z-index: 100;"
                :style="msg.senderId === authStore.identifier ? 'right: 0;' : 'left: 0;'"
              >
                <button
                  class="dropdown-item d-flex align-items-center gap-2 px-3 py-1 text-primary"
                  @click.stop="toggleReactionPicker(msg.id); toggleMenu(null)"
                >
                  😀 Reagisci
                </button>
                <button
                  class="dropdown-item d-flex align-items-center gap-2 px-3 py-1 text-primary"
                  @click.stop="replyToMessage(msg); toggleMenu(null)"
                >
                  💬 Rispondi
                </button>
                <button
                  class="dropdown-item d-flex align-items-center gap-2 px-3 py-1 text-primary"
                  @click.stop="openForwardModal(msg); toggleMenu(null)"
                >
                  ↪️ Inoltra
                </button>
                
                <div v-if="msg.senderId === authStore.identifier">
                  <hr class="my-1">
                  <button
                    class="dropdown-item d-flex align-items-center gap-2 px-3 py-1 text-danger"
                    @click.stop="deleteMessage(msg.id); toggleMenu(null)"
                  >
                    🗑 Elimina
                  </button>
                  <button
                    class="dropdown-item d-flex align-items-center gap-2 px-3 py-1 text-danger"
                    @click.stop="startEdit(msg); toggleMenu(null)"
                  >
                    ✏️ Modifica
                  </button>
                </div>
              </div>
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

          <div
            v-if="msg.reactions && msg.reactions.length > 0"
            class="bg-white border rounded px-2 py-1 mt-1 d-flex flex-wrap gap-1"
            style="font-size: 0.85rem; width: fit-content;"
            @click.stop
          >
            <template v-for="reaction in msg.reactions" :key="reaction.id">
              <button
                v-if="reaction.userId === authStore.identifier"
                type="button"
                class="btn btn-sm p-0 border-0 bg-transparent"
                style="cursor: pointer; margin-right: 4px;"
                title="Clicca per rimuovere"
                @click.stop.prevent="removeReaction(msg.id, reaction.emoji)"
              >
                {{ reaction.emoji }} {{ reaction.username }}
              </button>

              <span
                v-else
                class="btn btn-sm p-0 border-0 bg-transparent"
                style="cursor: default; margin-right: 4px;"
              >
                {{ reaction.emoji }} {{ reaction.username }}
              </span>
            </template>
          </div>
        </div>
        <!-- fine Contenuto messaggio -->
      </div>
      <!-- fine v-for -->
    </div>
    <!-- Banner reply attiva -->
    <div v-if="replyingTo" class="d-flex align-items-center bg-light border rounded px-3 py-2 mb-2">
      <span class="text-muted me-2" style="font-size: 0.85rem;">
        ↩ Risposta a <strong>{{ replyingTo.senderId === authStore.identifier ? 'Me stesso' : (replyingTo.senderUsername || 'qualcuno') }}</strong>:
      </span>
      <button class="btn btn-sm btn-outline-secondary ms-auto py-0" @click="replyingTo = null">✕</button>
    </div>
    <!-- fine AREA MESSAGGI -->

    <!-- FORM INVIO MESSAGGIO -->
    <form class="mt-auto" @submit.prevent="sendMessage">
      <div v-if="selectedPhotoPreview" class="mb-2 p-2 border rounded bg-light">
        <img
          :src="selectedPhotoPreview"
          alt="Anteprima foto"
          class="img-fluid rounded mb-2"
          style="max-width: 140px; max-height: 140px; object-fit: cover;"
        >
        <div>
          <button
            type="button"
            class="btn btn-sm btn-outline-danger"
            :disabled="isSending || (!newMessage && !selectedPhotoPreview)"
            @click="clearSelectedPhoto"
          >
            Rimuovi foto
          </button>
        </div>
      </div>

      <div class="d-flex">
        <textarea
          ref="messageInput"
          v-model="newMessage"
          class="form-control me-2"
          placeholder="Scrivi un messaggio..."
          :disabled="isSending"
          rows="1"
          style="resize: none; overflow-y: hidden; max-height: 130px; line-height: 1.5; transition: height 0.1s ease;"
          @input="autoResize"
          @keydown.enter.exact.prevent="sendMessage"
          @keydown.enter.shift.exact="() => {}"
        />

        <button
          type="button"
          class="btn btn-outline-secondary me-2"
          :disabled="isSending"
          title="Aggiungi foto"
          @click="openPhotoPicker"
        >
          📷
        </button>

        <input
          ref="photoInput"
          type="file"
          accept="image/*"
          class="d-none"
          @change="onPhotoSelected"
        >

        <button
          type="submit"
          class="btn btn-primary"
          :disabled="isSending || (!newMessage && !selectedPhotoPreview)"
        >
          <span v-if="!isSending">Invia</span>
          <LoadingSpinner :loading="isSending" />
        </button>
      </div>
    </form>

    <!-- MODALE FORWARD -->
    <div v-if="showForwardModal" class="modal d-block" style="background: rgba(0,0,0,0.5);">
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title">Inoltra messaggio</h5>
            <button class="btn-close" @click="showForwardModal = false" />
          </div>
          <div class="modal-body">
            <p class="text-muted mb-3">
              Seleziona la conversazione di destinazione:
            </p>

            <!-- Lista conversazioni -->
            <div
              v-if="availableConversations.length === 0"
              class="text-muted text-center py-3"
            >
              Nessuna altra conversazione disponibile.
            </div>

            <div
              v-for="conv in availableConversations"
              :key="conv.id"
              class="d-flex align-items-center p-2 rounded mb-1 border"
              :class="forwardTargetId === conv.id ? 'border-primary bg-primary bg-opacity-10' : 'border-light'"
              style="cursor: pointer;"
              @click="forwardTargetId = conv.id"
            >
              <!-- Avatar -->
              <div
                class="rounded-circle bg-secondary text-white d-flex align-items-center justify-content-center me-2 flex-shrink-0 overflow-hidden"
                style="width: 36px; height: 36px; font-size: 0.8rem;"
              >
                <img
                  v-if="conv.photo"
                  :src="conv.photo"
                  style="width: 100%; height: 100%; object-fit: cover;"
                >
                <span v-else>{{ conv.name ? conv.name[0].toUpperCase() : '?' }}</span>
              </div>

              <!-- Nome + badge gruppo -->
              <div class="flex-grow-1">
                <span class="fw-semibold">{{ conv.name }}</span>
                <span v-if="conv.isGroup" class="badge bg-info text-dark ms-2" style="font-size: 0.65rem;">Gruppo</span>
              </div>

              <!-- Spunta se selezionato -->
              <span v-if="forwardTargetId === conv.id" class="text-primary fw-bold">✓</span>
            </div>
          </div>

          <div class="modal-footer">
            <button class="btn btn-secondary" @click="showForwardModal = false">Annulla</button>
            <button
              class="btn btn-primary"
              :disabled="!forwardTargetId"
              @click="forwardMessage"
            >
              Inoltra
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- MODALE INFO GRUPPO -->
    <div v-if="showGroupInfo" class="modal d-block" style="background: rgba(0,0,0,0.5);">
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title">Info Gruppo: {{ conversationName }}</h5>
            <button class="btn-close" @click="showGroupInfo = false" />
          </div>
          <div class="modal-body">
            <h6 class="fw-bold mb-2">Membri ({{ groupMembers.length }})</h6>
            <ul class="list-group mb-3">
              <li
                v-for="member in groupMembers" :key="member.id" 
                class="list-group-item d-flex justify-content-between align-items-center"
              >
                <div class="d-flex align-items-center gap-2">
                  <div
                    class="rounded-circle bg-secondary text-white d-flex align-items-center justify-content-center"
                    style="width:32px;height:32px;overflow:hidden;font-size:0.75rem;"
                  >
                    <img v-if="member.photo" :src="member.photo" style="width:100%;height:100%;object-fit:cover;">
                    <span v-else>{{ member.username ? member.username[0].toUpperCase() : '?' }}</span>
                  </div>
                  <span>{{ member.username }}</span>
                  <span v-if="member.id === authStore.identifier" class="badge bg-primary">Tu</span>
                </div>
                <button
                  v-if="member.id !== authStore.identifier"
                  class="btn btn-sm btn-outline-danger"
                  @click="removeMember(member.id)"
                >
                  Rimuovi
                </button>
              </li>
            </ul>
            <h6 class="fw-bold mb-2">Aggiungi membro</h6>
            <div class="input-group mb-3">
              <input v-model.trim="newMemberUsername" type="text" class="form-control" placeholder="Username...">
              <button class="btn btn-outline-primary" @click="addMember">Aggiungi</button>
            </div>
            <hr>
            <!-- Cambia nome gruppo -->
            <hr>
            <h6 class="fw-bold mb-2">Cambia nome gruppo</h6>
            <div class="input-group mb-3">
              <input
                v-model.trim="newGroupName"
                type="text"
                class="form-control"
                :placeholder="conversationName"
              >
              <button class="btn btn-outline-secondary" @click="updateGroupName">Salva</button>
            </div>

            <!-- Cambia foto gruppo -->
            <h6 class="fw-bold mb-2">Cambia foto gruppo</h6>
            <div class="mb-3">
              <input
                type="file"
                class="form-control"
                accept="image/*"
                @change="onGroupPhotoSelected"
              >
            </div>
            <button
              class="btn btn-outline-secondary w-100 mb-3"
              :disabled="!newGroupPhoto"
              @click="updateGroupPhoto"
            >
              📷 Carica foto gruppo
            </button>
            <button class="btn btn-danger w-100" @click="leaveGroup">🚪 Lascia il gruppo</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import api from '../services/api'
import LoadingSpinner from '@/components/LoadingSpinner.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const conversationId = route.params.id

const conversationName = ref('')
const conversationPhoto = ref(null)
const messages = ref([])
const memberPhotos = ref({})
const isLoading = ref(true)
const isSending = ref(false)
const errorMessage = ref('')
const newMessage = ref('')
const replyingTo = ref(null) 
const photoInput = ref(null)
const selectedPhoto = ref(null)
const selectedPhotoPreview = ref('')
const messagesContainer = ref(null)
const wasNearBottom = ref(true)

const activeReactionMsgId = ref(null)
const activeMenuMsgId = ref(null)
const editingMsgId = ref(null)
const editingContent = ref('')

const availableConversations = ref([])
const messageInput = ref(null)

const toggleMenu = (msgId) => {
  activeMenuMsgId.value = activeMenuMsgId.value === msgId ? null : msgId
}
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

const isGroup = ref(false)
const groupMembers = ref([])
const showGroupInfo = ref(false)
const newGroupName = ref('')
const newGroupPhoto = ref(null)
const newMemberUsername = ref('')

let pollingInterval = null
  onMounted(async () => {
  await fetchThread(true, false)
  await scrollToBottom()
  pollingInterval = setInterval(() => fetchThread(false, false), 3000)
})
  onUnmounted(() => {
            clearInterval(pollingInterval)
})    

const fetchThread = async (showSpinner = true, forceScrollBottom = false) => {
  if (showSpinner) isLoading.value = true
  errorMessage.value = ''

  wasNearBottom.value = isNearBottom()

  try {
    const response = await api.get(`/conversations/${conversationId}`)
    conversationName.value = response.data.name || 'Chat'

    if (response.data.isGroup) {
      conversationPhoto.value = response.data.photo || null
    } else {
      const members = response.data.members || []
      const other = members.find(m => m.id !== authStore.identifier)
      conversationPhoto.value = other?.photo || null
    }

    // Fetch messages explicitly using the dedicated endpoint to satisfy the OpenAPI requirement
    const messagesResponse = await api.get(`/conversations/${conversationId}/messages`)
    messages.value = messagesResponse.data || []

    const unreadIncomingMessages = messages.value.filter(msg =>
      msg.senderId !== authStore.identifier && msg.status !== 'read'
    )

    await Promise.all(
      unreadIncomingMessages.map(msg =>
        api.put(`/conversations/${conversationId}/messages/${msg.id}/status`, {
          status: 'read'
        }).catch(err => {
          console.error(`Errore aggiornamento status messaggio ${msg.id}:`, err)
        })
      )
    )

    if (unreadIncomingMessages.length > 0) {
      messages.value = messages.value.map(msg =>
        msg.senderId !== authStore.identifier
          ? { ...msg, status: 'read' }
          : msg
      )
    }

    const members = response.data.members || []
    const photoMap = {}
    for (const member of members) {
      if (member.photo) {
        photoMap[member.id] = member.photo
      }
    }

    memberPhotos.value = photoMap
    isGroup.value = response.data.isGroup || false
    groupMembers.value = response.data.members || []

    if (forceScrollBottom || wasNearBottom.value) {
      await scrollToBottom()
    }
  } catch (error) {
    if (error.response && error.response.status === 404) {
      conversationName.value = conversationId
      messages.value = []
    } else {
      errorMessage.value = 'Impossibile caricare i messaggi.'
    }
  } finally {
    if (showSpinner) isLoading.value = false
  }
}

const sendMessage = async () => {
  const text = newMessage.value.trim()

  console.log('=== SEND MESSAGE DEBUG ===')
  console.log('text:', text)
  console.log('selectedPhotoPreview exists:', !!selectedPhotoPreview.value)
  console.log('selectedPhotoPreview:', selectedPhotoPreview.value)

  if (!text && !selectedPhotoPreview.value) {
    console.log('STOP: né testo né foto')
    return
  }

  isSending.value = true

  try {
    if (selectedPhotoPreview.value) {
      const payload = {
      content: JSON.stringify({
        image: selectedPhotoPreview.value,
        text: text
      }),
        type: 'photo',
        replyTo: replyingTo.value?.id || null
      }

      console.log('PHOTO PAYLOAD:', payload)

      const response = await api.post(`/conversations/${conversationId}/messages`, payload)
      console.log('PHOTO RESPONSE:', response.data)

      clearSelectedPhoto()
    } else {
      const payload = {
        content: text,
        type: 'text',
        replyTo: replyingTo.value?.id || null
      }

      console.log('TEXT PAYLOAD:', payload)

      const response = await api.post(`/conversations/${conversationId}/messages`, payload)
      console.log('TEXT RESPONSE:', response.data)
    }

    newMessage.value = ''
    // reset altezza textarea
    await nextTick()
    if (messageInput.value) {
      messageInput.value.style.height = 'auto'
      messageInput.value.style.overflowY = 'hidden'
    }
    replyingTo.value = null
    await fetchThread(false, false)
    await nextTick()
    await scrollToBottom()
    
  } catch (error) {
    console.error('SEND ERROR full:', error)
    console.error('SEND ERROR status:', error?.response?.status)
    console.error('SEND ERROR data:', error?.response?.data)
    alert(`Impossibile inviare il messaggio (${error?.response?.status || 'errore'})`)
  } finally {
    isSending.value = false
  }
}

const replyToMessage = (msg) => {
  replyingTo.value = msg
}

const startEdit = (msg) => {
  editingMsgId.value = msg.id
  editingContent.value = msg.content
  activeMenuMsgId.value = null
}

const cancelEdit = () => {
  editingMsgId.value = null
  editingContent.value = ''
}

const saveEdit = async (msg) => {
  const content = editingContent.value.trim()
  if (!content) return

  try {
    await api.patch(`/conversations/${conversationId}/messages/${msg.id}`, {
      content: content
    })

    cancelEdit()
    await fetchThread()
  } catch (error) {
    alert('Impossibile modificare il messaggio.')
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
    await api.post(
      `/conversations/${conversationId}/messages/${messageId}/reactions`,
      { reaction: reactionValue }
    )
    await fetchThread()
  } catch (error) {
    console.error('Errore reaction:', error)
    alert('Impossibile aggiungere la reaction.')
  }
}

const removeReaction = async (messageId, reactionValue) => {
  try {
    await api.delete(`/conversations/${conversationId}/messages/${messageId}/reactions`,
      { data: { reaction: reactionValue } })
    await fetchThread()
  } catch (error) {
    console.error('Errore rimozione reazione:', error)
  }
}

const openPhotoPicker = () => {
  photoInput.value?.click()
}

const onPhotoSelected = (event) => {
  const file = event.target.files?.[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = () => {
    selectedPhoto.value = file
    selectedPhotoPreview.value = reader.result
  }
  reader.readAsDataURL(file)
}

const clearSelectedPhoto = () => {
  selectedPhoto.value = null
  selectedPhotoPreview.value = ''
  if (photoInput.value) {
    photoInput.value.value = ''
  }
}

const parsePhotoContent = (content) => {
  try {
    const parsed = JSON.parse(content)
    return {
      image: parsed.image || '',
      text: parsed.text || ''
    }
  } catch {
    return {
      image: content,
      text: ''
    }
  }
} 

const openForwardModal = async (msg) => {
  msgToForward.value = msg
  forwardTargetId.value = ''
  showForwardModal.value = true

  // Carica la lista conversazioni dalla dashboard
  try {
    const res = await api.get('/conversations')
    // Filtra la conversazione corrente (non ha senso inoltrarci dentro)
    availableConversations.value = (res.data?.conversations || []).filter(
      c => c.id !== conversationId.value
    )
  } catch (e) {
    availableConversations.value = []
  }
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
  const container = messagesContainer.value
  if (container) {
    container.scrollTop = container.scrollHeight
  }
}

const addMember = async () => {
  const username = newMemberUsername.value.trim()
  if (!username) return
  try {
    const res = await api.get('/users', { params: { username } })
    const found = res.data
    if (!found) { alert(`Utente "${username}" non trovato.`); return }
    await api.post(`/conversations/${conversationId}/members`, { name: username })
    newMemberUsername.value = ''
    await fetchThread()
    alert(`${username} aggiunto!`)
  } catch (e) { alert("Errore aggiunta membro.") }
}

//rimuovi membro
const removeMember = async (userId) => {
  if (!confirm('Rimuovere questo membro?')) return
  try {
    await api.delete(`/conversations/${conversationId}/members/${userId}`)
    await fetchThread()
  } catch (e) { alert("Errore rimozione membro.") }
}

//lasciare il gruppo
const leaveGroup = async () => {
  if (!confirm('Vuoi lasciare il gruppo?')) return
  try {
    await api.delete(`/conversations/${conversationId}/members`)
    router.push({ name: 'Dashboard' })
  } catch (error) { 
    errorMessage.value = 'Impossibile lasciare il gruppo.'
   }
}

//aggiorna nome gruppo
const updateGroupName = async () => {
  if (!newGroupName.value) return
  try {
    await api.put(`/conversations/${conversationId}/settings/group_name`, { name: newGroupName.value })
    conversationName.value = newGroupName.value
    newGroupName.value = ''
    alert('Nome gruppo aggiornato!')
  } catch (e) {
    alert('Errore aggiornamento nome gruppo.')
  }
}

const onGroupPhotoSelected = (event) => {
  newGroupPhoto.value = event.target.files[0] || null
}

//aggiorna foto gruppo
const updateGroupPhoto = async () => {
  if (!newGroupPhoto.value) return
  try {
    const arrayBuffer = await newGroupPhoto.value.arrayBuffer()
    await api.put(`/conversations/${conversationId}/settings/photo`, arrayBuffer, {
      headers: { 'Content-Type': newGroupPhoto.value.type || 'image/jpeg' }
    })
    newGroupPhoto.value = null
    alert('Foto gruppo aggiornata!')
    await fetchThread()
  } catch (e) {
    alert('Errore aggiornamento foto gruppo.')
  }
}

const isNearBottom = () => {
  const container = messagesContainer.value
  if (!container) return true

  const threshold = 80
  return container.scrollTop + container.clientHeight >= container.scrollHeight - threshold
}

const autoResize = () => {
  const el = messageInput.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = Math.min(el.scrollHeight, 130) + 'px'
  el.style.overflowY = el.scrollHeight > 130 ? 'auto' : 'hidden'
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

.forwarded-label {
  font-size: 0.75rem;
  opacity: 0.85;
  margin-bottom: 4px;
  font-style: italic;
}
</style>