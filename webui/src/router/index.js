// src/router/index.js
import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

// 1. Definizione delle rotte (Route Records)
// Utilizziamo il "Lazy Loading" (=> import(...)) per caricare i componenti solo quando servono,
// ottimizzando le prestazioni del frontend.
const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    name: 'Dashboard',
    component: () => import('../views/Dashboard.vue'),
    meta: { requiresAuth: true } // Rotta protetta
  },
  {
    path: '/conversations/:id',
    name: 'Thread',
    component: () => import('../views/Thread.vue'),
    props: true, // Passa l'ID come prop al componente per la reattività
    meta: { requiresAuth: true }
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('../views/Profile.vue'),
    meta: { requiresAuth: true }
  },
  {
    // Catch-all: se l'URL non esiste, rimanda alla Dashboard (che valuterà se serve il login)
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

// 2. Creazione dell'istanza del Router
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes
})

// 3. Navigation Guard (Guardia di Navigazione Globale)
// Viene eseguito PRIMA di ogni cambio di pagina
router.beforeEach((to, from, next) => {
  // Inizializziamo lo store Pinia QUI dentro per evitare errori di ciclo di vita
  const authStore = useAuthStore()
  
  const isAuth = authStore.isAuthenticated
  const needsAuth = to.meta.requiresAuth

  if (needsAuth && !isAuth) {
    // Se la rotta richiede il login e l'utente non è loggato -> Vai al Login
    next({ name: 'Login' })
  } else if (to.name === 'Login' && isAuth) {
    // Se l'utente è GIÀ loggato e prova ad andare sul Login -> Vai alla Dashboard
    next({ name: 'Dashboard' })
  } else {
    // Altrimenti, prosegui normalmente
    next()
  }
})

export default router