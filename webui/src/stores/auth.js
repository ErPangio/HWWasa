// src/stores/auth.js
import { defineStore } from 'pinia'
import api from '../services/api' // Il file Axios configurato allo Step 1

export const useAuthStore = defineStore('auth', {
  // 1. STATE: Qui definiamo i dati reattivi globali
  state: () => ({
    // L'ID dell'utente (il "Bearer token" come da specifiche API "doLogin")
    identifier: localStorage.getItem('bearer_token') || null,
    // Il nome utente corrente
    username: localStorage.getItem('username') || null
  }),

  // 2. GETTERS: Proprietà calcolate in base allo state
  getters: {
    // Ritorna true se l'utente è loggato (se ha un identifier)
    isAuthenticated: (state) => !!state.identifier,
  },

  // 3. ACTIONS: Funzioni per modificare lo state e interagire con il backend
  actions: {
    // Azione per effettuare il Login (chiama l'API POST /session)
    async login(usernameToLogin) {
      try {
        // Specifica WASAText: L'endpoint /session richiede { "name": "Maria" } 
        // e restituisce { "identifier": "UUID" }
        // Inviamo sia "name" che "username" nel JSON per evitare conflitti con il backend
        const response = await api.post('/session', { 
          name: usernameToLogin,
          username: usernameToLogin
        })
        
        const newIdentifier = response.data.identifier
        
        // Salviamo nello store reattivo
        this.identifier = newIdentifier
        this.username = usernameToLogin
        
        // Salviamo anche nel localStorage per persistere la sessione al refresh
        localStorage.setItem('bearer_token', newIdentifier)
        localStorage.setItem('username', usernameToLogin)
        
        return true
      } catch (error) {
        console.error("Errore durante il login:", error)
        throw error // Rilanciamo l'errore per gestirlo nel componente Vue
      }
    },

    // Azione per effettuare il Logout
    logout() {
      // Puliamo lo store
      this.identifier = null
      this.username = null
      
      // Puliamo il localStorage
      localStorage.removeItem('bearer_token')
      localStorage.removeItem('username')
    }
  }
})  