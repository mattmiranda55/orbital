import { createRouter, createWebHistory } from '@ionic/vue-router';
import { RouteRecordRaw } from 'vue-router';
import TabsPage from '../views/TabsPage.vue'

// launch detail and station sit outside the tabs: no tab bar, and News can link to a launch without crossing tab stacks
const routes: Array<RouteRecordRaw> = [
  {
    path: '/',
    redirect: '/tabs/launches'
  },
  {
    path: '/tabs/',
    component: TabsPage,
    children: [
      {
        path: '',
        redirect: '/tabs/launches'
      },
      {
        path: 'launches',
        component: () => import('@/views/LaunchesPage.vue')
      },
      {
        path: 'news',
        component: () => import('@/views/NewsPage.vue')
      },
      {
        path: 'iss',
        component: () => import('@/views/IssPage.vue')
      }
    ]
  },
  {
    path: '/launch/:id',
    component: () => import('@/views/LaunchPage.vue')
  },
  {
    path: '/station',
    component: () => import('@/views/StationPage.vue')
  }
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes
})

export default router
